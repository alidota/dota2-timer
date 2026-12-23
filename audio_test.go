package main

import "testing"

func TestAudioSource(t *testing.T) {
	for _, tc := range []struct{ demo, bundled, external, want bool }{
		{false, false, false, false},
		{false, true, false, true},
		{false, false, true, true},
		{true, true, true, false},
	} {
		if audioEnabled(tc.demo, tc.bundled, tc.external) != tc.want {
			t.Fatal(tc)
		}
	}
}
