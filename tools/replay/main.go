package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/reminder"
	"timer/internal/replay"
)

func main() {
	speed := flag.Float64("speed", 0, "0 deterministic, 1 real time, 10 accelerated")
	rules := flag.String("rules", "", "custom rules.json")
	flag.Parse()
	engine := reminder.Engine{Config: reminder.Preset("")}
	if *rules != "" {
		b, e := os.ReadFile(*rules)
		if e != nil {
			log.Fatal(e)
		}
		c, e := reminder.Parse(string(b))
		if e != nil {
			log.Fatal(e)
		}
		engine.Replace(c)
	}
	f, e := os.Open(flag.Arg(0))
	if e != nil {
		log.Fatal(e)
	}
	defer f.Close()
	s := match.State{Connection: match.Waiting}
	e = replay.Run(f, *speed, func(now time.Duration, p *gsi.Packet) {
		s.Tick(now)
		if s.Connection == match.Stale {
			engine.Break()
		}
		if p != nil {
			s.Update(*p, now)
		}
		clock := "—"
		if s.Clock != nil {
			clock = fmt.Sprint(*s.Clock)
		}
		fmt.Println(now, s.Connection, s.Phase, s.Mode, clock, s.Blocked())
		due, _ := engine.Step(s)
		for _, ev := range due {
			fmt.Println(" >", ev.Resource, ev.Trigger, ev.Target)
		}
	})
	if e != nil {
		log.Fatal(e)
	}
}
