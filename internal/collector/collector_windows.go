//go:build windows

// Package collector records every process start (ETW Kernel-Process) with user, parent, hashes, signatures, version
// and path class, plus ProfileUnity AR events, as JSON lines (DESIGN.md section 4).
package collector

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"arwatcher/internal/arevents"
	"arwatcher/internal/etw"
	"arwatcher/internal/pathclass"
	"arwatcher/internal/proctrack"
	"arwatcher/internal/sig"
	"arwatcher/internal/store"
	"arwatcher/internal/version"

	"golang.org/x/sys/windows/registry"
)

// Header is the first record of every file.
type Header struct {
	T          string `json:"t"`
	Schema     int    `json:"schema"`
	Tool       string `json:"tool"`
	Version    string `json:"version"`
	Host       string `json:"host"`
	OS         string `json:"os"`
	Source     string `json:"source"`
	Started    string `json:"started"`
	ProuClient string `json:"prouClient,omitempty"`
}

// Start is one process start.
type Start struct {
	T            string         `json:"t"`
	Time         string         `json:"time"`
	SID          string         `json:"sid,omitempty"`
	User         string         `json:"user,omitempty"`
	Session      uint32         `json:"session"`
	PID          uint32         `json:"pid"`
	Image        string         `json:"image"`
	ImageNT      string         `json:"imageNt,omitempty"`
	UNC          string         `json:"unc,omitempty"`
	ParentImage  string         `json:"parentImage,omitempty"`
	CmdlineHash  string         `json:"cmdlineHash,omitempty"`
	SHA256       string         `json:"sha256,omitempty"`
	Size         int64          `json:"size,omitempty"`
	MTime        string         `json:"mtime,omitempty"`
	Sig          *sig.Signature `json:"sig,omitempty"`
	Ver          *sig.Version   `json:"ver,omitempty"`
	Class        string         `json:"class"`
	DirWritable  *bool          `json:"dirWritable,omitempty"`
	FileWritable *bool          `json:"fileWritable,omitempty"`
	UserWritable *bool          `json:"userWritable,omitempty"`
	ACLError     string         `json:"aclError,omitempty"`
	ACLMethod    string         `json:"aclMethod,omitempty"` // sid: groups resolved by Windows; token: from the started process
	Elevation    string         `json:"elevation,omitempty"`
	Integrity    string         `json:"integrity,omitempty"`
	Enriched     bool           `json:"enriched"`
	EnrichError  string         `json:"enrichError,omitempty"`
}

// AREvent is a ProfileUnity Application Restriction event (5002, 5003, 5004) from the Application log.
type AREvent struct {
	T        string   `json:"t"`
	Time     string   `json:"time"`
	ID       int      `json:"id"`
	Provider string   `json:"provider"`
	Data     []string `json:"data"`
}

// Note is an operational remark in the data (dropped events, deleted files).
type Note struct {
	T    string `json:"t"`
	Time string `json:"time"`
	Msg  string `json:"msg"`
}

// Options of a collector run.
type Options struct {
	Out        string
	MaxMB      int
	MaxTotalMB int
	Workers    int
	Results    string // share folder; files are mirrored to <Results>\<host> every 10 minutes ("" = off)
	Base       string // folder of arwatcher.log and install.log
}

type fileFacts struct {
	sha, mtime string
	size       int64
	sig        sig.Signature
	ver        sig.Version
	err        string
}

