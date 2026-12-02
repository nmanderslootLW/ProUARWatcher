//go:build windows

package collector

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"arwatcher/internal/version"
)

// Status is written as status.json next to the copied files, so an admin can see from the share whether the
// collector on a client still runs.
type Status struct {
	Tool       string `json:"tool"`
	Version    string `json:"version"`
	Host       string `json:"host"`
	Started    string `json:"started"`
	Updated    string `json:"updated"`
	Running    bool   `json:"running"`
	Starts     uint64 `json:"starts"`
	Dropped    uint64 `json:"dropped"`
	Unenriched uint64 `json:"unenriched"`
	LastStart  string `json:"lastStart,omitempty"`
}

// resultsSync mirrors the local JSON-lines files, arwatcher.log and install.log to <Results>\<host>\. The service
// writes there as the computer account, so the share folder needs Modify for the computer accounts (users: read at
// most). Copies go through a temporary name and a rename, so a reader never sees half a file.
type resultsSync struct {
	dir, out, base string
	logger         *log.Logger
	lastErr        time.Time
	seen           map[string]string // file -> size|mtime already copied
}

func newResultsSync(results, host, out, base string, logger *log.Logger) *resultsSync {
	return &resultsSync{dir: filepath.Join(results, host), out: out, base: base, logger: logger, seen: map[string]string{}}
}

func (r *resultsSync) run(st Status) {
	if err := r.sync(st); err != nil && time.Since(r.lastErr) > time.Hour {
		r.lastErr = time.Now()
		r.logger.Print("results share: ", err)
	}
}

func (r *resultsSync) sync(st Status) error {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return err
	}
	local, _ := filepath.Glob(filepath.Join(r.out, "arw-*.jsonl"))
	keep := map[string]bool{}
	for _, f := range append(local, filepath.Join(r.base, "arwatcher.log"), filepath.Join(r.base, "install.log")) {
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		name := filepath.Base(f)
		keep[strings.ToLower(name)] = true
		stamp := fi.ModTime().UTC().Format(time.RFC3339Nano) + "|" + itoa(fi.Size())
		if r.seen[name] == stamp {
			continue
		}
		if err := copyAtomic(f, filepath.Join(r.dir, name)); err != nil {
			return err
		}
		r.seen[name] = stamp
	}
	// Mirror the local file cap: a file deleted here is deleted there.
	remote, _ := filepath.Glob(filepath.Join(r.dir, "arw-*.jsonl"))
	for _, f := range remote {
		if !keep[strings.ToLower(filepath.Base(f))] {
			os.Remove(f)
		}
	}
	st.Tool, st.Version, st.Updated = version.Name, version.Version, time.Now().UTC().Format(time.RFC3339)
	b, _ := json.MarshalIndent(st, "", "  ")
	tmp := filepath.Join(r.dir, "status.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(r.dir, "status.json"))
}

func copyAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }
