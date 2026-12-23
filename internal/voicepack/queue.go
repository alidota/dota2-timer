package voicepack

import (
	"slices"
	"time"
	"timer/internal/reminder"
)

// Preview reserves whole seconds for the local audition clips, including tail silence.
func Preview(e reminder.Event) time.Duration {
	switch {
	case e.Resource == "lotus.prepare" && e.Lead == 15:
		return 3 * time.Second
	case (e.Resource == "wisdom.execute" || e.Resource == "tormentor.execute" || e.Resource == "pull.execute") && e.Lead == 0:
		return 6 * time.Second
	}
	return 0
}

type Queue struct {
	pending                     []reminder.Event
	busyUntil                   time.Duration
	Expired, Cancelled, Skipped int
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
	return &e
}
