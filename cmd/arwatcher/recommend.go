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
func cmdRecommend(args []string) error {
	fs := flag.NewFlagSet("recommend", flag.ExitOnError)
	name := fs.String("name", "", "name of the proposal; the configuration is called ARWatcher-<name>")
	out := fs.String("out", ".", "folder for the output files")
	kpath := fs.String("knowledge", "", "rules-knowledge.json (default: rules-knowledge.json, else rules-knowledge.example.json, next to the exe or here)")
	var excl multi
	fs.Var(&excl, "exclude", "path prefix to leave out, for example a test tool's folder (repeatable)")
	session0 := fs.Bool("include-session0", false, "keep starts by the system and services")
	// Flags may come after the inputs.
	var inputs []string
	rest := args
	for len(rest) > 0 {
		fs.Parse(rest)
		rest = fs.Args()
		if len(rest) > 0 {
			inputs = append(inputs, rest[0])
			rest = rest[1:]
		}
	}
	if len(inputs) == 0 || *name == "" {
		return errors.New("usage: arwatcher recommend <files or folders...> --name <Name> [--out DIR] [--knowledge FILE] [--exclude PREFIX]")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`).MatchString(*name) {
		return errors.New("--name: letters, digits, . _ - only (it becomes part of a file name)")
	}
	kp := *kpath
	if kp == "" {
		kp = findKnowledge()
	}
	k := &knowledge.Set{}
	if kp != "" {
		var err error
		if k, err = knowledge.Load(kp); err != nil {
			return err
		}
		fmt.Printf("knowledge %s (%s): %s\n", k.Version, strings.Join(k.Files, ", "), k.Counts())
		if u := k.Unreviewed(); len(u) > 0 {
			fmt.Printf("  %d internal entries not yet reviewed: rules resting on them are marked Internal\n", len(u))
		}
	} else {
		fmt.Println("no knowledge file found: only the built-in order of preference is used")
	}
	now := time.Now()
	r, err := recommend.Run(inputs, k, recommend.Options{Name: *name, Exclude: excl, IncludeSession: *session0,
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
