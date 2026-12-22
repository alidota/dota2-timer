package match

import (
	"strings"
	"time"
	"timer/internal/gsi"
)

type ConnectionStatus string
type MatchPhase string

const (
	Waiting   ConnectionStatus = "等待游戏"
	Connected ConnectionStatus = "已连接"
	Stale     ConnectionStatus = "数据中断"
	Active    MatchPhase       = "进行中"
	Pre       MatchPhase       = "赛前"
	End       MatchPhase       = "已结束"
	Paused    MatchPhase       = "暂停"
	Unknown   MatchPhase       = "未知"
	Idle      MatchPhase       = "无比赛"
)

type State struct {
	Connection ConnectionStatus
	Phase      MatchPhase
	Mode       string
	Clock      *int
	Session    uint64
	last       time.Duration
	id         uint64
}

func (s State) Eligible() bool {
	return s.Connection == Connected && (s.Phase == Active || s.Phase == Pre) && s.Mode == "玩家" && s.Clock != nil && s.Session != 0
}
func (s *State) Tick(now time.Duration) {
	if s.Connection == Connected && now-s.last >= 3*gsi.Heartbeat*time.Second {
		s.Connection = Stale
	}
}
func (s *State) Update(p gsi.Packet, now time.Duration) {
	s.last = now
	s.Connection = Connected
	s.Clock = nil
	s.Mode = "未知"
	s.Phase = Unknown
	m := p.Map
	if m == nil {
		s.Phase = Idle
		return
	}
	s.Clock = m.Clock
	id := p.ID()
	if id != 0 && s.id != id {
		s.id = id
		s.Session++
	}
	team := strings.ToLower(p.Player.Team)
	switch {
	case m.Replay:
		s.Mode = "录像"
	case strings.Contains(strings.ToLower(m.Name), "demo") || strings.Contains(m.Name, "training"):
		s.Mode = "训练"
	case p.Player.Team2 != nil || p.Player.Team3 != nil || team == "spectator":
		s.Mode = "观战或录像"
	case id != 0 && (team == "radiant" || team == "dire" || team == "2" || team == "3") && p.Player.Activity == "playing" && (m.Name == "dota" || m.Name == "start"):
		s.Mode = "玩家"
	}
	switch m.State {
	case "DOTA_GAMERULES_STATE_POST_GAME", "DOTA_GAMERULES_STATE_DISCONNECT":
		s.Phase = End
	case "DOTA_GAMERULES_STATE_PRE_GAME", "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS":
		if m.Paused == nil || m.Clock == nil {
			return
		}
		if *m.Paused {
			s.Phase = Paused
		} else if m.State == "DOTA_GAMERULES_STATE_PRE_GAME" {
			s.Phase = Pre
		} else {
			s.Phase = Active
		}
	case "DOTA_GAMERULES_STATE_HERO_SELECTION", "DOTA_GAMERULES_STATE_STRATEGY_TIME", "DOTA_GAMERULES_STATE_TEAM_SHOWCASE", "DOTA_GAMERULES_STATE_WAIT_FOR_MAP_TO_LOAD":
		s.Phase = "准备中"
	}
}
