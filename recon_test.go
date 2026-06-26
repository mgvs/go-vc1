package vc1

import (
	"os"
	"path/filepath"
	"testing"
)

// TestM4PreLoopFilter reconstructs the I-frame (assembly + clamp, no loop filter)
// and compares it byte-for-byte against the pre-loop-filter golden.
func TestM4PreLoopFilter(t *testing.T) {
	s := primarySample(t)
	ref, err := os.ReadFile(s.prelf)
	if err != nil {
		t.Skipf("pre-LF reference missing: %v", err)
	}
	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	f := dec.newIFrame(ph, payload)
	fr, err := f.reconstruct()
	if err != nil {
		t.Fatalf("reconstruct: %v", err)
	}
	if d := diffYUV(fr, ref); d != 0 {
		t.Errorf("%d/%d bytes differ from pre-LF golden", d, len(ref))
	}
}

// TestM4Golden decodes the first I-frame of every discovered sample (full
// pipeline, incl. loop filter) and compares it byte-for-byte to its golden YUV.
// Discovered samples exercise different AC coding sets and escape modes.
func TestM4Golden(t *testing.T) {
	samples := discoverSamples(t)
	if len(samples) == 0 {
		t.Skip("no test samples in testdata/")
	}
	for _, s := range samples {
		t.Run(filepath.Base(s.wmv), func(t *testing.T) {
			ref, err := os.ReadFile(s.yuv)
			if err != nil {
				t.Skipf("golden missing: %v", err)
			}
			dec, payload := decodeFirst(t, s.wmv)
			fr, err := dec.DecodeFrame(payload)
			if err != nil {
				t.Fatalf("DecodeFrame: %v", err)
			}
			if len(fr.Y)+len(fr.Cb)+len(fr.Cr) != len(ref) {
				t.Fatalf("size %d, want %d", len(fr.Y)+len(fr.Cb)+len(fr.Cr), len(ref))
			}
			if d := diffYUV(fr, ref); d != 0 {
				t.Errorf("%d/%d bytes differ from golden", d, len(ref))
			} else {
				t.Logf("golden match: %dx%d, %d bytes", fr.Width, fr.Height, len(ref))
			}
		})
	}
}

// diffYUV counts byte differences between a decoded frame (Y|Cb|Cr) and a planar
// reference buffer.
func diffYUV(fr *Frame, ref []byte) int {
	got := append(append(append([]byte{}, fr.Y...), fr.Cb...), fr.Cr...)
	if len(got) != len(ref) {
		return len(got) + len(ref)
	}
	d := 0
	for i := range got {
		if got[i] != ref[i] {
			d++
		}
	}
	return d
}
