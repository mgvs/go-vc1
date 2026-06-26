package vc1

import "testing"

// TestM2BlockACFirst decodes the first macroblock's block 0 (luma, coded) fully
// — DC + AC run-level + dequant — and compares all 64 coefficients to the
// oracle. At the top-left corner there are no neighbours, so AC prediction is a
// no-op.
func TestM2BlockACFirst(t *testing.T) {
	s := primarySample(t)
	oracle := loadOracle(t, s.oracle)
	want := oracle[[2]int{0, 0}].blocks[0]

	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	f := dec.newIFrame(ph, payload)
	mbh, ok := f.readMBHeader()
	if !ok {
		t.Fatalf("readMBHeader failed")
	}
	coded0 := (mbh.cbpRaw>>5)&1 == 1 // block 0 = bit 5

	var blk [64]int32
	if err := f.decodeIntraBlock(0, 0, 0, true, coded0, mbh.acpred, acSetIntra(int(ph.transacfrm2), ph.pqindex <= 8), &blk); err != nil {
		t.Fatalf("decodeIntraBlock: %v", err)
	}
	for i := 0; i < 64; i++ {
		if int(blk[i]) != want[i] {
			t.Errorf("coeff[%d] = %d, want %d", i, blk[i], want[i])
		}
	}
	if !t.Failed() {
		t.Logf("MB(0,0) block0: all 64 coeffs match oracle (DC=%d)", blk[0])
	}
}
