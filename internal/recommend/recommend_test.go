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
