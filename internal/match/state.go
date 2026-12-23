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
	Connection  ConnectionStatus
	Phase       MatchPhase
	Mode        string
	Clock       *int
	Session     uint64
	issues      string
	last        time.Duration
	id          uint64
	nextGame    bool
	reachedPlay bool
}

func (s State) Eligible() bool { return s.Blocked() == "" }
func (s State) Blocked() string {
	if s.Connection != Connected {
		return string(s.Connection) + "，等待有效数据"
	}
	if s.Phase == Paused || s.Phase == End || s.Phase == Idle || s.Phase == "准备中" {
		return string(s.Phase)
	}
	if s.issues != "" {
		return s.issues
	}
	if s.Phase != Active && s.Phase != Pre {
		return "无法识别 map.game_state"
	}
	if s.Mode != "玩家" {
		return "未确认玩家视角 · " + s.Mode
	}
	if s.Clock == nil {
		return "缺少 clock_time"
	}
	if s.Session == 0 {
		return "等待比赛开始"
	}
	return ""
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
	s.issues = ""
	s.Phase = Unknown
	m := p.Map
	if m == nil {
		s.Phase = Idle
		return
	}
	s.Clock = m.Clock
	team := strings.ToLower(p.Player.Team)
	switch {
	case m.Replay:
		s.Mode = "录像"
	case strings.Contains(strings.ToLower(m.Name), "demo") || strings.Contains(m.Name, "training"):
		s.Mode = "训练"
	case p.Player.Team2 != nil || p.Player.Team3 != nil || team == "spectator":
		s.Mode = "观战或录像"
	default:
		var reasons []string
		if team != "radiant" && team != "dire" && team != "2" && team != "3" {
			reasons = append(reasons, "team_name 未识别")
		}
		if p.Player.Activity != "playing" {
			reasons = append(reasons, "activity 非 playing 或缺失")
		}
		if m.Name != "dota" && m.Name != "start" {
			reasons = append(reasons, "map.name 未识别")
		}
		if len(reasons) == 0 {
			s.Mode = "玩家"
		}
		if m.Paused == nil {
			reasons = append(reasons, "缺少 paused")
		}
		if m.Clock == nil {
			reasons = append(reasons, "缺少 clock_time")
		}
		s.issues = strings.Join(reasons, "，")
	}
	switch m.State {
	case "DOTA_GAMERULES_STATE_POST_GAME":
		s.Phase = End
		if s.Mode == "玩家" || s.Mode == "未知" {
			s.nextGame = true
		}
	case "DOTA_GAMERULES_STATE_DISCONNECT":
		s.Phase = End
	case "DOTA_GAMERULES_STATE_PRE_GAME", "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS":
		if m.Paused == nil || m.Clock == nil {
			return
		}
		if s.Mode == "玩家" {
			s.trackSession(p.ID(), m.State == "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS")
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
		if s.Mode == "玩家" || s.Mode == "未知" {
			s.nextGame = true
		}
	}
}

// trackSession runs only for confirmed player frames. A missing or late ID
// must not clear deduplication state. Clock rollback alone never starts a game.
func (s *State) trackSession(id uint64, inPlay bool) {
	changedID := id != 0 && s.id != 0 && s.id != id
	backToPre := s.reachedPlay && !inPlay
	if s.Session == 0 || s.nextGame || backToPre || changedID {
		s.Session++
		s.id = 0
		s.nextGame = false
	}
	if id != 0 {
		s.id = id
	}
	s.reachedPlay = inPlay
}
