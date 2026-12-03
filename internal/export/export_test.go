package export

import (
	"strings"
	"testing"
	"time"

	"arwatcher/internal/ojson"
	"arwatcher/internal/recommend"
)

func TestBuild(t *testing.T) {
	r := &recommend.Result{Tool: "AR Watcher", Version: "test", Name: "Contoso", Period: [2]string{"2026-12-01T08:00:00Z", "2026-12-02T08:00:00Z"},
		Rules: []recommend.Rule{{Seq: 1, Action: 0, Match: 5, Value: "Contoso Ltd", Description: "ARW: Allow Signed Contoso Ltd"},
			{Seq: 2, Action: 1, Match: 3, Value: `C:\Windows\Temp\`, Description: "ARW: Deny Starts With C:\\Windows\\Temp\\"}}}
	b, name, err := Build(r, time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if name != "Configuration-ARWatcher-Contoso.json" {
		t.Fatal(name)
	}
	env, err := ojson.ParseObject(b)
	if err != nil {
		t.Fatal(err)
	}
	if env.String("ProuVersion") == "" || len(env.List("Filters")) != 0 {
		t.Fatal("envelope")
	}
	cfg := env.List("Configurations")[0].(*ojson.Object)
	if cfg.String("Name") != "ARWatcher-Contoso" || len(cfg.String("Id")) != 24 {
		t.Fatalf("configuration %s %s", cfg.String("Name"), cfg.String("Id"))
	}
	ars := cfg.List("ApplicationRestrictions")
	if len(ars) != 2 {
		t.Fatalf("%d AR items", len(ars))
	}
	var keys []string
	for _, kv := range ars[0].(*ojson.Object).Members() {
		keys = append(keys, kv.Key)
	}
	if strings.Join(keys, ",") != strings.Join(arFields, ",") {
		t.Fatalf("AR fields %v", keys)
	}
	for _, kv := range cfg.Members() {
		if l, ok := kv.Val.([]any); ok && kv.Key != "ApplicationRestrictions" && kv.Key != "Permissions" && len(l) != 0 {
			t.Errorf("module %s not empty", kv.Key)
		}
	}
	if strings.Contains(strings.ToLower(string(b)), "http") {
		t.Error("export holds a URL")
	}
}
