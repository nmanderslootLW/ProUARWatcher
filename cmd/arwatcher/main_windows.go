//go:build windows

// Command arwatcher: collect process starts during a learning period (Windows service) and, later, recommend
// ProfileUnity Application Restrictions rules. Internal - Liquidware only.
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"arwatcher/internal/collector"
	"arwatcher/internal/version"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "ARWatcher"

func usage() {
	fmt.Fprintf(os.Stderr, `%s

Usage:
  arwatcher install   [--out DIR] [--max-total-mb N] [--results SHARE]   install and start the collector service (elevated)
  arwatcher uninstall                                       stop and remove the service; collected data is kept
  arwatcher status                                          service state and collected files
  arwatcher collect   --console [--out DIR]                 collect in the foreground until Ctrl+C (elevated)
  arwatcher recommend <files or folders...> --name NAME [--out DIR] [--knowledge FILE] [--exclude PREFIX]
                                                            propose AR rules from collected files (no elevation)
  arwatcher view      <files or folders...> --name NAME [--out DIR] [--knowledge FILE] [--exclude PREFIX]
                                                            choose and compose the rules in a viewer (no elevation)
  arwatcher version
`, version.String())
}

func main() {
	if len(os.Args) < 2 {
		if isSvc, _ := svc.IsWindowsService(); isSvc {
			runService(collector.Options{Out: defaultOut(), MaxMB: 50, MaxTotalMB: 2048})
			return
		}
		usage()
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "collect":
		err = cmdCollect(args)
	case "install":
		err = cmdInstall(args)
	case "uninstall":
		err = cmdUninstall()
	case "status":
		err = cmdStatus()
	case "recommend":
		err = cmdRecommend(args)
	case "view":
		err = cmdView(args)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func baseDir() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	return filepath.Join(pd, "ARWatcher")
}

func defaultOut() string { return filepath.Join(baseDir(), "data") }

func collectFlags(name string, args []string) (*flag.FlagSet, *collector.Options, *bool) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	o := &collector.Options{}
	fs.StringVar(&o.Out, "out", defaultOut(), "folder for the JSON-lines files")
	fs.IntVar(&o.MaxMB, "max-mb", 50, "size per file in MB before rotation")
	fs.IntVar(&o.MaxTotalMB, "max-total-mb", 2048, "size of all files together in MB; the oldest are deleted beyond it")
	fs.Int("keep", 0, "ignored (0.1.0-0.1.3 capped the number of files)")
	fs.StringVar(&o.Results, "results", "", "share folder to mirror the files to, per computer (optional)")
	console := fs.Bool("console", false, "run in the foreground")
	fs.Parse(args)
	o.Base = baseDir()
	return fs, o, console
}

func cmdCollect(args []string) error {
	_, o, console := collectFlags("collect", args)
	if isSvc, _ := svc.IsWindowsService(); isSvc {
		runService(*o)
		return nil
	}
	if !*console {
		return errors.New("collect runs as the service; use --console to run it in the foreground")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	fmt.Println(version.String(), "- collecting, Ctrl+C to stop")
	return collector.Run(ctx, *o, log.New(os.Stderr, "", log.LstdFlags))
}

// ---- service

type handler struct{ o collector.Options }

func (h *handler) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	logger, closeLog := openLog()
	defer closeLog()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- collector.Run(ctx, h.o, logger) }()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-done:
			cancel()
			if err != nil {
				logger.Print("collector stopped: ", err)
				return true, 1
			}
			return false, 0
		case c := <-req:
			switch c.Cmd {
			case svc.Interrogate:
				st <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				st <- svc.Status{State: svc.StopPending}
				cancel()
				select {
				case <-done:
				case <-time.After(20 * time.Second):
				}
				return false, 0
			}
		}
	}
}

func runService(o collector.Options) {
	if err := svc.Run(serviceName, &handler{o: o}); err != nil {
		os.Exit(1)
	}
}

// openLog opens arwatcher.log next to the data folder; it is restarted when larger than 5 MB.
func openLog() (*log.Logger, func()) {
	os.MkdirAll(baseDir(), 0o750)
	p := filepath.Join(baseDir(), "arwatcher.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 5<<20 {
		os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return log.New(io.Discard, "", 0), func() {}
	}
	l := log.New(f, "", log.LstdFlags|log.LUTC)
	return l, func() { f.Close() }
}

