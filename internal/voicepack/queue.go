package voicepack

import (
	"slices"
	"time"
	"timer/internal/reminder"
)

const TormentorNight = "tormentor.with-night"
const Combined = "wisdom.with-rune"

// Recording maps scheduled resources to the private pack's stable filenames.
func Recording(id string) string {
	switch id {
	case "wisdom.prepare":
		return "wisdom.execute"
	case "rune.water.execute":
		return "rune.water.prepare"
	case "rune.power.execute":
		return "rune.power.prepare"
	case "day.prepare":
		return "day.execute"
	case "night.prepare":
		return "night.execute"
	}
	return id
}

// Preview includes tail silence in the reserved playback time.
func Preview(e reminder.Event) time.Duration {
	switch {
	case e.Resource == "wisdom.prepare" && e.Lead > 0:
		return 6 * time.Second
	case Recording(e.Resource) == "rune.water.prepare" || Recording(e.Resource) == "rune.power.prepare" || Recording(e.Resource) == "day.execute" || Recording(e.Resource) == "night.execute":
		return 6 * time.Second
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
	var partner, combined string
	switch e.Resource {
	case "wisdom.prepare":
		partner, combined = "rune.power.prepare", Combined
	case "tormentor.execute":
		partner, combined = "night.execute", TormentorNight
	}
	if partner != "" {
		for i, r := range q.pending {
			if r.Resource == partner && r.Trigger == e.Trigger {
				q.pending = slices.Delete(q.pending, i, i+1)
				q.CombinedCount++
				e.Resource = combined
				q.busyUntil += duration(r)
				break
			}
		}
	}
	return &e
}
