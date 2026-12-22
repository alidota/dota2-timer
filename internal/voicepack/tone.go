// Package voicepack provides only synthetic test material in community builds.
package voicepack

import "math"

// Tone returns 120 ms of mono 16-bit PCM at 24 kHz.
func Tone() []int16 {
	s := make([]int16, 2880)
	for i := range s {
		t := float64(i) / 24000
		s[i] = int16(6000 * math.Sin(2*math.Pi*660*t) * math.Sin(math.Pi*float64(i)/float64(len(s)-1)))
	}
	return s
}
