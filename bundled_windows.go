//go:build privatevoice

package main

import (
	"embed"
	"strings"
)

// The private build stages only the allowlisted WAV files.
//
//go:embed voice/*.wav
var recordings embed.FS

func init() {
	bundledVoice = make(map[string]string)
	files, err := recordings.ReadDir("voice")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		data, err := recordings.ReadFile("voice/" + file.Name())
		if err != nil {
			panic(err)
		}
		bundledVoice[strings.TrimSuffix(file.Name(), ".wav")] = string(data)
	}
}
