package vc1

import (
	"fmt"
	"testing"
)

func sprintfMB(mbx, mby, b, i, got, want int) string {
	return fmt.Sprintf("MB(%d,%d) blk%d coeff%d got=%d want=%d", mbx, mby, b, i, got, want)
}

// TestM3InverseTransform decodes every I-frame block, applies the VC-1 inverse
// 8x8 transform, and compares the residual to the ffmpeg oracle (TRB lines).
func TestM3InverseTransform(t *testing.T) {
	s := primarySample(t)
	oracle := loadOracle(t, s.oracle)
	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	f := dec.newIFrame(ph, payload)

	var out mbBlocks
	blocksOK, total := 0, 0
	firstBad := ""
	for mby := 0; mby < f.mbH; mby++ {
		for mbx := 0; mbx < f.mbW; mbx++ {
			if err := f.decodeMB(mbx, mby, &out); err != nil {
				t.Fatalf("MB(%d,%d): %v", mbx, mby, err)
			}
			ref := oracle[[2]int{mbx, mby}]
			for b := 0; b < 6; b++ {
				blk := out[b]
				invTransform8x8(&blk)
				total++
				good := true
				for i := 0; i < 64; i++ {
					if int(blk[i]) != ref.trans[b][i] {
						good = false
						if firstBad == "" {
							firstBad = sprintfMB(mbx, mby, b, i, int(blk[i]), ref.trans[b][i])
						}
						break
					}
				}
				if good {
					blocksOK++
				}
			}
		}
	}
	t.Logf("transformed blocks exact: %d/%d", blocksOK, total)
	if blocksOK != total {
		t.Errorf("%d/%d blocks mismatch; first: %s", total-blocksOK, total, firstBad)
	}
}
