package view

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"arwatcher/internal/knowledge"
	"arwatcher/internal/recommend"
)

func testServer(t *testing.T) (*Server, string) {
	dir := t.TempDir()
	lines := `{"t":"header","schema":1,"tool":"AR Watcher","version":"0.1.4","host":"CONTOSO-CL01","source":"etw"}
{"t":"start","time":"2026-12-01T09:00:00Z","sid":"S-1-5-21-1-2-3-1001","user":"CONTOSO\\ann","session":1,"pid":10,"image":"C:\\Program Files\\Contoso\\Ledger\\ledger.exe","sha256":"aa","sig":{"kind":"embedded","signerCN":"Contoso Ltd","status":"Valid","trusted":true},"class":"programfiles","userWritable":false,"enriched":true}
{"t":"start","time":"2026-12-01T09:00:01Z","sid":"S-1-5-21-1-2-3-1001","user":"CONTOSO\\ann","session":1,"pid":11,"image":"C:\\Program Files\\Northwind\\orders.exe","sha256":"bb","sig":{"kind":"none","status":"NotSigned","trusted":false},"class":"programfiles","userWritable":false,"enriched":true}
`
	os.WriteFile(filepath.Join(dir, "arw-CONTOSO-CL01-20261201T090000.000Z.jsonl"), []byte(lines), 0o600)
	d, err := recommend.Read([]string{dir}, recommend.Options{Name: "Contoso", Now: time.Unix(0, 0)})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	s, err := New(Config{Name: "Contoso", Out: out, Tool: "AR Watcher", Version: "test", Data: d, Knowledge: &knowledge.Set{},
		Token: strings.Repeat("a", 40), Web: fstest.MapFS{"index.html": {Data: []byte("<html></html>")}, "main.js": {Data: []byte("x")}}})
	if err != nil {
		t.Fatal(err)
	}
	return s, out
}

func do(t *testing.T, h http.Handler, method, path, body string, token, action bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:5000"+path, strings.NewReader(body))
	if token {
		r.Header.Set(TokenHeader, strings.Repeat("a", 40))
	}
	if action {
		r.Header.Set(ActionHeader, "1")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestGate(t *testing.T) {
	s, _ := testServer(t)
	h := s.Handler()
	if w := do(t, h, "GET", "/api/state", "", false, false); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}
	if w := do(t, h, "GET", "/", "", false, false); w.Code != 401 {
		t.Fatalf("page without token: %d", w.Code)
	}
	if w := do(t, h, "GET", "/main.js", "", false, false); w.Code != 200 {
		t.Fatalf("asset: %d", w.Code)
	}
	if w := do(t, h, "POST", "/api/reset", "", true, false); w.Code != 403 {
		t.Fatalf("change without action header: %d", w.Code)
	}
	r := httptest.NewRequest("GET", "http://contoso.example:5000/api/state", nil)
	r.Header.Set(TokenHeader, strings.Repeat("a", 40))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("other host: %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatal("CSP missing")
	}
	// A ticket link works once and sets the cookie.
	tk := s.sess.ticket()
	w = do(t, h, "GET", "/?"+ticketParam+"="+tk, "", false, false)
	if w.Code != http.StatusSeeOther || len(w.Result().Cookies()) != 1 || !w.Result().Cookies()[0].HttpOnly {
		t.Fatalf("ticket: %d %v", w.Code, w.Result().Cookies())
	}
	if w = do(t, h, "GET", "/?"+ticketParam+"="+tk, "", false, false); w.Code != 401 {
		t.Fatalf("ticket used twice: %d", w.Code)
	}
}

func TestEditSaveExport(t *testing.T) {
	s, out := testServer(t)
	h := s.Handler()
	var st stateOut
	json.Unmarshal(do(t, h, "GET", "/api/state", "", true, false).Body.Bytes(), &st)
	if len(st.Rules) == 0 || st.Evaluation.Mode != "denyAllExcept" {
		t.Fatalf("proposal: %d rules, mode %s", len(st.Rules), st.Evaluation.Mode)
	}
	// Only the Signed rule, on: orders.exe is now blocked.
	body := `{"rules":[{"on":true,"action":0,"match":5,"value":"Contoso Ltd","origin":"manual"}]}`
	w := do(t, h, "PUT", "/api/rules", body, true, true)
	json.Unmarshal(w.Body.Bytes(), &st)
	if w.Code != 200 || st.Evaluation.Counts.Blocked != 1 || st.Rules[0].ID == "" {
		t.Fatalf("put: %d %s", w.Code, w.Body.String())
	}
	if w := do(t, h, "PUT", "/api/rules", `{"rules":[{"on":true,"action":0,"match":9,"value":"x"}]}`, true, true); w.Code != 400 {
		t.Fatalf("bad match accepted: %d", w.Code)
	}
	if w := do(t, h, "POST", "/api/save", "", true, true); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	do(t, h, "POST", "/api/reset", "", true, true)
	json.Unmarshal(do(t, h, "POST", "/api/load", "", true, true).Body.Bytes(), &st)
	if len(st.Rules) != 1 {
		t.Fatalf("load: %d rules", len(st.Rules))
	}
	if w := do(t, h, "POST", "/api/export", "", true, true); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	for _, f := range []string{"recommendation.json", "report.html", "Configuration-ARWatcher-Contoso.json", "arwatcher-ruleset-Contoso.json"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Error(err)
		}
	}
	// The exported report is the read-only copy of the chosen set, and says so.
	if b, err := os.ReadFile(filepath.Join(out, "report.html")); err != nil || !strings.Contains(string(b), "AR Watcher rule set: Contoso") ||
		!strings.Contains(string(b), "read-only copy") {
		t.Errorf("report.html does not name the chosen set (%v)", err)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "recommendation.json")); !strings.Contains(string(b), `"source": "viewer"`) &&
		!strings.Contains(string(b), `"source":"viewer"`) {
		t.Error("recommendation.json has no source viewer")
	}
	if st.Notes == nil {
		t.Error("state has no notes list")
	}
}