// ---- install / uninstall / status

// dataSDDL: SYSTEM and Administrators only, inherited by the files.
const dataSDDL = "D:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

func cmdInstall(args []string) error {
	_, o, _ := collectFlags("install", args)
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("run install from an elevated prompt")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Join(os.Getenv("ProgramFiles"), "ARWatcher")
	target := filepath.Join(dir, "arwatcher.exe")
	for _, d := range []string{baseDir(), o.Out} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return err
		}
		if err := protect(d); err != nil {
			return fmt.Errorf("setting rights on %s: %w", d, err)
		}
	}
	ilog, closeLog := installLog()
	defer closeLog()
	ilog.Printf("%s install from %s as %s", version.String(), self, runAs())
	err = install(self, dir, target, *o, ilog)
	if err != nil {
		ilog.Print("failed: ", err)
	}
	return err
}

// install is idempotent, so a ProfileUnity Application Launcher may run it at every logon: same exe already running
// -> nothing to do; another exe -> stop, replace, start (the service keeps its arguments); no service -> install.
func install(self, dir, target string, o collector.Options, ilog *log.Logger) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	samePath := strings.EqualFold(filepath.Clean(self), filepath.Clean(target))
	if s, err := m.OpenService(serviceName); err == nil {
		defer s.Close()
		newHash, _ := fileHash(self)
		oldHash, _ := fileHash(target)
		if samePath || (newHash != "" && newHash == oldHash) {
			if changed, err := updateArgs(s, target, o); err != nil {
				return fmt.Errorf("updating the service arguments: %w", err)
			} else if changed {
				ilog.Printf("arguments changed to: %s", strings.Join(serviceArgs(o), " "))
				restart(s)
				fmt.Println(version.String(), "is installed; arguments updated and service restarted")
				return nil
			}
			st, _ := s.Query()
			if st.State != svc.Running {
				if err := s.Start(); err != nil {
					return fmt.Errorf("installed, up to date, but not started: %w", err)
				}
				ilog.Print("up to date; service was not running, started")
				fmt.Println(version.String(), "is installed and up to date; service started")
				return nil
			}
			ilog.Print("up to date, service running: nothing to do")
			fmt.Println(version.String(), "is installed, up to date and running")
			return nil
		}
		if st, err := s.Control(svc.Stop); err == nil {
			for i := 0; i < 40 && st.State != svc.Stopped; i++ {
				time.Sleep(500 * time.Millisecond)
				st, _ = s.Query()
			}
		}
		if _, err := updateArgs(s, target, o); err != nil {
			ilog.Print("updating the service arguments: ", err)
		}
		if err := copyFile(self, target); err != nil {
			s.Start() // keep collecting with the old exe
			return fmt.Errorf("upgrade: copying the new exe: %w", err)
		}
		if err := s.Start(); err != nil {
			return fmt.Errorf("upgraded but not started: %w (see %s)", err, filepath.Join(baseDir(), "arwatcher.log"))
		}
		ilog.Printf("upgraded %s (sha256 %s -> %s)", target, short(oldHash), short(newHash))
		fmt.Printf("%s upgraded in %s\n", version.String(), dir)
		return nil
	}
	if !samePath {
		if err := copyFile(self, target); err != nil {
			return err
		}
	}
	s, err := m.CreateService(serviceName, target, mgr.Config{
		DisplayName: "AR Watcher (Internal - Liquidware only)",
		Description: "Records program starts for an Application Restrictions learning period. Internal - Liquidware only.",
		StartType:   mgr.StartAutomatic,
	}, serviceArgs(o)...)
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.Start(); err != nil {
		return fmt.Errorf("service installed but not started: %w (see %s)", err, filepath.Join(baseDir(), "arwatcher.log"))
	}
	ilog.Printf("installed in %s, collecting to %s", dir, o.Out)
	fmt.Printf("%s installed in %s, collecting to %s\n", version.String(), dir, o.Out)
	return nil
}

func serviceArgs(o collector.Options) []string {
	a := []string{"collect", "--out", o.Out, "--max-mb", fmt.Sprint(o.MaxMB), "--max-total-mb", fmt.Sprint(o.MaxTotalMB)}
	if o.Results != "" {
		a = append(a, "--results", o.Results)
	}
	return a
}

