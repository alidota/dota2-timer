package voicepack

import (
	"slices"
	"testing"
)

func TestDevelopmentTone(t *testing.T) {
	pcm := Tone()
	if len(pcm) != 2880 || slices.Max(pcm) < 5000 || slices.Min(pcm) > -5000 || pcm[0] != 0 || pcm[len(pcm)-1] != 0 {
		t.Fatal("unexpected PCM envelope")
	}
}
