package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/replay"
)

func main() {
	speed := flag.Float64("speed", 0, "0 deterministic, 1 real time, 10 accelerated")
	flag.Parse()
	f, e := os.Open(flag.Arg(0))
	if e != nil {
		log.Fatal(e)
	}
	defer f.Close()
	s := match.State{Connection: match.Waiting}
	e = replay.Run(f, *speed, func(now time.Duration, p *gsi.Packet) {
		s.Tick(now)
		if p != nil {
			s.Update(*p, now)
		}
		clock := "—"
		if s.Clock != nil {
			clock = fmt.Sprint(*s.Clock)
		}
		fmt.Println(now, s.Connection, s.Phase, s.Mode, clock)
	})
	if e != nil {
		log.Fatal(e)
	}
}
