// Package view serves the rule viewer: the embedded Angular frontend and a small JSON API on loopback. The admin
// starts from the proposal, switches and edits rules, sees per program what the set does, saves the set and exports
// the outputs (DESIGN.md section 16). Every outcome is computed by package recommend.
package view

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"arwatcher/internal/export"
	"arwatcher/internal/knowledge"
	"arwatcher/internal/recommend"
	"arwatcher/internal/report"
)

// Rule is a rule as the viewer holds it.
type Rule struct {
	ID        string   `json:"id"`
	On        bool     `json:"on"`
	Action    int      `json:"action"`
	Match     int      `json:"match"`
	Value     string   `json:"value"`
	Reason    string   `json:"reason"`
	Origin    string   `json:"origin"` // proposal, program, manual, file
	Step      string   `json:"step,omitempty"`
	Knowledge []string `json:"knowledge,omitempty"`
	Internal  bool     `json:"internal"`
	Group     string   `json:"group,omitempty"`  // the Choice group this rule was added for
	Choice    string   `json:"choice,omitempty"` // the option kind of that group (signed, folders, hashes)
}

// Config of a viewer start.
type Config struct {
	Name, Out, Tool, Version string
	Inputs                   []string
	Data                     *recommend.Data
	Reload                   func() (*recommend.Data, error) // reads the inputs again (Refresh); nil = not offered
	Knowledge                *knowledge.Set
	Token                    string // from the desktop window; empty = generate
	Web                      fs.FS  // the frontend build
	Log                      io.Writer
}

// Server is one viewer start.
type Server struct {
	cfg     Config
	sess    *session
	mu      sync.Mutex
	rules   []Rule
	choices []recommend.Choice // the proposal's choices per group; fixed for the recording
	kept    map[string]bool    // programs (lower case path) kept blocked: blocked by AR and meant to stay so
	seq     int
	stop    chan struct{}
}

// New prepares the server with the proposal as the starting rule set.
func New(cfg Config) (*Server, error) {
	sess, err := newSession(cfg.Token)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, sess: sess, stop: make(chan struct{})}
	s.rules = s.fromProposal()
	return s, nil
}

func (s *Server) fromProposal() []Rule {
	var out []Rule
	p := s.cfg.Data.Propose(s.cfg.Knowledge)
	s.choices = p.Choices
	// A proposal rule that is the proposed option of a choice carries that group, so switching the option replaces it.
	group := map[string][2]string{}
	for _, c := range p.Choices {
		for _, o := range c.Options {
			if o.Kind != c.Proposed {
				continue
			}
			for _, r := range o.Rules {
				key := fmt.Sprint(r.Match, "|", strings.ToLower(r.Value))
				if _, ok := group[key]; !ok {
					group[key] = [2]string{c.Group, o.Kind}
				}
			}
		}
	}
	for _, r := range p.Rules {
		s.seq++
		g := group[fmt.Sprint(r.Match, "|", strings.ToLower(r.Value))]
		out = append(out, Rule{ID: fmt.Sprintf("r%d", s.seq), On: true, Action: r.Action, Match: r.Match, Value: r.Value,
			Reason: r.Reason, Origin: "proposal", Step: r.Step, Knowledge: r.Knowledge, Internal: r.Internal,
			Group: g[0], Choice: g[1]})
	}
	return out
}

// Listen opens a free loopback port; the returned URL carries a one-time ticket for a browser tab.
func (s *Server) Listen(addr string) (net.Listener, string, error) {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	if !loopbackHost(addr) {
		return nil, "", fmt.Errorf("the viewer listens on loopback only, not %s", addr)
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, "", err
	}
	return l, fmt.Sprintf("http://%s/?%s=%s", l.Addr(), ticketParam, s.sess.ticket()), nil
}

// Serve answers until Shutdown is called (the desktop window) or the listener closes.
func (s *Server) Serve(l net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-s.stop; srv.Close() }()
	err := srv.Serve(l)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Handler is the whole HTTP surface, behind the session gate.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("PUT /api/rules", s.putRules)
	mux.HandleFunc("PUT /api/kept", s.putKept)
	mux.HandleFunc("POST /api/reload", s.reload)
	mux.HandleFunc("POST /api/reset", s.reset)
	mux.HandleFunc("POST /api/save", s.save)
	mux.HandleFunc("POST /api/load", s.load)
	mux.HandleFunc("POST /api/export", s.export)
	mux.HandleFunc("POST /api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(100 * time.Millisecond); close(s.stop) }()
	})
	mux.Handle("/", s.static())
	return s.sess.gate(s.isAsset, mux)
}

