package main

import (
	"slices"
	"timer/internal/match"
	"timer/internal/reminder"
)

const overlayWidth, overlayHeight = 176, 104

type Overlay struct {
	Available, Hidden, ShortcutError, Preview bool
	Current                                   []reminder.Event
	last                                      int
}

func (o *Overlay) clear() {
	o.Current = nil

}

func (o *Overlay) update(s match.State, due []reminder.Event) {
	if !canPreview(s) {
		o.Preview = false
	}
	if !s.Eligible() {
		o.clear()
		return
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
	for _, e := range due {
		if slices.Contains(e.Channels, "overlay") && e.Valid(now) {
			e.Expires = now + 4
			current = append(current, e)
		}
	}
	slices.SortStableFunc(current, func(a, b reminder.Event) int { return b.Priority - a.Priority })
	o.Current = current[:min(3, len(current))]

	o.last = now
}

// Cycle clockwise through the work area in logical pixels.
func overlayXY(x, y, w, h, corner int) (int, int) {
	dx, dy := max(0, w-overlayWidth), max(0, h-overlayHeight)
	left, top := min(24, dx/2), min(24, dy/2)
	if corner == 0 || corner == 1 {
		left = dx - left
	}
	if corner == 1 || corner == 2 {
		top = dy - top
	}
	return x + left, y + top
}

func canPreview(s match.State) bool {
	return s.Connection == match.Waiting || (s.Connection == match.Connected && s.Phase == match.Idle)
}
