//go:build privatevoice

package main

import _ "embed"

// The private build stages only these four files outside the checkout.
// Static strings keep PlaySoundW's asynchronous buffers alive for the process.
var (
	//go:embed voice/lotus.prepare.wav
	lotus string
	//go:embed voice/wisdom.execute.wav
	wisdom string
	//go:embed voice/tormentor.execute.wav
	tormentor string
	//go:embed voice/pull.execute.wav
	pull string
)

func init() {
	bundledVoice = map[string]string{
		"lotus.prepare":     lotus,
		"wisdom.execute":    wisdom,
		"tormentor.execute": tormentor,
		"pull.execute":      pull,
	}
}