func (s *Server) isAsset(p string) bool {
	p = strings.TrimPrefix(path.Clean(p), "/")
	if p == "" || p == "index.html" || s.cfg.Web == nil {
		return false
	}
	fi, err := fs.Stat(s.cfg.Web, p)
	return err == nil && !fi.IsDir()
}

// static serves the bundle; unknown paths get index.html (Angular routes).
func (s *Server) static() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Web == nil {
			http.Error(w, "frontend not built", http.StatusNotFound)
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" || !s.isAsset("/"+p) {
			b, err := fs.ReadFile(s.cfg.Web, "index.html")
			if err != nil {
				http.Error(w, "frontend not built (run scripts\\build.ps1)", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(b)
			return
		}
		http.FileServerFS(s.cfg.Web).ServeHTTP(w, r)
	})
}

type stateOut struct {
	Tool       string               `json:"tool"`
	Version    string               `json:"version"`
	Name       string               `json:"name"`
	Out        string               `json:"out"`
	Header     *recommend.Result    `json:"recording"`
	Knowledge  knowledgeOut         `json:"knowledge"`
	Rules      []Rule               `json:"rules"`
	Evaluation recommend.Evaluation `json:"evaluation"`
	Notes      []recommend.Note     `json:"notes"`
	Kept       []string             `json:"kept"`
	Choices    []recommend.Choice   `json:"choices"`
	MatchNames map[int]string       `json:"matchNames"`
	Saved      string               `json:"saved,omitempty"`
	Files      []string             `json:"files,omitempty"`
	Message    string               `json:"message,omitempty"`
}

type knowledgeOut struct {
	Version    string   `json:"version"`
	Files      []string `json:"files"`
	Counts     string   `json:"counts"`
	Unreviewed int      `json:"unreviewed"`
}

func (s *Server) snapshot() stateOut {
	k := s.cfg.Knowledge
	rules, on := s.recRules()
	ev := s.cfg.Data.Evaluate(rules, on, k)
	return stateOut{Tool: s.cfg.Tool, Version: s.cfg.Version, Name: s.cfg.Name, Out: s.cfg.Out,
		Header: s.cfg.Data.Header(k), Rules: append([]Rule{}, s.rules...),
		Knowledge:  knowledgeOut{Version: k.Version, Files: k.Files, Counts: k.Counts(), Unreviewed: len(k.Unreviewed())},
		Evaluation: ev, Notes: recommend.Notes(ev.Mode, k), Kept: s.keptList(), Choices: s.choices, MatchNames: recommend.MatchName}
}

func (s *Server) recRules() ([]recommend.Rule, []bool) {
	rules := make([]recommend.Rule, len(s.rules))
	on := make([]bool, len(s.rules))
	for i, r := range s.rules {
		rules[i] = recommend.Rule{Action: r.Action, Match: r.Match, Value: r.Value, Reason: r.Reason, Step: r.Step,
			Knowledge: r.Knowledge, Internal: r.Internal}
		on[i] = r.On
	}
	return rules, on
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, s.snapshot())
}

func (s *Server) putRules(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Rules []Rule `json:"rules"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "rules: "+err.Error())
		return
	}
	if err := validate(in.Rules); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range in.Rules {
		if in.Rules[i].ID == "" {
			s.seq++
			in.Rules[i].ID = fmt.Sprintf("r%d", s.seq)
		}
	}
	s.rules = in.Rules
	writeJSON(w, s.snapshot())
}

// putKept replaces the list of programs kept blocked (paths as shown in the Blocked by AR tab).
func (s *Server) putKept(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kept []string `json:"kept"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "kept: "+err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept = keptSet(in.Kept)
	writeJSON(w, s.snapshot())
}

func keptSet(l []string) map[string]bool {
	m := map[string]bool{}
	for _, p := range l {
		if p = strings.TrimSpace(p); p != "" && len(p) <= 1024 {
			m[strings.ToLower(p)] = true
		}
	}
	return m
}

