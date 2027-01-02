package media

import (
	"encoding/binary"
	"math"
	"testing"
)

func buildTestOggPage(granule uint64, payload []byte) []byte {
	header := make([]byte, 27+1)
	copy(header[0:4], "OggS")
	header[4] = 0 // version
	header[5] = 0 // header type
	binary.LittleEndian.PutUint64(header[6:14], granule)
	header[26] = 1
	header[27] = byte(len(payload))
	return append(header, payload...)
}

func TestDurationOggOpus(t *testing.T) {
	var stream []byte
	// Header pages (granule = 0) followed by audio page at 6.5s (312,000 samples @ 48 kHz)
	stream = append(stream, buildTestOggPage(0, []byte("OpusHead\x01\x01\x38\x01\x80\xbb\x00\x00\x00\x00\x00"))...)
	stream = append(stream, buildTestOggPage(0, []byte("OpusTags\x00\x00\x00\x00\x00\x00\x00\x00"))...)
	stream = append(stream, buildTestOggPage(312000, []byte{0xf8, 0xff, 0xfe})...)

	d, err := Duration(stream)
	if err != nil {
		t.Fatalf("Duration: %v", err)
	}
	if math.Abs(float64(d-6.5)) > 0.001 {
		t.Fatalf("unexpected duration %.4f (want 6.5)", d)
	}
}

func TestDurationTooShort(t *testing.T) {
	if _, err := Duration([]byte("nope")); err == nil {
		t.Fatal("expected error for short input")
	}
	// Only header page with granule 0 -> should fail with no non-zero granule
	onlyHeader := buildTestOggPage(0, []byte("OpusHead"))
	if _, err := Duration(onlyHeader); err == nil {
		t.Fatal("expected error when no audio granule exists")
	}
}

func TestIsAnimatedWebP(t *testing.T) {
	if IsAnimatedWebP([]byte("RIFF....WEBP")) {
		t.Fatal("short fake should not be animated")
	}
	buf := append([]byte("RIFF"), make([]byte, 4)...)
	buf = append(buf, []byte("WEBPVP8X")...)
	buf = append(buf, []byte("ANIM")...)
	if !IsAnimatedWebP(buf) {
		t.Fatal("expected animated")
	}
}
