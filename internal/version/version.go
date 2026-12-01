// Package version holds the tool version, set at build time from VERSION:
// go build -ldflags "-X arwatcher/internal/version.Version=$(cat VERSION)".
package version

// Version is the semantic version of this build.
var Version = "0.0.0-unset"

// Name is the product name shown to the user.
const Name = "AR Watcher"

// String is "AR Watcher <version> (Internal - Liquidware only)".
func String() string { return Name + " " + Version + " (Internal - Liquidware only)" }
