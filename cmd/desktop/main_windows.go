//go:build windows

// Command arwatcher-viewer shows the AR Watcher rule viewer in its own window (WebView2 through Wails) instead of a
// browser tab, as SessionLab's labkit-desktop and the ProU Config Visualizer do (Spark Standards 2.0.0: Go + Angular +
// Wails). Approach copied from SessionLab backend/cmd/desktop (read only): arwatcher.exe next to this binary runs
// `view` as a child on a free loopback port without a window of its own, and a reverse proxy in this process is the
// window's asset server. It adds the per-start token to every request; the page never sees it.
//
// Its own Go module: the GUI dependency (wailsapp/wails/v2) never reaches arwatcher.exe, which is also the collector
// service on the clients.
//
// Arguments are those of `arwatcher.exe view` (inputs, --name, --out, --knowledge, --exclude). Without arguments the
// window opens the recording it showed last (%LOCALAPPDATA%\ARWatcher\viewer-args.json).
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

const (
	title        = "AR Watcher"
	tokenHeader  = "X-ARW-Token"            // view.TokenHeader
	tokenEnv     = "ARWATCHER_VIEWER_TOKEN" // view.TokenEnv
	actionHeader = "X-ARW-Action"           // view.ActionHeader
)

var (
	mu         sync.Mutex
	serverCmd  *exec.Cmd
	serverDone chan struct{}
	stopping   bool
	quitting   bool // set by Quit: closing the window then really ends the viewer
	apiToken   string
	childJob   windows.Handle // job object: arwatcher.exe ends with this process, also when it is killed
	backendURL string
)

// baseDir: %LOCALAPPDATA%\ARWatcher, asked from Windows (known folder) rather than the environment, so a start from a
// shell with another or no LOCALAPPDATA still finds the remembered arguments.
func baseDir() string {
	b, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil || b == "" {
		b = os.Getenv("LOCALAPPDATA")
	}
	if b == "" {
		b = os.TempDir()
	}
	return filepath.Join(b, "ARWatcher")
}

// fatal shows the problem in a message box (no console in a GUI-subsystem exe) and ends.
func fatal(context string, err error) {
	stopServer()
	msg, _ := windows.UTF16PtrFromString(fmt.Sprintf("%s:\n\n%v", context, err))
	t, _ := windows.UTF16PtrFromString(title)
	windows.MessageBox(0, msg, t, windows.MB_OK|windows.MB_ICONERROR)
	os.Exit(1)
}

// viewArgs: the arguments given, else the ones of the last start that worked.
func viewArgs() ([]string, error) {
	p := filepath.Join(baseDir(), "viewer-args.json")
	if len(os.Args) > 1 {
		return os.Args[1:], nil
	}
	var a []string
	b, err := os.ReadFile(p)
	if err == nil {
		if err = json.Unmarshal(b, &a); err == nil && len(a) == 0 {
			err = fmt.Errorf("no arguments in it")
		}
	}
	if err == nil {
		return a, nil
	}
	return nil, fmt.Errorf("start it with the recording to open, for example\n\n"+
		`arwatcher-viewer.exe \\server\share\ARWatcher\results --name Lab01 --out C:\ARWatcher\out`+
		"\n\nThe next start without arguments opens the same recording again.\n\n(No last recording: %s: %v)", p, err)
}

func rememberArgs(a []string) {
	os.MkdirAll(baseDir(), 0o755)
	b, _ := json.Marshal(a)
	os.WriteFile(filepath.Join(baseDir(), "viewer-args.json"), b, 0o600)
}