// updateArgs sets the service command line to the wanted arguments; it reports whether it changed.
func updateArgs(s *mgr.Service, target string, o collector.Options) (bool, error) {
	cfg, err := s.Config()
	if err != nil {
		return false, err
	}
	want := windows.EscapeArg(target)
	for _, a := range serviceArgs(o) {
		want += " " + windows.EscapeArg(a)
	}
	if strings.EqualFold(cfg.BinaryPathName, want) {
		return false, nil
	}
	cfg.BinaryPathName = want
	return true, s.UpdateConfig(cfg)
}

func restart(s *mgr.Service) {
	if st, err := s.Control(svc.Stop); err == nil {
		for i := 0; i < 40 && st.State != svc.Stopped; i++ {
			time.Sleep(500 * time.Millisecond)
			st, _ = s.Query()
		}
	}
	s.Start()
}

// installLog appends to install.log in the protected base folder.
func installLog() (*log.Logger, func()) {
	f, err := os.OpenFile(filepath.Join(baseDir(), "install.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return log.New(io.Discard, "", 0), func() {}
	}
	return log.New(f, "", log.LstdFlags|log.LUTC), func() { f.Close() }
}

// runAs names the account this process runs as (to learn how a ProfileUnity launcher elevates).
func runAs() string {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "unknown"
	}
	acc, dom, _, err := u.User.Sid.LookupAccount("")
	if err != nil {
		return u.User.Sid.String()
	}
	return dom + `\` + acc
}

func fileHash(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

func protect(dir string) error {
	sd, err := windows.SecurityDescriptorFromString(dataSDDL)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func cmdUninstall() error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("run uninstall from an elevated prompt")
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return errors.New("the service is not installed")
	}
	defer s.Close()
	if st, err := s.Control(svc.Stop); err == nil {
		for i := 0; i < 30 && st.State != svc.Stopped; i++ {
			time.Sleep(500 * time.Millisecond)
			st, _ = s.Query()
		}
	}
	if err := s.Delete(); err != nil {
		return err
	}
	dir := filepath.Join(os.Getenv("ProgramFiles"), "ARWatcher")
	self, _ := os.Executable()
	if strings.EqualFold(filepath.Dir(self), dir) {
		fmt.Println("service removed; delete", dir, "after this window closes")
	} else if err := os.RemoveAll(dir); err != nil {
		fmt.Println("service removed; could not delete", dir+":", err)
	} else {
		fmt.Println("service removed and", dir, "deleted")
	}
	fmt.Println("collected data kept in", baseDir())
	return nil
}

func cmdStatus() error {
	fmt.Println(version.String())
	m, err := mgr.Connect()
	if err == nil {
		defer m.Disconnect()
		if s, err := m.OpenService(serviceName); err == nil {
			st, _ := s.Query()
			cfg, _ := s.Config()
			fmt.Printf("service: %s\n  %s\n", stateName(st.State), cfg.BinaryPathName)
			s.Close()
		} else {
			fmt.Println("service: not installed")
		}
	}
	files, _ := filepath.Glob(filepath.Join(defaultOut(), "arw-*.jsonl"))
	if len(files) == 0 {
		fmt.Println("no collected files in", defaultOut(), "(or no rights to read them: use an elevated prompt)")
	}
	for _, f := range files {
		starts, events, notes := count(f)
		st, _ := os.Stat(f)
		fmt.Printf("%s  %d KB  %d starts, %d AR events, %d notes\n", filepath.Base(f), st.Size()/1024, starts, events, notes)
	}
	return nil
}

func count(path string) (starts, events, notes int) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, `{"t":"start"`):
			starts++
		case strings.HasPrefix(l, `{"t":"arEvent"`):
			events++
		case strings.HasPrefix(l, `{"t":"note"`):
			notes++
		}
	}
	return
}

func stateName(s svc.State) string {
	switch s {
	case svc.Running:
		return "running"
	case svc.Stopped:
		return "stopped"
	case svc.StartPending:
		return "starting"
	case svc.StopPending:
		return "stopping"
	}
	return fmt.Sprint(s)
}