// Run collects until ctx is cancelled. logf receives operational messages (no user data).
func Run(ctx context.Context, o Options, logger *log.Logger) error {
	if o.Workers <= 0 {
		o.Workers = 2
	}
	if err := os.MkdirAll(o.Out, 0o750); err != nil {
		return err
	}
	host, _ := os.Hostname()
	started := time.Now().UTC().Format(time.RFC3339)
	w := &store.Writer{Dir: o.Out, Host: host, MaxSize: int64(o.MaxMB) << 20, MaxTotal: int64(o.MaxTotalMB) << 20}
	note := func(msg string) {
		logger.Print(msg)
		w.Write(Note{T: "note", Time: time.Now().UTC().Format(time.RFC3339Nano), Msg: msg})
	}
	w.Note = func(m string) { logger.Print(m) }
	w.Header = func() any {
		return Header{T: "header", Schema: 1, Tool: version.Name, Version: version.Version, Host: host, OS: osVersion(),
			Source: "etw", Started: started, ProuClient: prouClient()}
	}
	defer w.Close()

	events := make(chan etw.Event, 8192)
	sess, err := etw.Start("ARWatcher", events)
	if err != nil {
		return fmt.Errorf("cannot start the ETW session (administrator rights needed; WMI fallback not built yet): %w", err)
	}
	go func() {
		if err := sess.Run(); err != nil {
			logger.Print(err)
		}
	}()
	defer sess.Close()
	logger.Printf("%s collecting to %s (ETW Kernel-Process)", version.String(), o.Out)

	roots := pathclass.Defaults()
	tracker := proctrack.NewTracker()
	dos := proctrack.NewDosMapper()
	users := proctrack.NewUsers()
	acl, aclErr := pathclass.NewWritable()
	if aclErr != nil {
		note("ACL check unavailable: " + aclErr.Error())
	} else {
		defer acl.Close()
	}
	checker := sig.NewChecker()
	var cacheMu sync.Mutex
	cache := map[string]*fileFacts{}
	var nStarts, nDropped, nUnenriched atomic.Uint64
	var lastStart atomic.Value
	status := func(running bool) Status {
		ls, _ := lastStart.Load().(string)
		return Status{Host: host, Started: started, Running: running, Starts: nStarts.Load(), Dropped: sess.Dropped.Load(),
			Unenriched: nUnenriched.Load(), LastStart: ls}
	}
	var rs *resultsSync
	syncDone := make(chan struct{})
	if o.Results != "" {
		rs = newResultsSync(o.Results, host, o.Out, o.Base, logger)
		logger.Printf("mirroring to %s every 10 minutes", rs.dir)
		go func() {
			defer close(syncDone)
			t := time.NewTicker(10 * time.Minute)
			defer t.Stop()
			rs.run(status(true))
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					rs.run(status(true))
				}
			}
		}()
	} else {
		close(syncDone)
	}

	jobs := make(chan *Start, 4096)
	var wg sync.WaitGroup
	for i := 0; i < o.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread() // WinVerifyTrust state per thread
			for s := range jobs {
				enrich(s, roots, users, acl, checker, &cacheMu, cache)
				w.Write(s)
			}
		}()
	}

	go pollAREvents(ctx, w, logger)

	tick := time.NewTicker(10 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			logger.Printf("stopped: %d starts, %d dropped by ETW buffer, %d not enriched", nStarts.Load(), sess.Dropped.Load(), nUnenriched.Load())
			if rs != nil {
				<-syncDone
				w.Close()
				rs.run(status(false))
			}
			return nil
		case <-tick.C:
			logger.Printf("running: %d starts, %d dropped by ETW buffer, %d not enriched", nStarts.Load(), sess.Dropped.Load(), nUnenriched.Load())
			if d := sess.Dropped.Load(); d > nDropped.Load() {
				note(fmt.Sprintf("%d process events dropped (consumer too slow)", d-nDropped.Load()))
				nDropped.Store(d)
			}
		case ev := <-events:
			if ev.ParseErr != nil {
				note("ETW payload not understood: " + ev.ParseErr.Error())
				continue
			}
			if ev.Start == nil {
				tracker.Remove(ev.StopPID)
				continue
			}
			p := ev.Start
			img := dos.ToDos(p.ImageNT)
			tracker.Set(p.PID, img)
			s := &Start{T: "start", Time: p.CreateTime.Format(time.RFC3339Nano), SID: ev.UserSID, Session: p.SessionID, PID: p.PID,
				Image: img, ParentImage: tracker.Get(p.ParentPID), CmdlineHash: proctrack.CmdlineHash(p.PID),
				Elevation: etw.ElevationName(p.ElevationType), Integrity: etw.IntegrityName(p.IntegritySID)}
			if img != p.ImageNT {
				s.ImageNT = p.ImageNT
			}
			if strings.HasPrefix(img, `\\`) {
				s.UNC = img
			}
			if s.SID != "" {
				s.User = users.Name(s.SID)
				if acl != nil && isUserSID(s.SID) {
					if m, err := acl.Prime(s.SID, p.PID); err == nil {
						s.ACLMethod = m
					} else {
						s.ACLError = err.Error()
					}
				}
			}
			nStarts.Add(1)
			lastStart.Store(s.Time)
			select {
			case jobs <- s:
			default:
				nUnenriched.Add(1)
				s.Class = pathclass.Classify(s.Image, users.Profile(s.SID), roots)
				s.EnrichError = "enrich queue full"
				w.Write(s)
			}
		}
	}
}

