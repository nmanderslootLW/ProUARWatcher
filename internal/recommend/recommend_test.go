package recommend

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"arwatcher/internal/knowledge"
)

const header = `{"t":"header","schema":1,"tool":"AR Watcher","version":"0.1.4","host":"CONTOSO-CL01","source":"etw"}`

var pid int

func nextPID() int { pid++; return pid }

func line(user, image, class, signer, kind string, trusted, writable bool, sha string) string {
	w := "false"
	if writable {
		w = "true"
	}
	sig := `"sig":{"kind":"none","status":"NotSigned","trusted":false},`
	if signer != "" {
		t := "false"
		if trusted {
			t = "true"
		}
		sig = `"sig":{"kind":"` + kind + `","signerCN":"` + signer + `","status":"Valid","trusted":` + t + `},`
	}
	image = strings.ReplaceAll(image, `\`, `\\`)
	return `{"t":"start","time":"2026-12-01T09:00:00Z","sid":"S-1-5-21-1-2-3-1001","user":"CONTOSO\\` + user +
		`","session":1,"pid":` + fmt.Sprint(nextPID()) + `,"image":"` + image + `","sha256":"` + sha + `",` + sig +
		`"class":"` + class + `","userWritable":` + w + `,"enriched":true}`
}

func fixture(t *testing.T) string {
	dir := t.TempDir()
	lines := []string{header,
		line("ann", `C:\Program Files\Contoso\Ledger\ledger.exe`, "programfiles", "Contoso Ltd", "embedded", true, false, "aa"),
		line("ann", `C:\Program Files\Contoso\Ledger\report.exe`, "programfiles", "Contoso Ltd", "embedded", true, false, "ab"),
		line("bob", `C:\Program Files\Northwind\Orders\orders.exe`, "programfiles", "", "", false, false, "bb"),
		line("bob", `C:\Users\bob\AppData\Local\Northwind\nw.exe`, "profile", "Northwind Traders", "embedded", true, true, "cc"),
		line("ann", `C:\Tools\unsigned.exe`, "other", "", "", false, true, "dd"),
		line("ann", `C:\Program Files\ARWatcher\arwatcher.exe`, "programfiles", "", "", false, false, "ee"),
		`{"t":"start","time":"2026-12-01T09:00:00Z","sid":"S-1-5-18","user":"NT AUTHORITY\\SYSTEM","session":0,"pid":9999,"image":"C:\\Windows\\System32\\svchost.exe","class":"windows","enriched":true}`,
		`{"t":"start","time":"2026-12-01T09:00:00Z","sid":"S-1-5-21`, // cut off by a crash
	}
	if err := os.WriteFile(filepath.Join(dir, "arw-CONTOSO-CL01-20261201T090000.000Z.jsonl"), []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func knowledgeFile(t *testing.T) *knowledge.Set {
	p := filepath.Join(t.TempDir(), "k.json")
	os.WriteFile(p, []byte(`{"schema":1,"knowledgeVersion":"test","entries":[
 {"id":"d","label":"DOCS","internal":false,"source":"test","statement":"s","effect":{"kind":"denyRule","match":3,"value":"C:\\Windows\\Temp\\","reason":"writable"}},
 {"id":"n","label":"DOCS","internal":false,"source":"test","statement":"s","effect":{"kind":"neverAllowClass","class":"profile"}},
 {"id":"x","label":"VERIFIED","internal":true,"source":"test","statement":"s","effect":{"kind":"signedMatch","requireTrusted":true}}]}`), 0o600)
	k, err := knowledge.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRecommend(t *testing.T) {
	r, err := Run([]string{fixture(t)}, knowledgeFile(t), Options{Name: "Contoso", Tool: "AR Watcher", Version: "test", Now: time.Unix(0, 0)})
	if err != nil {
		t.Fatal(err)
	}
	if r.Skipped.Self != 1 || r.Skipped.System != 1 || r.Counted != 5 {
		t.Fatalf("skipped %+v counted %d", r.Skipped, r.Counted)
	}
	got := map[string]Rule{}
	for _, x := range r.Rules {
		got[MatchName[x.Match]+" "+x.Value] = x
	}
	if x, ok := got["Signed Contoso Ltd"]; !ok || len(x.Covers.Programs) != 2 || !x.Internal {
		t.Errorf("Signed Contoso Ltd: %+v", x)
	}
	if _, ok := got[`Starts With C:\Program Files\Northwind\`]; !ok {
		t.Errorf("no Starts With for the unsigned Northwind program: %v", got)
	}
	if r.Rules[0].Action != ActionAllow || r.Rules[len(r.Rules)-1].Action != ActionDeny {
		t.Errorf("order: first must be an Allow, Deny rules last")
	}
	if len(r.Review) != 2 {
		t.Fatalf("review %d, want 2 (profile program and user-writable unsigned program)", len(r.Review))
	}
	for _, v := range r.Review {
		if strings.Contains(v.Image, "nw.exe") && !strings.HasPrefix(v.Suggestion, "Allow Signed Northwind") {
			t.Errorf("profile program: suggestion %q", v.Suggestion)
		}
		if strings.Contains(v.Image, "unsigned.exe") && v.Suggestion != "Allow Hash dd (a new version needs a new hash)" {
			t.Errorf("writable program: suggestion %q", v.Suggestion)
		}
	}
}

func TestWinner(t *testing.T) {
	cs := []cand{{action: ActionAllow, match: MatchStartsWith, value: `C:\Windows\System32\`},
		{action: ActionDeny, match: MatchStartsWith, value: `C:\Windows\System32\Tasks\`},
		{action: ActionAllow, match: MatchContains, value: `C:\WINDOWS`}}
	w, _ := winner(cs, []int{2, 1, 5, 4, 3, 0})
	if w.action != ActionDeny {
		t.Fatalf("longer Starts With must win: %+v", w)
	}
	if !globPrefix(`c:\windows.old\x.exe`, `c:\windows*\`) || globPrefix(`c:\program files\x.exe`, `c:\windows*\`) {
		t.Fatal("glob")
	}
}

func TestEvaluate(t *testing.T) {
	d, err := Read([]string{fixture(t)}, Options{Name: "Contoso", Now: time.Unix(0, 0)})
	if err != nil {
		t.Fatal(err)
	}
	k := knowledgeFile(t)
	rules := []Rule{{Action: ActionAllow, Match: MatchSigned, Value: "Contoso Ltd"},
		{Action: ActionAllow, Match: MatchStartsWith, Value: `C:\Tools\`},
		{Action: ActionDeny, Match: MatchEquals, Value: `C:\Program Files\Contoso\Ledger\report.exe`}}
	ev := d.Evaluate(rules, []bool{true, true, true}, k)
	if ev.Mode != "denyAllExcept" {
		t.Fatal(ev.Mode)
	}
	res := map[string]string{}
	for _, o := range ev.Programs {
		res[o.Image[strings.LastIndex(o.Image, `\`)+1:]] = o.Result
	}
	want := map[string]string{"ledger.exe": "allowed", "report.exe": "denied", "orders.exe": "blocked", "nw.exe": "blocked", "unsigned.exe": "allowed"}
	for k, v := range want {
		if res[k] != v {
			t.Errorf("%s: %s, want %s", k, res[k], v)
		}
	}
	if len(ev.Rules[1].Warnings) == 0 {
		t.Error("an Allow Starts With on a user-writable folder needs a warning")
	}
	// Switching the first rule off: the Allow on C:\Tools still sets deny-all mode; ledger.exe is now blocked.
	ev = d.Evaluate(rules, []bool{false, true, true}, k)
	for _, o := range ev.Programs {
		if strings.HasSuffix(o.Image, "ledger.exe") && o.Result != "blocked" {
			t.Errorf("ledger.exe %s with its rule off", o.Result)
		}
	}
}

func TestBlocked(t *testing.T) {
	d, err := Read([]string{fixture(t)}, Options{Name: "Contoso", Now: time.Now(), Exclude: []string{`C:\Excluded\`}})
	if err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("AB", 32)
	events := []AREvent{
		// linked: a data string equals a program of the recording (any position, any case)
		{Time: "2026-12-01T09:01:00Z", Host: "CONTOSO-CL01", ID: 5002, Data: []string{"x", `c:\tools\UNSIGNED.exe`, hash}},
		{Time: "2026-12-01T09:02:00Z", Host: "CONTOSO-CL02", ID: 5002, Data: []string{`C:\Tools\unsigned.exe`}},
		// not linked: start not recorded; path and hash from the data
		{Time: "2026-12-01T09:03:00Z", Host: "CONTOSO-CL01", ID: 5003, Data: []string{"bob", `C:\Users\bob\Downloads\setup.exe`, hash}},
		// excluded path, policy loaded, and an event without a program path: left out
		{Time: "2026-12-01T09:04:00Z", ID: 5002, Data: []string{`C:\Excluded\tool.exe`}},
		{Time: "2026-12-01T09:05:00Z", ID: 5004, Data: []string{`C:\Tools\unsigned.exe`}},
		{Time: "2026-12-01T09:06:00Z", ID: 5002, Data: []string{"no path here"}},
	}
	b := blockEvents(events, d.progs, []string{`C:\Excluded\`})
	if len(b) != 2 {
		t.Fatalf("got %d blocked programs: %+v", len(b), b)
	}
	if b[0].Image != `C:\Tools\unsigned.exe` || !b[0].Linked || b[0].Events != 2 || len(b[0].Hosts) != 2 || b[0].Hash != "" ||
		b[0].First != "2026-12-01T09:01:00Z" || b[0].Last != "2026-12-01T09:02:00Z" {
		t.Errorf("linked: %+v", b[0])
	}
	if b[1].Image != `C:\Users\bob\Downloads\setup.exe` || b[1].Linked || b[1].Hash != strings.ToLower(hash) || b[1].IDs[0] != 5003 {
		t.Errorf("not linked: %+v", b[1])
	}

	// Kept blocked: the program stays in review with the admin's reason.
	k := knowledgeFile(t)
	res := d.Compose([]Rule{{Action: ActionAllow, Match: MatchStartsWith, Value: `C:\Program Files\`}}, []bool{true},
		map[string]bool{`c:\tools\unsigned.exe`: true}, k)
	found := false
	for _, r := range res.Review {
		if r.Image == `C:\Tools\unsigned.exe` {
			found = strings.HasPrefix(r.Reason, "kept blocked")
		}
	}
	if !found {
		t.Errorf("kept program not in review as kept: %+v", res.Review)
	}
}

func TestChoices(t *testing.T) {
	d, err := Read([]string{fixture(t)}, Options{Name: "Contoso", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	k := knowledgeFile(t)
	r := d.Propose(k)
	by := map[string]Choice{}
	for _, c := range r.Choices {
		by[c.Group] = c
	}
	c, ok := by["Contoso Ltd"]
	if !ok || c.Proposed != OptSigned || c.Chosen != OptSigned || len(c.Programs) != 2 {
		t.Fatalf("Contoso choice: %+v (all: %+v)", c, r.Choices)
	}
	kinds := map[string]Option{}
	for _, o := range c.Options {
		kinds[o.Kind] = o
	}
	if o := kinds[OptSigned]; o.Unavailable != "" || len(o.Rules) != 1 || o.Rules[0].Value != "Contoso Ltd" {
		t.Errorf("signed: %+v", o)
	}
	if o := kinds[OptFolders]; o.Unavailable != "" || len(o.Rules) != 1 || o.Rules[0].Value != `C:\Program Files\Contoso\` {
		t.Errorf("folders: %+v", o)
	}
	if o := kinds[OptHashes]; o.Unavailable != "" || len(o.Rules) != 2 {
		t.Errorf("hashes: %+v", o)
	}
	nw, ok := by[`C:\Program Files\Northwind\`]
	if !ok || nw.Proposed != OptFolders || nw.Options[0].Unavailable == "" {
		t.Errorf("Northwind choice (unsigned, by folder): %+v", nw)
	}

	// The composed set says which option was chosen: here the hashes for Contoso, nothing for Northwind.
	var rules []Rule
	for _, o := range c.Options {
		if o.Kind == OptHashes {
			rules = o.Rules
		}
	}
	on := make([]bool, len(rules))
	for i := range on {
		on[i] = true
	}
	res := d.Compose(rules, on, nil, k)
	for _, ch := range res.Choices {
		if ch.Group == "Contoso Ltd" && ch.Chosen != OptHashes {
			t.Errorf("chosen: %q", ch.Chosen)
		}
		if ch.Group == `C:\Program Files\Northwind\` && ch.Chosen != "" {
			t.Errorf("Northwind chosen: %q", ch.Chosen)
		}
	}
}

func TestSince(t *testing.T) {
	dir := fixture(t)
	all, err := Read([]string{dir}, Options{Name: "Contoso", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	same, err := Read([]string{dir}, Options{Name: "Contoso", Now: time.Now(), Since: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if same.base.Counted != all.base.Counted || same.base.Skipped.Before != 0 {
		t.Errorf("since at the first start: counted %d of %d, before %d", same.base.Counted, all.base.Counted, same.base.Skipped.Before)
	}
	later := time.Date(2026, 12, 1, 9, 0, 1, 0, time.UTC)
	none, err := Read([]string{dir}, Options{Name: "Contoso", Now: time.Now(), Since: later})
	if err != nil {
		t.Fatal(err)
	}
	if none.base.Counted != 0 || none.base.Skipped.Before == 0 || len(none.progs) != 0 {
		t.Errorf("since after every start: counted %d, before %d, programs %d", none.base.Counted, none.base.Skipped.Before, len(none.progs))
	}
	if none.base.Since != "2026-12-01T09:00:01Z" || none.base.Period[0] != none.base.Since {
		t.Errorf("since %q, period %v", none.base.Since, none.base.Period)
	}
}
