package vc1

import "testing"

// TestM1SeqHeader checks the STRUCT_C parser against a known Main-profile bit
// pattern, including the mandated reserved-bit validation.
func TestM1SeqHeader(t *testing.T) {
	sh, err := parseStructC([]byte{0x4e, 0x39, 0x1a, 0x01})
	if err != nil {
		t.Fatalf("parseStructC: %v", err)
	}
	want := seqHeader{
		profileRaw: 4, profile: ProfileMain,
		frmrtqPostproc: 7, bitrtqPostproc: 3,
		loopFilter: true, multiRes: false, fastUVMC: false, extendedMV: false,
		dquant: 1, vsTransform: true, overlap: true, syncMarker: false,
		rangeRed: false, maxBFrames: 0, quantizer: 0, finterpFlag: false,
	}
	if *sh != want {
		t.Errorf("STRUCT_C mismatch:\n got  %+v\n want %+v", *sh, want)
	}

	// Reserved-bit validation must reject a corrupted header.
	if _, err := parseStructC([]byte{0x4e, 0x39, 0x1a, 0x00}); err == nil {
		t.Errorf("expected error on bad reserved bits (Res6 cleared)")
	}
}

// TestM1PictureHeaders parses a discovered sample's first frame and checks it is
// a keyframe (I) with in-range quantizer fields.
func TestM1PictureHeaders(t *testing.T) {
	dec, payload := loadFrame0(t)
	ph, err := dec.parsePictureHeaderSM(payload)
	if err != nil {
		t.Fatalf("parsePictureHeaderSM: %v", err)
	}
	if ph.ptype != picI {
		t.Errorf("frame 0 type = %v, want I", ph.ptype)
	}
	if ph.pqindex < 1 || ph.pqindex > 31 {
		t.Errorf("PQINDEX = %d out of range", ph.pqindex)
	}
	if ph.pquant < 1 || ph.pquant > 31 {
		t.Errorf("PQUANT = %d out of range", ph.pquant)
	}
	t.Logf("I-frame hdr: pqindex=%d pquant=%d uniform=%v transacfrm=%d transacfrm2=%d transdctab=%d",
		ph.pqindex, ph.pquant, ph.uniform, ph.transacfrm, ph.transacfrm2, ph.transdctab)
}