func main() {
	args, err := viewArgs()
	if err != nil {
		fatal("Which recording?", err)
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		fatal("Could not create the viewer token", err)
	}
	apiToken = hex.EncodeToString(b)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal("Could not find a free port", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	done, err := startServer(port, args)
	if err != nil {
		fatal("Could not start arwatcher.exe", err)
	}
	backendURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	// arwatcher.exe reads the whole recording before it answers (a results share can take a while)
	if err := waitForServer(backendURL+"/api/state", done, 5*time.Minute); err != nil {
		fatal("arwatcher.exe did not start the viewer (see "+filepath.Join(baseDir(), "logs", "viewer.log")+")", err)
	}
	rememberArgs(args)
	defer stopServer()

	target, _ := url.Parse(backendURL)
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(req *http.Request) {
		director(req)
		req.Host = target.Host // the viewer answers loopback names only
		req.Header.Set(tokenHeader, apiToken)
		if req.Header.Get("Origin") != "" {
			req.Header.Set("Origin", backendURL)
		}
		if req.Header.Get("Referer") != "" {
			req.Header.Set("Referer", backendURL+"/")
		}
	}
	areaW, areaH := workAreaDIP()
	w, h := fitWindow(1440, 920, areaW, areaH)
	var appCtx context.Context
	quit := func() { // the one way out: tray Quit, or arwatcher.exe ending by itself
		mu.Lock()
		quitting = true
		mu.Unlock()
		if appCtx != nil {
			wailsruntime.Quit(appCtx)
		}
	}
	go func() { // arwatcher.exe ended by itself: close the window too
		<-done
		mu.Lock()
		s := stopping
		mu.Unlock()
		if !s {
			quit()
		}
	}()
	show := func() {
		wailsruntime.WindowShow(appCtx)
		wailsruntime.WindowUnminimise(appCtx)
	}
	hinted := false
	err = wails.Run(&options.App{
		Title:       title,
		Width:       w,
		Height:      h,
		AssetServer: &assetserver.Options{Handler: proxy},
		OnStartup: func(ctx context.Context) {
			appCtx = ctx
			tip := title
			if n := argValue(args, "--name"); n != "" {
				tip += " · " + n
			}
			startTray(tip, show, func() {
				show()
				// the page's own Refresh button: same rules kept, same "Since Refresh" comparison
				wailsruntime.WindowExecJS(appCtx, `document.querySelector('#arw-refresh button')?.click()`)
			}, quit)
		},
		OnDomReady: func(ctx context.Context) { setWindowIcon() },
		// Closing the window hides it: the viewer stays in the notification area, ready for Refresh. Quit is in the
		// tray menu.
		OnBeforeClose: func(ctx context.Context) bool {
			mu.Lock()
			q := quitting
			mu.Unlock()
			if q {
				return false
			}
			wailsruntime.WindowHide(ctx)
			if !hinted {
				hinted = true
				trayNotify(title+" is still open", "Click the icon in the notification area to open it again; Quit is in its menu.")
			}
			return true
		},
		OnShutdown: func(ctx context.Context) {
			stopTray()
			stopServer()
		},
	})
	if err != nil {
		fatal("Could not open the window (is the Microsoft Edge WebView2 Runtime installed?)", err)
	}
}

// workAreaDIP: the primary screen's work area in device-independent pixels (as SessionLab and the Visualizer).
func workAreaDIP() (int, int) {
	var r struct{ left, top, right, bottom int32 }
	spi := windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")
	const spiGetWorkArea = 0x0030
	if ret, _, _ := spi.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0); ret == 0 {
		return 0, 0
	}
	w, h := int(r.right-r.left), int(r.bottom-r.top)
	dpiProc := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem")
	if dpiProc.Find() == nil {
		if dpi, _, _ := dpiProc.Call(); dpi >= 96 {
			w, h = w*96/int(dpi), h*96/int(dpi)
		}
	}
	return w, h
}

func waitForServer(u string, done <-chan struct{}, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return fmt.Errorf("arwatcher.exe ended before the viewer answered")
		default:
		}
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set(tokenHeader, apiToken)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		lastErr = err
		time.Sleep(200 * time.Millisecond)
	}
	return lastErr
}

// startServer starts `arwatcher.exe view` (next to this binary) without a window; its output goes to
// %LOCALAPPDATA%\ARWatcher\logs\viewer.log. The token goes in the environment, never on the command line.
func startServer(port int, args []string) (<-chan struct{}, error) {
	mu.Lock()
	defer mu.Unlock()
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exe := filepath.Join(filepath.Dir(self), "arwatcher.exe")
	if _, err := os.Stat(exe); err != nil {
		return nil, fmt.Errorf("expected arwatcher.exe next to %s", self)
	}
	dir := filepath.Join(baseDir(), "logs")
	os.MkdirAll(dir, 0o755)
	logFile, err := os.OpenFile(filepath.Join(dir, "viewer.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(logFile, "%s start: view %s\n", time.Now().UTC().Format(time.RFC3339), strings.Join(args, " "))
	cmd := exec.Command(exe, append(append([]string{"view"}, args...), "--no-open", "--listen", fmt.Sprintf("127.0.0.1:%d", port))...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(os.Environ(), tokenEnv+"="+apiToken)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, err
	}
	serverCmd = cmd
	killWithMe(cmd.Process.Pid)
	done := make(chan struct{})
	serverDone = done
	go func() {
		cmd.Wait()
		logFile.Close()
		close(done)
	}()
	return done, nil
}

// killWithMe puts the child in a job object that ends it when this process ends, however it ends (Quit, a crash,
// Stop-Process): a viewer in the tray can be stopped from a script without leaving arwatcher.exe behind.
func killWithMe(pid int) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		windows.CloseHandle(job)
		return
	}
	p, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		windows.CloseHandle(job)
		return
	}
	defer windows.CloseHandle(p)
	if err := windows.AssignProcessToJobObject(job, p); err != nil {
		windows.CloseHandle(job)
		return
	}
	childJob = job // kept open for the life of this process
}

// argValue: the value of a flag given as "--flag value" or "--flag=value" (also with one dash).
func argValue(args []string, flag string) string {
	short := strings.TrimPrefix(flag, "-")
	for i, a := range args {
		for _, f := range []string{flag, short} {
			if a == f && i+1 < len(args) {
				return args[i+1]
			}
			if strings.HasPrefix(a, f+"=") {
				return strings.TrimPrefix(a, f+"=")
			}
		}
	}
	return ""
}

// stopServer asks the viewer to end (POST /api/shutdown), a hard stop after 5 s.
func stopServer() {
	mu.Lock()
	stopping = true
	cmd, done := serverCmd, serverDone
	serverCmd, serverDone = nil, nil
	mu.Unlock()
	if cmd == nil || cmd.Process == nil || done == nil {
		return
	}
	if backendURL != "" {
		if req, err := http.NewRequest(http.MethodPost, backendURL+"/api/shutdown", nil); err == nil {
			req.Header.Set(tokenHeader, apiToken)
			req.Header.Set(actionHeader, "1")
			if resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req); err == nil {
				resp.Body.Close()
			}
		}
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		<-done
	}
}
