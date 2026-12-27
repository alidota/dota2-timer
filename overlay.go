package main

import (
	"slices"
	"timer/internal/match"
	"timer/internal/reminder"
)

const overlayWidth, overlayHeight = 220, 70

// Match .hud padding, controls and 30px reminder rows. Round up fractional DIPs.
func overlaySize(rows, scale int) (int, int) {
	h := overlayHeight + 30*(max(1, min(rows, 3))-1)
	return (overlayWidth*scale + 99) / 100, (h*scale + 99) / 100
}

// Present the primary monitor first without mutating Wails' shared screen list.
func screenIndex(slot, primary int) int {
	if slot == 0 {
		return primary
	}
	if slot <= primary {
		return slot - 1
	}
	return slot
}

type Overlay struct {
	Available, Hidden, ShortcutError, Preview bool
	Current                                   []reminder.Event
	last                                      int
}

func (o *Overlay) clear() {
	o.Current = nil
}

func (o *Overlay) update(s match.State, due []reminder.Event) bool {
	if !s.Eligible() {
		o.clear()
		return false
	}
	now := *s.Clock
	var current []reminder.Event
	// Never mutate slices already published in a snapshot.
	if now >= o.last {
		for _, e := range o.Current {
			if e.Session == s.Session && e.Valid(now) {
				current = append(current, e)
			}
		}
	}
	fresh := false
	for _, e := range due {
		if slices.Contains(e.Channels, "overlay") && e.Valid(now) {
			fresh = true
			e.Expires = now + 9 // Valid includes both endpoints, for ten game seconds.
			current = append(current, e)
		}
	}
	slices.SortStableFunc(current, func(a, b reminder.Event) int { return b.Priority - a.Priority })
	o.Current = current[:min(3, len(current))]

	o.last = now
	return fresh
}

// Cycle clockwise through the work area in logical pixels.
func overlayXY(x, y, w, h, corner, width, height int) (int, int) {
	dx, dy := max(0, w-width), max(0, h-height)
	left, top := min(24, dx/2), min(24, dy/2)
	if corner == 0 || corner == 1 {
		left = dx - left
	}
	if corner == 1 || corner == 2 {
		top = dy - top
	}
	return x + left, y + top
}

// All arguments are logical pixels on the monitor under the pointer.
func dragPosition(x, y, dx, dy, left, top, width, height, w, h int) (int, int) {
	return max(left, min(x-dx, left+width-w)), max(top, min(y-dy, top+height-h))
}

func (d *Desktop) DragOverlay(dx, dy int) {
	if d.dragOverlay == nil || dx < 0 || dy < 0 {
		return
	}
	d.mu.Lock()
	v := d.v.Overlay
	scale := d.v.Prefs.Size
	d.mu.Unlock()
	if !v.Preview && (v.Hidden || len(v.Current) == 0) {
		return
	}
	rows := len(v.Current)
	if v.Preview {
		rows = 1
	}
	w, h := overlaySize(rows, scale)
	if dx < w && dy < h {
		d.dragOverlay(dx, dy, w, h)
	}
}
