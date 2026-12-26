package voicepack

import (
	"slices"
	"time"
	"timer/internal/reminder"
)

const Combined = "wisdom.with-rune"

// Preview includes tail silence in the reserved playback time.
func Preview(e reminder.Event) time.Duration {
	switch {
	case e.Resource == "wisdom.prepare" && e.Lead > 0:
		return 6 * time.Second
	case (e.Resource == "rune.water.prepare" || e.Resource == "rune.power.prepare") && e.Lead > 0:
		return 120 * time.Millisecond
	case e.Resource == "lotus.prepare" && e.Lead == 15:
		return 3 * time.Second
	case (e.Resource == "wisdom.execute" || e.Resource == "tormentor.execute" || e.Resource == "pull.execute") && e.Lead == 0:
		return 6 * time.Second
	}
	return 0
}

type Queue struct {
	pending                                    []reminder.Event
	busyUntil                                  time.Duration
	Expired, Cancelled, Skipped, CombinedCount int
}

func (q *Queue) Reset() {
	q.Cancelled += len(q.pending)
	q.pending = nil
	q.busyUntil = 0
}

// Step uses elapsed time for playback and authoritative match seconds for deadlines.
// Callers supply only fresh engine events and reset on any interruption.
func (q *Queue) Step(now time.Duration, clock int, due []reminder.Event, duration func(reminder.Event) time.Duration) *reminder.Event {
	for _, e := range due {
		if !slices.Contains(e.Channels, "audio") || duration(e) <= 0 {
			q.Skipped++
			continue
		}
		q.pending = append(q.pending, e)
	}
	n := len(q.pending)
	q.pending = slices.DeleteFunc(q.pending, func(e reminder.Event) bool { return !e.Valid(clock) })
	q.Expired += n - len(q.pending)
	if len(q.pending) == 0 || now < q.busyUntil {
		return nil
	}
	best := 0
	for i, e := range q.pending {
		if e.Priority > q.pending[best].Priority {
			best = i
		}
	}
	e := q.pending[best]
	q.pending = slices.Delete(q.pending, best, best+1)
	q.busyUntil = now + duration(e)
	// A six-second voice would otherwise outlive the simultaneous rune cue.
	if e.Resource == "wisdom.prepare" {
		for i, r := range q.pending {
			if r.Resource == "rune.power.prepare" && r.Trigger == e.Trigger {
				q.pending = slices.Delete(q.pending, i, i+1)
				q.CombinedCount++
				e.Resource = Combined
				q.busyUntil += 120 * time.Millisecond
				break
			}
		}
	}
	return &e
}
