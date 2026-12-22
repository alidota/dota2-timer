package gsi

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Address = "127.0.0.1:45720"
const Heartbeat = 2
const name = "game/dota/cfg/gamestate_integration/gamestate_integration_dotatimer.cfg"

type SetupStatus string

const (
	Missing SetupStatus = "缺少配置"
	Invalid SetupStatus = "需要修复"
	Ready   SetupStatus = "配置正常"
	Failed  SetupStatus = "操作失败"
)

func Token(dir string) (string, error) {
	p := filepath.Join(dir, "token")
	b, e := os.ReadFile(p)
	if errors.Is(e, os.ErrNotExist) {
		s := rand.Text()
		return s, os.WriteFile(p, []byte(s), 0600)
	}
	if e != nil {
		return "", e
	}
	if len(b) < 26 || strings.Trim(string(b), "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return "", errors.New("本地令牌损坏")
	}
	return string(b), nil
}
func Replace(root *os.Root, path string, b []byte) error {
	tmp := path + "." + rand.Text() + ".tmp"
	f, e := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer root.Remove(tmp)
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	return root.Rename(tmp, path)
}
func Configure(game, token, action string) (SetupStatus, error) {
	r, e := os.OpenRoot(game)
	if e != nil {
		return Failed, e
	}
	defer r.Close()
	expected := fmt.Sprintf(`"Dota Timer v1"
{
 "uri" "http://%s/"
 "timeout" "3.0"
 "buffer" "0.1"
 "throttle" "0.25"
 "heartbeat" "%d.0"
 "data"
 {
  "map" "1"
  "player" "1"
 }
 "auth"
 {
  "token" "%s"
 }
}
`, Address, Heartbeat, token)
	i, e := r.Lstat(name)
	status := Missing
	if e == nil {
		if !i.Mode().IsRegular() || i.Size() > 65536 {
			return Failed, errors.New("异常配置文件，拒绝修改")
		}
		b, e := r.ReadFile(name)
		if e != nil {
			return Failed, e
		}
		status = Invalid
		if strings.ReplaceAll(string(b), "\r\n", "\n") == expected {
			status = Ready
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return Failed, e
	}
	if action == "remove" && status != Missing {
		return Missing, r.Remove(name)
	}
	if action == "install" && status != Ready {
		if e = r.MkdirAll(filepath.Dir(name), 0755); e != nil {
			return Failed, e
		}
		if e = Replace(r, name, []byte(expected)); e != nil {
			return Failed, e
		}
		return Ready, nil
	}
	return status, nil
}
