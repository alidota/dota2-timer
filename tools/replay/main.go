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
	"timer/internal/voicepack"
)

func main() {
	speed := flag.Float64("speed", 0, "0 deterministic, 1 real time, 10 accelerated")
	rules := flag.String("rules", "", "custom rules.json")
	audio := flag.String("audio", "", "simulate preview or all (3s per clip)")
	flag.Parse()
	var player voicepack.Player
	switch *audio {
	case "preview":
		player.Duration = voicepack.Preview
	case "all":
		player.Duration = func(reminder.Event) time.Duration { return 3 * time.Second }
	case "":
	default:
		log.Fatal("invalid audio mode")
	}
	var session uint64
	total, played := 0, 0
	report := func() {
		if session != 0 {
			fmt.Printf("session=%d events=%d played=%d combined=%d skipped=%d expired=%d cancelled=%d pending=%d\n", session, total, played, player.CombinedCount, player.Skipped, player.Expired, player.Cancelled, total-played-player.CombinedCount-player.Skipped-player.Expired-player.Cancelled)
		}
	}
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
			player.Stop()
		}
		if p != nil {
			s.Update(*p, now)
		}
		clock := "—"
		if s.Clock != nil {
			clock = fmt.Sprint(*s.Clock)
		}
		if player.Duration != nil {
			if session != s.Session {
				report()
				session = s.Session
				total, played = 0, 0
				player.Queue = voicepack.Queue{}
			}
			due, _ := engine.Step(s)
			total += len(due)
			if player.Update(now, s, due) != nil {
				played++
			}
			return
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
	report()
}
