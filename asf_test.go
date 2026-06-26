package vc1

import (
	"os"
	"testing"
)

// TestM0DemuxWMV3 verifies the M0 deliverable: an ASF/.wmv file is split into
// its codec-private sequence header plus an ordered list of frame payloads, with
// FourCC and dimensions recovered from the container, and decodes the first frame.
func TestM0DemuxWMV3(t *testing.T) {
	s := primarySample(t)
	data, err := os.ReadFile(s.wmv)
	if err != nil {
		t.Skipf("sample missing: %v", err)
	}

	dx, err := OpenASF(data)
	if err != nil {
		t.Fatalf("OpenASF: %v", err)
	}

	fourcc, w, h, extradata := dx.Codec()
	if fourcc != "WMV3" {
		t.Errorf("fourcc = %q, want WMV3", fourcc)
	}
	if w <= 0 || h <= 0 {
		t.Errorf("dims = %dx%d, want positive", w, h)
	}
	if len(extradata) == 0 {
		t.Errorf("extradata (sequence header) is empty")
	}

	frames, err := dx.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(frames) == 0 {
		t.Fatalf("no frames demuxed")
	}
	if !frames[0].Keyframe {
		t.Errorf("frame 0 is not flagged as keyframe")
	}

	dec, err := NewDecoder(fourcc, w, h, extradata)
	if err != nil {
		t.Fatalf("NewDecoder: %v", err)
	}
	if dec.Profile() != ProfileMain && dec.Profile() != ProfileSimple {
		t.Errorf("profile = %v, want Simple/Main", dec.Profile())
	}
	fr, err := dec.DecodeFrame(frames[0].Data)
	if err != nil {
		t.Fatalf("DecodeFrame(I): %v", err)
	}
	if fr.Width != w || fr.Height != h || len(fr.Y) != w*h {
		t.Errorf("frame dims = %dx%d Y=%d, want %dx%d Y=%d", fr.Width, fr.Height, len(fr.Y), w, h, w*h)
	}
}
