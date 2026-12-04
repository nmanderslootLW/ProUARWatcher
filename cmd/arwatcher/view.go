//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"arwatcher/internal/recommend"
	"arwatcher/internal/version"
	"arwatcher/internal/view"
	"arwatcher/internal/web"
)

// cmdView starts the rule viewer on loopback. Started by ARWatcher-Viewer.exe (token in the environment) it prints
// the address for the window and opens nothing; started on its own it opens the default browser with a one-time link.
// It only reads the inputs and writes into --out: no service, no elevation, no network beyond loopback.
func cmdView(args []string) error {
	token := os.Getenv(view.TokenEnv)
	os.Unsetenv(view.TokenEnv) // nothing this process starts inherits it
	a, err := parseAnalysis("view", args)
	if err != nil {
		return err
	}
	if abs, err := filepath.Abs(a.out); err == nil {
		a.out = abs // the viewer shows where it saved and exported
	}
	read := func() (*recommend.Data, error) {
		return recommend.Read(a.inputs, recommend.Options{Name: a.name, Exclude: a.excl, IncludeSession: a.session0, Since: a.since,
			Tool: version.Name, Version: version.Version, Now: time.Now()})
	}
	d, err := read()
	if err != nil {
		return err
	}
	s, err := view.New(view.Config{Name: a.name, Out: a.out, Tool: version.Name, Version: version.Version,
		Inputs: a.inputs, Data: d, Reload: read, Knowledge: a.k, Token: token, Web: web.Dist()})
	if err != nil {
		return err
	}
	l, link, err := s.Listen(a.listen)
	if err != nil {
		return err
	}
	fmt.Println(version.String())
	if token != "" {
		fmt.Printf("ARW-LISTEN http://%s\n", l.Addr()) // read by ARWatcher-Viewer.exe
	} else if a.noOpen {
		fmt.Printf("viewer: open %s (the link works once; Ctrl+C stops the viewer)\n", link)
	} else {
		fmt.Printf("viewer on %s (Ctrl+C stops it)\n", l.Addr())
		exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link).Start()
	}
	return s.Serve(l)
}
