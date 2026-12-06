package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/fawzihmouda/rex-files/internal/git"
)

// palette holds the explorer colours of VS Code's "Dark 2026" and
// "Light 2026" themes, with translucent colours blended over the background.
type palette struct {
	bg, fg, dim, title    color.Color
	selBg, selFg, hoverBg color.Color
	idleSelBg             color.Color
	guide, activeGuide    color.Color
	menuBg, menuBorder    color.Color
	errFg                 color.Color
	scrollbar             color.Color
	added, modified       color.Color
	deleted, conflict     color.Color
	ignored               color.Color
}

func darkPalette() palette {
	bg := hex("#191A1B")
	return palette{
		bg:          bg,
		fg:          hex("#bfbfbf"),
		dim:         hex("#8C8C8C"),
		title:       hex("#bfbfbf"),
		selBg:       over("#FFFFFF22", bg),
		selFg:       hex("#ededed"),
		hoverBg:     over("#FFFFFF14", bg),
		idleSelBg:   hex("#2C2D2E"),
		guide:       over("#58585866", bg),
		activeGuide: hex("#585858"),
		menuBg:      hex("#202122"),
		menuBorder:  hex("#2A2B2C"),
		errFg:       hex("#f48771"),
		scrollbar:   over("#A8A9AA85", bg),
		added:       hex("#73c991"),
		modified:    hex("#e5ba7d"),
		deleted:     hex("#f48771"),
		conflict:    hex("#f48771"),
		ignored:     hex("#8C8C8C"),
	}
}

func lightPalette() palette {
	bg := hex("#FAFAFD")
	return palette{
		bg:          bg,
		fg:          hex("#202020"),
		dim:         hex("#606060"),
		title:       hex("#202020"),
		selBg:       over("#00000025", bg),
		selFg:       hex("#202020"),
		hoverBg:     over("#00000014", bg),
		idleSelBg:   over("#DADADA99", bg),
		guide:       over("#a9a9a966", bg),
		activeGuide: hex("#a9a9a9"),
		menuBg:      hex("#FAFAFD"),
		menuBorder:  hex("#E4E5E6"),
		errFg:       hex("#ad0707"),
		scrollbar:   over("#646464C0", bg),
		added:       hex("#587c0c"),
		modified:    hex("#667309"),
		deleted:     hex("#ad0707"),
		conflict:    hex("#ad0707"),
		ignored:     hex("#8E8E90"),
	}
}

// status returns the colour for a git status, or nil for none.
func (p palette) status(s git.Status) color.Color {
	switch s {
	case git.Untracked, git.Added:
		return p.added
	case git.Modified, git.Renamed:
		return p.modified
	case git.Deleted:
		return p.deleted
	case git.Conflict:
		return p.conflict
	case git.Ignored:
		return p.ignored
	default:
		return nil
	}
}

func hex(s string) color.Color { return lipgloss.Color(s) }

// over blends a #RRGGBBAA colour over bg.
func over(s string, bg color.Color) color.Color {
	var r, g, b, a uint8
	for i, p := range []*uint8{&r, &g, &b, &a} {
		*p = unhex(s[1+2*i])<<4 | unhex(s[2+2*i])
	}
	br, bgr, bb, _ := bg.RGBA()
	mix := func(c uint8, base uint32) uint8 {
		return uint8((uint32(c)*uint32(a) + (base>>8)*(255-uint32(a))) / 255)
	}
	return color.RGBA{R: mix(r, br), G: mix(g, bgr), B: mix(b, bb), A: 255}
}

func unhex(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}
