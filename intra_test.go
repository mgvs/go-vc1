package vc1

import "testing"

// TestM2MBHeaderFirst checks the first I-macroblock's CBPCY and ACPRED against
// the oracle.
func TestM2MBHeaderFirst(t *testing.T) {
	s := primarySample(t)
	oracle := loadOracle(t, s.oracle)
	ref := oracle[[2]int{0, 0}]

	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	if ph.ptype != picI {
		t.Fatalf("frame 0 type = %v, want I", ph.ptype)
	}
	f := dec.newIFrame(ph, payload)
	mb, ok := f.readMBHeader()
	if !ok {
		t.Fatalf("readMBHeader failed")
	}
	if mb.cbpRaw != ref.cbp {
		t.Errorf("MB(0,0) cbp = %d, want %d (oracle)", mb.cbpRaw, ref.cbp)
	}
	acp := 0
	if mb.acpred {
		acp = 1
	}
	if acp != ref.acpred {
		t.Errorf("MB(0,0) acpred = %d, want %d (oracle)", acp, ref.acpred)
	}
}

// TestM2DCStepSize checks DCStepSize derivation (SMPTE 421M §8.1.3.3).
func TestM2DCStepSize(t *testing.T) {
	cases := map[int]int{1: 2, 2: 4, 3: 8, 4: 8, 5: 8, 6: 9, 7: 9, 8: 10, 31: 21}
	for mq, want := range cases {
		if got := dcStepSize(mq); got != want {
			t.Errorf("dcStepSize(%d) = %d, want %d", mq, got, want)
		}
	}
}

// TestM2BlockDCFirst checks the DC of MB(0,0) block 0 against the oracle. At the
// top-left corner all DC neighbours are unavailable, so the default predictor is
// used; DC = (default_pred + diff) * DCStepSize.
func TestM2BlockDCFirst(t *testing.T) {
	s := primarySample(t)
	oracle := loadOracle(t, s.oracle)
	want := oracle[[2]int{0, 0}].blocks[0][0]

	dec, payload := decodeFirst(t, s.wmv)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	f := dec.newIFrame(ph, payload)
	if _, ok := f.readMBHeader(); !ok {
		t.Fatalf("readMBHeader failed")
	}
	dc, _, ok := f.blockDC(0, 0, 0, true)
	if !ok {
		t.Fatalf("blockDC failed")
	}
	if dc != want {
		t.Errorf("MB(0,0) block0 DC = %d, want %d (oracle)", dc, want)
	}
}
