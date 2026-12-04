//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"arwatcher/internal/export"
	"arwatcher/internal/knowledge"
	"arwatcher/internal/recommend"
	"arwatcher/internal/report"
	"arwatcher/internal/version"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ";") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// cmdRecommend reads collected files and writes recommendation.json, report.html and the Console configuration.
// It only reads files: no service, no elevation, no network.
// analysis holds what recommend and view both take.
type analysis struct {
	name, out string
	inputs    []string
	k         *knowledge.Set
	excl      multi
	session0  bool
	since     time.Time // --since: leave out what came before (zero: everything)
	noOpen    bool      // view: print the start link instead of opening the browser
	listen    string    // view: loopback address (the desktop window picks the port)
}

func parseAnalysis(cmd string, args []string) (*analysis, error) {
	a := &analysis{}
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.StringVar(&a.name, "name", "", "name of the proposal; the configuration is called ARWatcher-<name>")
	fs.StringVar(&a.out, "out", ".", "folder for the output files")
	kpath := fs.String("knowledge", "", "rules-knowledge.json (default: rules-knowledge.json, else rules-knowledge.example.json, next to the exe or here)")
	fs.Var(&a.excl, "exclude", "path prefix to leave out, for example a test tool's folder (repeatable)")
	fs.BoolVar(&a.session0, "include-session0", false, "keep starts by the system and services")
	sinceText := fs.String("since", "", "leave out starts and AR events before this local time: 14:30 (today), 2026-12-04 14:30, or RFC 3339")
	if cmd == "view" {
		fs.BoolVar(&a.noOpen, "no-open", false, "print the start link instead of opening the browser")
		fs.StringVar(&a.listen, "listen", "", "loopback address to listen on (default: a free port on 127.0.0.1)")
	}
	rest := args // flags may come after the inputs
	for len(rest) > 0 {
		fs.Parse(rest)
		rest = fs.Args()
		if len(rest) > 0 {
			a.inputs = append(a.inputs, rest[0])
			rest = rest[1:]
		}
	}
	if len(a.inputs) == 0 || a.name == "" {
		return nil, fmt.Errorf("usage: arwatcher %s <files or folders...> --name <Name> [--out DIR] [--knowledge FILE] [--exclude PREFIX]", cmd)
	}
	if *sinceText != "" {
		t, err := parseSince(*sinceText, time.Now())
		if err != nil {
			return nil, err
		}
		a.since = t
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`).MatchString(a.name) {
		return nil, errors.New("--name: letters, digits, . _ - only (it becomes part of a file name)")
	}
	kp := *kpath
	if kp == "" {
		kp = findKnowledge()
	}
	a.k = &knowledge.Set{}
	if kp == "" {
		fmt.Println("no knowledge file found: only the built-in order of preference is used")
		return a, nil
	}
	var err error
	if a.k, err = knowledge.Load(kp); err != nil {
		return nil, err
	}
	fmt.Printf("knowledge %s (%s): %s\n", a.k.Version, strings.Join(a.k.Files, ", "), a.k.Counts())
	if u := a.k.Unreviewed(); len(u) > 0 {
		fmt.Printf("  %d internal entries not yet reviewed: rules resting on them are marked Internal\n", len(u))
	}
	return a, nil
}

func cmdRecommend(args []string) error {
	a, err := parseAnalysis("recommend", args)
	if err != nil {
		return err
	}
	name, out, inputs, k, excl, session0 := &a.name, &a.out, a.inputs, a.k, a.excl, &a.session0
	now := time.Now()
	r, err := recommend.Run(inputs, k, recommend.Options{Name: *name, Exclude: excl, IncludeSession: *session0, Since: a.since,
		Tool: version.Name, Version: version.Version, Now: now})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	jb, _ := json.MarshalIndent(r, "", "  ")
	hb, err := report.Build(r)
	if err != nil {
		return err
	}
	cb, cname, err := export.Build(r, now)
	if err != nil {
		return err
	}
	for _, f := range []struct {
		name string
		b    []byte
	}{{"recommendation.json", jb}, {"report.html", hb}, {cname, cb}} {
		if err := os.WriteFile(filepath.Join(*out, f.name), f.b, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("%s\n%d starts from %d files: %d rules, %d to review, %d allowed by the client itself\nwritten to %s: recommendation.json, report.html, %s\n",
		version.String(), r.Counted, len(r.Inputs), len(r.Rules), len(r.Review), len(r.Covered), *out, cname)
	return nil
}

// parseSince reads --since as local time: "14:30" (today), "2026-12-04 14:30", "2026-12-04T14:30", or RFC 3339.
func parseSince(v string, now time.Time) (time.Time, error) {
	v = strings.TrimSpace(v)
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return t, nil
		}
	}
	if t, err := time.ParseInLocation("15:04", v, time.Local); err == nil {
		y, m, d := now.Date()
		return time.Date(y, m, d, t.Hour(), t.Minute(), 0, 0, time.Local), nil
	}
	return time.Time{}, fmt.Errorf("--since %q: use 14:30 (today), 2026-12-04 14:30 or RFC 3339", v)
}

func findKnowledge() string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, ".")
	for _, n := range []string{"rules-knowledge.json", "rules-knowledge.example.json"} {
		for _, d := range dirs {
			if p := filepath.Join(d, n); fileExists(p) {
				return p
			}
		}
	}
	return ""
}

func fileExists(p string) bool { fi, err := os.Stat(p); return err == nil && !fi.IsDir() }