// keptList: the kept programs as their paths appear in the recording, sorted.
func (s *Server) keptList() []string {
	out := []string{}
	for _, b := range s.cfg.Data.Header(s.cfg.Knowledge).Blocked {
		if s.kept[strings.ToLower(b.Image)] {
			out = append(out, b.Image)
		}
	}
	for p := range s.kept { // kept in a saved set but not blocked in this recording: keep them in the file
		found := false
		for _, k := range out {
			if strings.EqualFold(k, p) {
				found = true
			}
		}
		if !found {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func validate(rules []Rule) error {
	for i, r := range rules {
		if r.Action != recommend.ActionAllow && r.Action != recommend.ActionDeny {
			return fmt.Errorf("rule %d: action must be 0 (Allow) or 1 (Deny)", i+1)
		}
		if _, ok := recommend.MatchName[r.Match]; !ok {
			return fmt.Errorf("rule %d: match must be 0-5", i+1)
		}
		if strings.TrimSpace(r.Value) == "" {
			return fmt.Errorf("rule %d: value is empty", i+1)
		}
		if len(r.Value) > 1024 || strings.ContainsAny(r.Value, "\r\n\x00") {
			return fmt.Errorf("rule %d: value is too long or holds a line break", i+1)
		}
	}
	return nil
}

// reload reads the recording again (for example the results share, mirrored every 10 minutes) and keeps the rule set
// and the kept programs as they are: every count, program and block event is then from the newest data.
func (s *Server) reload(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Reload == nil {
		writeErr(w, http.StatusBadRequest, "reading the recording again is not available")
		return
	}
	d, err := s.cfg.Reload() // outside the lock: a share can take a while
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "reading the recording again: "+err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.Data = d
	s.choices = d.Propose(s.cfg.Knowledge).Choices
	st := s.snapshot()
	st.Message = fmt.Sprintf("Recording read again: %d user starts up to %s UTC. Your rules are kept.", st.Header.Counted,
		shortTime(st.Header.Period[1]))
	writeJSON(w, st)
}

func shortTime(t string) string {
	if len(t) >= 16 {
		return t[:10] + " " + t[11:16]
	}
	return t
}

func (s *Server) reset(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules = s.fromProposal()
	s.kept = nil
	st := s.snapshot()
	st.Message = "Started again from the proposal."
	writeJSON(w, st)
}

// ruleSet is the saved file: the rules only, so it can be opened on a newer recording.
type ruleSet struct {
	Tool    string   `json:"tool"`
	Version string   `json:"version"`
	Saved   string   `json:"saved"`
	Name    string   `json:"name"`
	Rules   []Rule   `json:"rules"`
	Kept    []string `json:"keepBlocked,omitempty"` // programs blocked by AR that are meant to stay blocked
}

func (s *Server) setPath() string {
	return filepath.Join(s.cfg.Out, "arwatcher-ruleset-"+s.cfg.Name+".json")
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.MarshalIndent(ruleSet{Tool: s.cfg.Tool, Version: s.cfg.Version, Saved: time.Now().UTC().Format(time.RFC3339),
		Name: s.cfg.Name, Rules: s.rules, Kept: s.keptList()}, "", "  ")
	if err := os.MkdirAll(s.cfg.Out, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.WriteFile(s.setPath(), b, 0o644); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	st := s.snapshot()
	st.Saved, st.Message = s.setPath(), "Rule set saved."
	writeJSON(w, st)
}

func (s *Server) load(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.setPath())
	if err != nil {
		writeErr(w, http.StatusNotFound, "no saved rule set "+s.setPath())
		return
	}
	var rs ruleSet
	if err := json.Unmarshal(b, &rs); err != nil {
		writeErr(w, http.StatusBadRequest, "saved rule set: "+err.Error())
		return
	}
	if err := validate(rs.Rules); err != nil {
		writeErr(w, http.StatusBadRequest, "saved rule set: "+err.Error())
		return
	}
	for i := range rs.Rules {
		s.seq++
		rs.Rules[i].ID = fmt.Sprintf("r%d", s.seq)
	}
	s.rules = rs.Rules
	s.kept = keptSet(rs.Kept)
	st := s.snapshot()
	st.Message = "Rule set of " + rs.Saved + " opened."
	writeJSON(w, st)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rules, on := s.recRules()
	now := time.Now()
	res := s.cfg.Data.Compose(rules, on, s.kept, s.cfg.Knowledge)
	res.Generated = now.UTC().Format(time.RFC3339)
	jb, _ := json.MarshalIndent(res, "", "  ")
	hb, err := report.Build(res)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cb, cname, err := export.Build(res, now)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.MkdirAll(s.cfg.Out, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var files []string
	for _, f := range []struct {
		n string
		b []byte
	}{{"recommendation.json", jb}, {"report.html", hb}, {cname, cb}} {
		p := filepath.Join(s.cfg.Out, f.n)
		if err := os.WriteFile(p, f.b, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		files = append(files, p)
	}
	st := s.snapshot()
	st.Files, st.Message = files, fmt.Sprintf("Exported %d rules.", len(res.Rules))
	writeJSON(w, st)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
