// Copied from SessionLab (backend/cmd/desktop/size.go, read only), unchanged apart from this line.

package main

// fitWindow is the size the window opens at on a work area (the screen without the taskbar)
// of areaW x areaH device-independent pixels: the wanted size, kept smaller than the area by
// a margin so the title bar and its minimize / maximize / close buttons stay on screen.
//
// Nico, 2026-10-29: over RDP "soms valt het minimize balkje weg ... en het sluiten. dan moet ik
// mijn sessie vergroten, dan is ie er weer". The window used to open at a fixed 1400x900,
// centred; on a smaller remote desktop that puts its top edge above the screen and the title
// bar with it. A work area of 0 (unknown) leaves the wanted size alone.
func fitWindow(wantW, wantH, areaW, areaH int) (int, int) {
	const (
		marginW = 40 // room left and right
		marginH = 80 // room for the title bar and a little air
		minW    = 640
		minH    = 480
	)
	w, h := wantW, wantH
	if areaW > 0 && w > areaW-marginW {
		w = areaW - marginW
	}
	if areaH > 0 && h > areaH-marginH {
		h = areaH - marginH
	}
	if w < minW {
		w = minW
	}
	if h < minH {
		h = minH
	}
	return w, h
}
