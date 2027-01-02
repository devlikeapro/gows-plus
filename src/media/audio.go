package media

import (
	"encoding/binary"
	"fmt"
)

// Waveform generates a waveform from the audio content
// 64 number from 0 to 100
func Waveform(content []byte) ([]byte, error) {
	// TODO: implement real PCM-based waveform
	return nil, fmt.Errorf("not implemented")
}

// Duration returns the length of an Ogg Opus buffer in seconds.
// Parses Ogg page granule positions (48 kHz for Opus). Stub used to always fail,
// which left sound-sticker AudioMessage.seconds=0 and broke playback on some clients.
func Duration(content []byte) (float32, error) {
	if len(content) < 27 {
		return 0, fmt.Errorf("audio too short")
	}

	var lastGranule uint64
	found := false
	i := 0
	for i+27 <= len(content) {
		if content[i] != 'O' || content[i+1] != 'g' || content[i+2] != 'g' || content[i+3] != 'S' {
			i++
			continue
		}
		granule := binary.LittleEndian.Uint64(content[i+6 : i+14])
		nseg := int(content[i+26])
		if i+27+nseg > len(content) {
			break
		}
		payload := 0
		for j := 0; j < nseg; j++ {
			payload += int(content[i+27+j])
		}
		pageEnd := i + 27 + nseg + payload
		if pageEnd > len(content) {
			break
		}
		// Granule 0 is common on header pages; keep the last non-zero absolute position.
		if granule != 0 {
			lastGranule = granule
			found = true
		}
		i = pageEnd
	}

	if !found {
		return 0, fmt.Errorf("no ogg opus granule found")
	}

	return float32(lastGranule) / 48000.0, nil
}
