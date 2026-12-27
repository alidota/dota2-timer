// Package reminder schedules exclusively on authoritative game seconds.
package reminder

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"timer/internal/match"
)

//go:embed defaults.json
var defaults []byte

const Version = "7.42-dev.5"

type Config struct {
	Version string
	Rules   []Rule
}
type Rule struct {
	ID, Name, Clip  string
	Type            string
	Start, Interval int
	Times, Before   []int
	Until           *int
	Priority, Late  int
	Channels, Roles []string
	Enabled         bool
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9.-]{0,63}$`)

func unique(ns []int, low, high int) bool {
	seen := map[int]bool{}
	for _, n := range ns {
		if n < low || n > high || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}
func Parse(raw string) (Config, error) {
	var c Config
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if len(raw) > 256<<10 || !json.Valid([]byte(raw)) || d.Decode(&c) != nil || (c.Version != Version && c.Version != "7.42-dev.4" && c.Version != "7.42-dev.3" && c.Version != "7.42-dev.2" && c.Version != "7.42-dev.1") || len(c.Rules) > 100 {
		return Config{}, errors.New("请检查规则版本、字段和 JSON 格式")
	}
	ids := map[string]bool{}
	for _, r := range c.Rules {
		bad := fmt.Errorf("规则无效或重复：%s", r.ID)
		if !identifier.MatchString(r.ID) || ids[r.ID] || !identifier.MatchString(r.Clip) || strings.TrimSpace(r.Name) == "" || len(r.Name) > 128 {
			return Config{}, bad
		}
		ids[r.ID] = true
		if r.Late < 0 || r.Late > 60 || r.Priority < 0 || r.Priority > 100 || len(r.Before) == 0 || len(r.Before) > 12 || !unique(r.Before, 0, 3600) || r.Start < -3600 || r.Start > 604800 || r.Until != nil && (*r.Until < r.Start || *r.Until > 604800) {
			return Config{}, bad
		}
		if len(r.Channels) == 0 || len(r.Channels) > 2 {
			return Config{}, bad
		}
		for _, ch := range r.Channels {
			if ch != "audio" && ch != "overlay" {
				return Config{}, bad
			}
		}
		switch r.Type {
		case "once":
			if len(r.Times) > 0 || r.Interval != 0 {
				return Config{}, bad
			}
		case "list":
			if len(r.Times) == 0 || len(r.Times) > 256 || !unique(r.Times, r.Start, 604800) || r.Interval != 0 {
				return Config{}, bad
			}
		case "recurring":
			if r.Interval <= r.Late || r.Interval > 604800 || len(r.Times) > 0 {
				return Config{}, bad
			}
		default:
			return Config{}, bad
		}
	}
	if c.Version != Version {
		if c.Version != "7.42-dev.4" {
			upgrade(&c)
		}
		c.Version = Version
		upgradeRunes(&c, ids["rune.power.late"])
	}
	return c, nil
}

func upgradeRunes(c *Config, hasLate bool) {
	for i := range c.Rules {
		r := &c.Rules[i]
		if r.ID == "rune.water" && r.Type == "list" && slices.Equal(r.Times, []int{120, 240}) && slices.Equal(r.Before, []int{20}) {
			r.Before = []int{30}
		}
	}
	if !hasLate && len(c.Rules) < 100 {
		for i, r := range c.Rules {
			if r.ID == "rune.power" && r.Type == "recurring" && r.Start == 360 && r.Interval == 120 && r.Until == nil && slices.Equal(r.Before, []int{30}) {
				end := 480
				c.Rules[i].Until = &end
				r.ID, r.Start, r.Before = "rune.power.late", 600, []int{8}
				r.Name = "强化符（10 分钟起）"
				r.Channels = slices.Clone(r.Channels)
				r.Roles = slices.Clone(r.Roles)
				c.Rules = slices.Insert(c.Rules, i+1, r)
				break
			}
		}
	}
}

// Only replace the previous factory values. Preserve custom timings and IDs.
func upgrade(c *Config) {
	oldTiming := c.Version != "7.42-dev.3"
	legacy := c.Version == "7.42-dev.1"
	for i := range c.Rules {
		r := &c.Rules[i]
		if r.ID == "neutral" && r.Type == "recurring" && r.Start == 60 && r.Interval == 60 && r.Until == nil {
			end := 480
			r.Until = &end
			if slices.Equal(r.Before, []int{15, 0}) {
				r.Enabled = false
			}
		}
		if !oldTiming {
			continue
		}
		switch r.ID {
		case "bounty":
			if !legacy {
				continue
			}
			r.Enabled = false
			r.Roles = []string{}
		case "rune.water":
			if slices.Equal(r.Before, []int{15, 0}) {
				r.Before = []int{20}
			}
			if legacy && r.Name == "水符" {
				r.Name = "圣水符"
			}
		case "rune.power", "wisdom":
			if slices.Equal(r.Before, []int{30, 0}) || (legacy && r.ID == "rune.power" && slices.Equal(r.Before, []int{15, 0})) {
				r.Before = []int{30}
			}
		case "lotus":
			if legacy && slices.Equal(r.Before, []int{10}) {
				r.Before = []int{15}
			}
			if r.Type == "recurring" && r.Start == 180 && r.Interval == 180 && r.Until == nil && slices.Equal(r.Before, []int{15}) {
				end := 540
				r.Until = &end
			}
		}
	}
}
func Preset(role string) Config {
	c, e := Parse(string(defaults))
	if e != nil {
		panic(e)
	}
	if role != "" {
		for i, r := range c.Rules {
			c.Rules[i].Enabled = r.ID != "neutral" && r.ID != "bounty" && (role == "all" || slices.Contains(r.Roles, role))
		}
	}
	return c
}

type Key struct {
	Session      uint64
	ID           string
	Target, Lead int
}
type Event struct {
	Key
	Name, Resource             string
	Trigger, Expires, Priority int
	Channels                   []string
}

func (e Event) Valid(at int) bool { return at >= e.Trigger && at <= e.Expires }

type Engine struct {
	Config      Config
	NextOverlay *Event

	session uint64
	seen    map[Key]bool
	last    int
	ready   bool
}

func (e *Engine) Break()           { e.ready = false; e.NextOverlay = nil }
func (e *Engine) Replace(c Config) { e.Config = c; e.Break() }

// Step returns new events and a bounded preview in the same game-time domain.
func (e *Engine) Step(s match.State) (due, next []Event) {
	if e.session != s.Session {
		e.session = s.Session
		e.seen = make(map[Key]bool)
		e.Break()
	}
	if !s.Eligible() {
		e.Break()
		return
	}
	now := *s.Clock
	from := e.last
	if !e.ready || from > now {
		from = now
	}
	e.ready = true
	e.last = now
	for _, r := range e.Config.Rules {
		if !r.Enabled {
			continue
		}
		for _, lead := range r.Before {
			visit := func(target int) {
				if target > 604800 || r.Until != nil && target > *r.Until {
					return
				}
				k := Key{s.Session, r.ID, target, lead}
				trigger := target - lead
				if trigger <= from || e.seen[k] {
					return
				}
				clip := r.Clip + ".execute"
				expires := trigger + r.Late
				if lead > 0 {
					clip = r.Clip + ".prepare"
					expires = min(expires, target-1)
				}
				event := Event{k, r.Name, clip, trigger, expires, r.Priority, r.Channels}
				if trigger > now {
					next = append(next, event)
				} else if event.Valid(now) {
					e.seen[k] = true
					due = append(due, event)
				}
			}
			switch r.Type {
			case "once":
				visit(r.Start)
			case "list":
				for _, t := range r.Times {
					visit(t)
				}
			case "recurring":
				// Late is shorter than Interval, so at most one past occurrence remains valid.
				t := r.Start
				if now+lead >= t {
					t += (now + lead - t) / r.Interval * r.Interval
					visit(t)
					t += r.Interval
				}
				for range 5 {
					visit(t)
					t += r.Interval
				}
			}
		}
	}
	slices.SortStableFunc(due, func(a, b Event) int { return b.Priority - a.Priority })
	slices.SortStableFunc(next, func(a, b Event) int {
		if a.Trigger == b.Trigger {
			return b.Priority - a.Priority
		}
		return a.Trigger - b.Trigger
	})
	// Audio-only reminders can fill the entire dashboard preview.
	e.NextOverlay = nil
	for _, item := range next {
		if slices.Contains(item.Channels, "overlay") {
			e.NextOverlay = &item
			break
		}
	}
	return due, next[:min(len(next), 5)]
}