func enrich(s *Start, roots pathclass.Roots, users *proctrack.Users, acl *pathclass.Writable, checker *sig.Checker,
	mu *sync.Mutex, cache map[string]*fileFacts) {
	s.Class = pathclass.Classify(s.Image, users.Profile(s.SID), roots)
	st, err := os.Stat(s.Image)
	if err != nil {
		s.EnrichError = "file not readable: " + err.Error()
		return
	}
	key := strings.ToLower(s.Image) + "|" + fmt.Sprint(st.Size()) + "|" + st.ModTime().UTC().Format(time.RFC3339Nano)
	mu.Lock()
	ff := cache[key]
	mu.Unlock()
	if ff == nil {
		ff = &fileFacts{mtime: st.ModTime().UTC().Format(time.RFC3339)}
		if h, n, err := sig.HashFile(s.Image); err == nil {
			ff.sha, ff.size = h, n
		} else {
			ff.err = "hash: " + err.Error()
		}
		ff.sig = checker.CheckBoth(s.Image)
		ff.ver = sig.ReadVersion(s.Image)
		mu.Lock()
		if len(cache) > 50000 {
			clear(cache)
		}
		cache[key] = ff
		mu.Unlock()
	}
	s.SHA256, s.Size, s.MTime, s.EnrichError = ff.sha, ff.size, ff.mtime, ff.err
	sg, vr := ff.sig, ff.ver
	s.Sig, s.Ver = &sg, &vr
	s.Enriched = ff.err == ""
	if acl != nil && s.ACLError == "" && isUserSID(s.SID) {
		d, derr := acl.Check(s.SID, filepath.Dir(s.Image))
		f, ferr := acl.Check(s.SID, s.Image)
		if derr == nil && ferr == nil {
			u := d || f
			s.DirWritable, s.FileWritable, s.UserWritable = &d, &f, &u
		} else if derr != nil {
			s.ACLError = derr.Error()
		} else {
			s.ACLError = ferr.Error()
		}
	}
}

// isUserSID: domain or local accounts (S-1-5-21-...); not SYSTEM, services or other well-known identities.
func isUserSID(sid string) bool { return strings.HasPrefix(sid, "S-1-5-21-") }

func pollAREvents(ctx context.Context, w *store.Writer, logger *log.Logger) {
	since := time.Now().Add(-time.Minute)
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	reported := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		evs, err := arevents.Query([]int{5002, 5003, 5004}, "Application Restriction", since)
		if err != nil {
			if !reported {
				logger.Print("AR events: ", err)
				reported = true
			}
			continue
		}
		for _, e := range evs {
			if !e.Time.After(since) {
				continue
			}
			w.Write(AREvent{T: "arEvent", Time: e.Time.UTC().Format(time.RFC3339Nano), ID: e.ID, Provider: e.Provider, Data: e.Data})
			since = e.Time
		}
	}
}

func osVersion() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	b, _, _ := k.GetStringValue("CurrentBuildNumber")
	u, _, _ := k.GetIntegerValue("UBR")
	d, _, _ := k.GetStringValue("DisplayVersion")
	return fmt.Sprintf("10.0.%s.%d %s", b, u, d)
}

// prouClient is the version of the installed ProfileUnity client, from its Uninstall entry; "" when not found.
func prouClient() string {
	for _, root := range []string{`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, root, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			sk, err := registry.OpenKey(registry.LOCAL_MACHINE, root+`\`+n, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			dn, _, _ := sk.GetStringValue("DisplayName")
			dv, _, _ := sk.GetStringValue("DisplayVersion")
			sk.Close()
			if strings.Contains(dn, "ProfileUnity") && strings.Contains(strings.ToLower(dn), "client") {
				return dv
			}
		}
	}
	return ""
}
