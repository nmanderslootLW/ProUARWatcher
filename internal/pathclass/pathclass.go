// Package pathclass decides the path class of a started program (DESIGN.md section 5). Classify is pure so it can be
// tested with injected roots; the ACL check (user-writable) is in acl_windows.go.
package pathclass

import (
	"path/filepath"
	"strings"
)

// Classes.
const (
	FlexApp      = "flexapp"
	Network      = "network"
	Windows      = "windows"
	ProgramFiles = "programfiles"
	Profile      = "profile"
	Temp         = "temp"
	ProgramData  = "programdata"
	Other        = "other"
)

// Roots are the folders the classes are decided against (no trailing backslash needed).
type Roots struct {
	Windir       string
	ProgramFiles []string // %ProgramFiles%, %ProgramFiles(x86)%, %ProgramW6432%
	ProgramData  string
	FlexApp      []string // C:\F (6.9.5 and later), C:\FADIA-T (older clients)
	SystemTemp   []string // e.g. C:\Windows\Temp
}

// Classify returns the class of path for a user whose profile folder is profile ("" when unknown). First match wins:
// flexapp, network, temp, profile, windows, programfiles, programdata, other. temp is checked before windows and
// profile because both temp folders live inside those.
func Classify(path, profile string, r Roots) string {
	p := norm(path)
	switch {
	case anyUnder(p, r.FlexApp):
		return FlexApp
	case strings.HasPrefix(p, `\\`):
		return Network
	case profile != "" && under(p, filepath.Join(profile, `AppData\Local\Temp`)), anyUnder(p, r.SystemTemp):
		return Temp
	case profile != "" && under(p, profile):
		return Profile
	case under(p, r.Windir):
		return Windows
	case anyUnder(p, r.ProgramFiles):
		return ProgramFiles
	case under(p, r.ProgramData):
		return ProgramData
	}
	return Other
}

func norm(p string) string { return strings.ToLower(strings.ReplaceAll(p, "/", `\`)) }

func under(p, root string) bool {
	if root == "" {
		return false
	}
	r := strings.TrimRight(norm(root), `\`) + `\`
	return strings.HasPrefix(p, r)
}

func anyUnder(p string, roots []string) bool {
	for _, r := range roots {
		if under(p, r) {
			return true
		}
	}
	return false
}
