package gsi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Packet deliberately excludes auth, Steam IDs, names and other player statistics.
type Packet struct {
	Map *struct {
		Clock  *int            `json:"clock_time"`
		ID     json.RawMessage `json:"matchid,omitempty"`
		State  string          `json:"game_state"`
		Paused *bool           `json:"paused"`
		Name   string          `json:"name,omitempty"`
		Replay bool            `json:"is_replay,omitempty"`
	} `json:"map"`
	Player struct {
		Team     string          `json:"team_name,omitempty"`
		Activity string          `json:"activity,omitempty"`
		Team2    json.RawMessage `json:"team2,omitempty"`
		Team3    json.RawMessage `json:"team3,omitempty"`
	} `json:"player"`
}

func (p Packet) ID() uint64 {
	if p.Map == nil {
		return 0
	}
	id, e := strconv.ParseUint(strings.Trim(string(p.Map.ID), "\""), 10, 64)
	if e != nil || id >= 1<<63 {
		return 0
	}
	return id
}
func Decode(b []byte, token string) (Packet, error) {
	var wire struct {
		Packet
		Auth struct{ Token string }
	}
	if json.Unmarshal(b, &wire) != nil || !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
		return Packet{}, errors.New("invalid packet")
	}
	if token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(wire.Auth.Token)) != 1 {
		return Packet{}, ErrAuth
	}
	if m := wire.Map; m != nil && m.Clock != nil && (*m.Clock < -3600 || *m.Clock > 604800) {
		return Packet{}, errors.New("invalid clock")
	}
	return wire.Packet, nil
}

var ErrAuth = errors.New("unauthorized")

func Server(token string, accept func(Packet)) *http.Server {
	return &http.Server{Addr: Address, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(404)
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 128<<10))
		if e != nil {
			w.WriteHeader(413)
			return
		}
		p, e := Decode(b, token)
		if token == "" || e == ErrAuth {
			w.WriteHeader(403)
			return
		}
		if e != nil {
			w.WriteHeader(400)
			return
		}
		accept(p)
		w.WriteHeader(200)
	})}
}
