package pathclass

import "testing"

func TestClassify(t *testing.T) {
	r := Roots{Windir: `C:\Windows`, ProgramFiles: []string{`C:\Program Files`, `C:\Program Files (x86)`},
		ProgramData: `C:\ProgramData`, FlexApp: []string{`C:\F`, `C:\FADIA-T`}, SystemTemp: []string{`C:\Windows\Temp`}}
	prof := `C:\Users\jdoe`
	for _, c := range []struct{ path, want string }{
		{`C:\Program Files\Contoso\Ledger\ledger.exe`, ProgramFiles},
		{`c:/program files (x86)/Northwind/nw.exe`, ProgramFiles},
		{`C:\Windows\System32\cmd.exe`, Windows},
		{`C:\Windows\Temp\x.exe`, Temp},
		{`C:\Users\jdoe\AppData\Local\Temp\setup.exe`, Temp},
		{`C:\Users\jdoe\AppData\Roaming\Contoso\c.exe`, Profile},
		{`C:\ProgramData\Contoso\agent.exe`, ProgramData},
		{`\\fs01\apps\northwind.exe`, Network},
		{`C:\F\Contoso-Ledger\ledger.exe`, FlexApp},
		{`C:\FADIA-T\pkg\app.exe`, FlexApp},
		{`C:\Fonts\x.exe`, Other},
		{`C:\WindowsLab\x.exe`, Other},
		{`D:\Tools\x.exe`, Other},
	} {
		if got := Classify(c.path, prof, r); got != c.want {
			t.Errorf("%s: %s, want %s", c.path, got, c.want)
		}
	}
	if got := Classify(`C:\Users\jdoe\x.exe`, "", r); got != Other {
		t.Errorf("unknown profile: %s", got)
	}
}
