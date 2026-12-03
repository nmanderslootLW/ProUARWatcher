package ojson

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Python's json.dumps(ensure_ascii=False, indent=2) is the reference; the test runs it when Python is on the machine.
func TestMatchesPython(t *testing.T) {
	in := string([]byte{0xef, 0xbb, 0xbf}) + `{"b": 1, "a": [1, 2.5, 0.0, 1e-05, 1.5e16, true, null, {}, []], "s": "x\"\\\n\t\u0001é\u2028<&>", "o": {"z": {"y": []}}}`
	v, err := Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	got, err := MarshalPython(v)
	if err != nil {
		t.Fatal(err)
	}
	py, err := exec.LookPath("python")
	if err != nil {
		t.Skip("python not found")
	}
	// Windows' App Installer puts a "python" alias on PATH that only opens the Microsoft Store (exit 9009, first remote
	// lab station 2026-11-20): treat a python that cannot run as missing
	if b, err := exec.Command(py, "-c", "print(1)").CombinedOutput(); err != nil || strings.TrimSpace(string(b)) != "1" {
		t.Skip("no working python on this machine")
	}
	src := filepath.Join(t.TempDir(), "in.json")
	os.WriteFile(src, []byte(in), 0o644)
	out := filepath.Join(t.TempDir(), "out.json")
	cmd := exec.Command(py, "-I", "-c", `import json,sys
d=json.load(open(sys.argv[1],encoding='utf-8-sig'))
open(sys.argv[2],'w',encoding='utf-8',newline='\r\n').write(json.dumps(d,ensure_ascii=False,indent=2))`, src, out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	want, _ := os.ReadFile(out)
	if string(got) != string(want) {
		t.Fatalf("go:\n%s\npython:\n%s", got, want)
	}
}

func TestOrderAndSet(t *testing.T) {
	o, err := ParseObject([]byte(`{"c":1,"a":2}`))
	if err != nil {
		t.Fatal(err)
	}
	o.Set("a", 3)
	o.Set("b", 4)
	o.SetDefault("c", 9)
	o.Delete("x")
	b, _ := MarshalPython(o)
	if want := "{\r\n  \"c\": 1,\r\n  \"a\": 3,\r\n  \"b\": 4\r\n}"; string(b) != want {
		t.Fatalf("%q", b)
	}
	c := CloneObject(o)
	c.Set("c", 0)
	if b2, _ := MarshalPython(o); !strings.Contains(string(b2), `"c": 1`) {
		t.Fatal("clone shares data")
	}
}
