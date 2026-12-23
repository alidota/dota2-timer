package voicepack

import (
	"time"
	"timer/internal/match"
	"timer/internal/reminder"
)

type Player struct {
	Queue
	Duration func(reminder.Event) time.Duration
	Output   func(string) bool
	session  uint64
	last     int
	active   bool
}

func (p *Player) Stop() {
	if p.active && p.Output != nil {
		p.Output("")
	}
	p.active = false
	p.Reset()
}
func (p *Player) Update(now time.Duration, s match.State, due []reminder.Event) *reminder.Event {
	if p.Duration == nil {
		return nil
	}
	if !s.Eligible() {
		p.Stop()
		return nil
	}
	if p.session != s.Session || *s.Clock < p.last {
		p.Stop()
	}
	// Repeated packets at the same game second must not drain the queue.
	if p.session == s.Session && p.last == *s.Clock && len(due) == 0 {
		return nil
	}
	p.session, p.last = s.Session, *s.Clock
	e := p.Step(now, p.last, due, p.Duration)
	if e != nil && p.Output != nil {
		p.active = p.Output(e.Resource)
		if !p.active {
			p.busyUntil = 0
			return nil
		}
	}
	return e
}
