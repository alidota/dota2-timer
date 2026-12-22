//go:build !windows

package steam

import "errors"

func roots() []string        { return nil }
func Running() (bool, error) { return false, errors.New("启动游戏仅支持 Windows") }
