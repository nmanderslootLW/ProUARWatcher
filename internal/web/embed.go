// Package web embeds the built viewer frontend (frontend/ → internal/web/dist), so arwatcher.exe stays one file.
//
// dist/ is build output and never committed: the build compiles the PrimeUI licence key into the bundle (same rule as
// SessionLab and the Visualizer). Only dist/.gitkeep is tracked so `all:dist` resolves on a fresh checkout; until the
// frontend is built, the viewer answers with "frontend not built".
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// Dist returns the frontend build rooted at dist/.
func Dist() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic("web: embedded dist/ missing: " + err.Error())
	}
	return sub
}
