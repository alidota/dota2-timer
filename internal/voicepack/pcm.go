package voicepack

import "encoding/binary"

// Beep wraps the synthetic tone in a mono PCM WAV.
func Beep() []byte {
	samples := Tone()
	b := make([]byte, 44+2*len(samples))
	copy(b, "RIFF")
	copy(b[8:], "WAVEfmt ")
	copy(b[36:], "data")
	le := binary.LittleEndian
	le.PutUint32(b[4:], uint32(len(b)-8))
	le.PutUint32(b[16:], 16)
	le.PutUint16(b[20:], 1)
	le.PutUint16(b[22:], 1)
	le.PutUint32(b[24:], 24000)
	le.PutUint32(b[28:], 48000)
	le.PutUint16(b[32:], 2)
	le.PutUint16(b[34:], 16)
	le.PutUint32(b[40:], uint32(len(b)-44))
	for i, v := range samples {
		le.PutUint16(b[44+i*2:], uint16(v))
	}
	return b
}

// Adjust scales a copy of signed mono PCM, leaving other applications untouched.
func Adjust(b []byte, level int) []byte { return adjust(b, level, false) }

// WithCue prefixes the validated voice samples with a short rune cue.
func WithCue(b []byte, level int) []byte { return adjust(b, level, true) }

func adjust(b []byte, level int, cue bool) []byte {
	if len(b) < 44 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" || level < 0 || level > 100 {
		return nil
	}
	le := binary.LittleEndian
	valid := false
	for pos := 12; pos <= len(b)-8; {
		size := int(le.Uint32(b[pos+4:]))
		kind := string(b[pos : pos+4])
		pos += 8
		if size < 0 || size > len(b)-pos {
			return nil
		}
		part := b[pos : pos+size]
		switch kind {
		case "fmt ":
			if size < 16 {
				return nil
			}
			format := le.Uint16(part)
			pcm := format == 1 || format == 65534 && size >= 40 && le.Uint32(part[24:]) == 1
			valid = pcm && le.Uint16(part[2:]) == 1 && le.Uint32(part[4:]) == 24000 && le.Uint16(part[14:]) == 16
		case "data":
			if !valid || size == 0 || size%2 != 0 {
				return nil
			}
			out := append([]byte(nil), b...)
			if cue {
				out = append(Beep(), part...)
				le.PutUint32(out[4:], uint32(len(out)-8))
				le.PutUint32(out[40:], uint32(len(out)-44))
				pos = 44
				part = out[pos:]
				size = len(part)
			}
			for j := 0; j < size; j += 2 {
				sample := int(int16(le.Uint16(part[j:])))
				le.PutUint16(out[pos+j:], uint16(sample*level/100))
			}
			return out
		}
		pos += size + size%2
	}
	return nil
}
