package vc1

import (
	"fmt"
	"testing"
)

// TestM2FullFrame decodes every macroblock of the I-frame and compares all six
// blocks of each to the instrumented-ffmpeg oracle. This is the M2 done-when:
// dequantized coefficients match ffmpeg per-MB across the whole frame.
func TestM2FullFrame(t *testing.T) {
	s := primarySample(t)
	oracle := loadOracle(t, s.oracle)
	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	if ph.ptype != picI {
		t.Fatalf("frame 0 type = %v, want I", ph.ptype)
	}
	f := dec.newIFrame(ph, payload)

	var out mbBlocks
	mbsOK, firstBad := 0, ""
	totalBlocks, badBlocks := 0, 0
	for mby := 0; mby < f.mbH; mby++ {
		for mbx := 0; mbx < f.mbW; mbx++ {
			if err := f.decodeMB(mbx, mby, &out); err != nil {
				t.Fatalf("MB(%d,%d): %v", mbx, mby, err)
			}
			ref := oracle[[2]int{mbx, mby}]
			mbGood := true
			for b := 0; b < 6; b++ {
				for i := 0; i < 64; i++ {
					totalBlocks++ // counts coeffs lazily below; corrected later
					if int(out[b][i]) != ref.blocks[b][i] {
						badBlocks++
						mbGood = false
						if firstBad == "" {
							firstBad = fmt.Sprintf("MB(%d,%d) blk%d coeff%d got=%d want=%d", mbx, mby, b, i, out[b][i], ref.blocks[b][i])
						}
						break
					}
				}
			}
			if mbGood {
				mbsOK++
			}
		}
	}
	total := f.mbW * f.mbH
	t.Logf("MBs exact: %d/%d", mbsOK, total)
	if mbsOK != total {
		t.Errorf("%d/%d MBs mismatch; first: %s", total-mbsOK, total, firstBad)
	}
}
