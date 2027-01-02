package media

import "bytes"

// IsAnimatedWebP reports whether buffer looks like an animated WebP (ANIM/ANMF chunks).
func IsAnimatedWebP(content []byte) bool {
	if len(content) < 12 {
		return false
	}
	if !bytes.Equal(content[0:4], []byte("RIFF")) || !bytes.Equal(content[8:12], []byte("WEBP")) {
		return false
	}
	return bytes.Contains(content, []byte("ANIM")) || bytes.Contains(content, []byte("ANMF"))
}