func TestKeptBlocked(t *testing.T) {
	s, _ := testServer(t)
	h := s.Handler()
	var st stateOut
	if w := do(t, h, "PUT", "/api/kept", `{"kept":["C:\\Users\\bob\\Downloads\\setup.exe"]}`, true, false); w.Code == 200 {
		t.Fatal("change without the action header accepted")
	}
	json.Unmarshal(do(t, h, "PUT", "/api/kept", `{"kept":["C:\\Users\\bob\\Downloads\\setup.exe"," "]}`, true, true).Body.Bytes(), &st)
	if len(st.Kept) != 1 {
		t.Fatalf("kept: %v", st.Kept)
	}
	do(t, h, "POST", "/api/save", "", true, true)
	json.Unmarshal(do(t, h, "POST", "/api/reset", "", true, true).Body.Bytes(), &st)
	if len(st.Kept) != 0 {
		t.Fatalf("reset kept: %v", st.Kept)
	}
	json.Unmarshal(do(t, h, "POST", "/api/load", "", true, true).Body.Bytes(), &st)
	if len(st.Kept) != 1 || !strings.EqualFold(st.Kept[0], `C:\Users\bob\Downloads\setup.exe`) {
		t.Fatalf("load kept: %v", st.Kept)
	}
}

func TestReload(t *testing.T) {
	s, _ := testServer(t)
	h := s.Handler()
	if w := do(t, h, "POST", "/api/reload", "", true, true); w.Code != 400 {
		t.Fatalf("reload without a reader: %d", w.Code)
	}
	// A newer recording: one more start, and an AR block event.
	dir := t.TempDir()
	lines := `{"t":"header","schema":1,"tool":"AR Watcher","version":"0.1.4","host":"CONTOSO-CL01","source":"etw"}
{"t":"start","time":"2026-12-01T09:00:00Z","sid":"S-1-5-21-1-2-3-1001","user":"CONTOSO\\ann","session":1,"pid":10,"image":"C:\\Program Files\\Contoso\\Ledger\\ledger.exe","sha256":"aa","sig":{"kind":"embedded","signerCN":"Contoso Ltd","status":"Valid","trusted":true},"class":"programfiles","userWritable":false,"enriched":true}
{"t":"start","time":"2026-12-02T10:00:00Z","sid":"S-1-5-21-1-2-3-1001","user":"CONTOSO\\ann","session":1,"pid":12,"image":"C:\\Users\\ann\\Downloads\\tool.exe","sha256":"cc","sig":{"kind":"none","status":"NotSigned","trusted":false},"class":"profile","userWritable":true,"enriched":true}
{"t":"arEvent","time":"2026-12-02T10:00:00Z","id":5002,"data":["C:\\Users\\ann\\Downloads\\tool.exe"]}
`
	os.WriteFile(filepath.Join(dir, "arw-CONTOSO-CL01-20261202T100000.000Z.jsonl"), []byte(lines), 0o600)
	s.cfg.Reload = func() (*recommend.Data, error) {
		return recommend.Read([]string{dir}, recommend.Options{Name: "Contoso", Now: time.Unix(0, 0)})
	}
	body := `{"rules":[{"on":true,"action":0,"match":5,"value":"Contoso Ltd","origin":"manual"}]}`
	do(t, h, "PUT", "/api/rules", body, true, true)
	var st stateOut
	w := do(t, h, "POST", "/api/reload", "", true, true)
	json.Unmarshal(w.Body.Bytes(), &st)
	if w.Code != 200 || len(st.Rules) != 1 || st.Rules[0].Value != "Contoso Ltd" {
		t.Fatalf("reload kept the rules? %d %s", w.Code, w.Body.String())
	}
	if st.Header.Counted != 2 || len(st.Header.Blocked) != 1 || st.Evaluation.Counts.Blocked != 1 {
		t.Fatalf("reload data: counted %d, blocked by AR %d, blocked %d", st.Header.Counted, len(st.Header.Blocked), st.Evaluation.Counts.Blocked)
	}
}
