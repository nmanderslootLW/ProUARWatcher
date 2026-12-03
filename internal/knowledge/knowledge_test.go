package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnknownKindRefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.json")
	os.WriteFile(p, []byte(`{"schema":1,"entries":[{"id":"a","label":"DOCS","source":"t","statement":"s","effect":{"kind":"denyRul"}}]}`), 0o600)
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "unknown effect kind") {
		t.Fatalf("err %v", err)
	}
}

func TestExampleAndInclude(t *testing.T) {
	dir := t.TempDir()
	ex, err := os.ReadFile(filepath.Join("..", "..", "rules-knowledge.example.json"))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "rules-knowledge.example.json"), ex, 0o600)
	p := filepath.Join(dir, "k.json")
	os.WriteFile(p, []byte(`{"schema":1,"knowledgeVersion":"t","include":["rules-knowledge.example.json"],"entries":[
 {"id":"deny.windows-temp","label":"VERIFIED","internal":true,"source":"t","statement":"s","effect":{"kind":"denyRule","match":3,"value":"C:\\Windows\\Temp\\"}}]}`), 0o600)
	k, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(k.Of("denyRule")) != 5 {
		t.Fatalf("%d deny rules, want 5 (same id replaced)", len(k.Of("denyRule")))
	}
	if !k.AnyInternal([]string{"deny.windows-temp"}) || len(k.Unreviewed()) != 1 {
		t.Fatal("internal marking not carried through")
	}
}
