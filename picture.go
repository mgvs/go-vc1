package vc1

import "fmt"

// pictType is the VC-1 picture (frame) type.
type pictType int

const (
	picI pictType = iota
	picP
	picB
	picBI
	picSkipped
)

func (t pictType) String() string {
	switch t {
	case picI:
		return "I"
	case picP:
		return "P"
	case picB:
		return "B"
	case picBI:
		return "BI"
	case picSkipped:
		return "Skipped"
	default:
		return "?"
	}
}

// pictureHeader holds the progressive Simple/Main picture-layer fields up to the
// start of the macroblock layer (SMPTE 421M Table 16 for I pictures).
type pictureHeader struct {
	ptype       pictType
	interpfrm   bool
	frmcnt      uint8
	rangeRedFrm bool
	bf          uint8 // buffer fullness (I/P)
	pqindex     uint8
	halfqp      bool
	pquant      uint8
	uniform     bool // uniform (vs nonuniform) quantizer for this frame
	mvrange     uint8
	respic      uint8
	transacfrm  uint8 // frame-level Transform AC coding set index (Cb/Cr in I)
	transacfrm2 uint8 // Transform AC table-2 index (Y in I)
	transdctab  uint8 // intra Transform DC table selector

	// bitOffset is the reader position (in bits) at the first macroblock, for M2.
	bitOffset int
}

// implicitPQuant maps PQINDEX (1..31) to PQUANT under the implicit quantizer
// (QUANTIZER == 0), SMPTE 421M Table 36. Index 0 is reserved/unused.
var implicitPQuant = [32]uint8{
	0,                      // 0: NA
	1, 2, 3, 4, 5, 6, 7, 8, // 1..8  (uniform)
	6, 7, 8, 9, 10, 11, 12, // 9..15 (nonuniform)
	13, 14, 15, 16, 17, 18, 19, 20, // 16..23
	21, 22, 23, 24, 25, 27, 29, 31, // 24..31
}

// readTransACVLC decodes the Transform AC coding-set index (Table 39):
// 0→0, 10→1, 11→2.
func readTransACVLC(r *bitReader) uint8 {
	if r.bit() == 0 {
		return 0
	}
	if r.bit() == 0 {
		return 1
	}
	return 2
}

// readMVRangeVLC decodes MVRANGE (Table 37): 0→0, 10→1, 110→2, 111→3.
func readMVRangeVLC(r *bitReader) uint8 {
	if r.bit() == 0 {
		return 0
	}
	if r.bit() == 0 {
		return 1
	}
	if r.bit() == 0 {
		return 2
	}
	return 3
}

// parsePictureHeaderSM parses a progressive Simple/Main picture header. For M1 it
// fully decodes the I-picture header up to the macroblock layer; P/B headers are
// only partially parsed (their type and shared prefix), to be completed in M5/M7.
func (d *Decoder) parsePictureHeaderSM(payload []byte) (*pictureHeader, error) {
	sh := d.seq
	if sh == nil {
		return nil, ErrUnsupported
	}
	// In Simple/Main, a coded picture of <= 1 byte is a skipped frame (7.1.1.4).
	if len(payload) <= 1 {
		return &pictureHeader{ptype: picSkipped}, nil
	}

	r := newBitReader(payload)
	ph := &pictureHeader{}

	if sh.finterpFlag {
		ph.interpfrm = r.flag()
	}
	ph.frmcnt = uint8(r.u(2))
	if sh.rangeRed {
		ph.rangeRedFrm = r.flag()
	}

	// PTYPE (7.1.1.4).
	if sh.maxBFrames == 0 {
		// Table 33 FLC: 0→I, 1→P.
		if r.bit() == 0 {
			ph.ptype = picI
		} else {
			ph.ptype = picP
		}
	} else {
		// Table 34 VLC: 1→P, 01→I, 00→B/BI.
		switch {
		case r.bit() == 1:
			ph.ptype = picP
		case r.bit() == 1:
			ph.ptype = picI
		default:
			ph.ptype = picB // BI distinguished later by BFRACTION (M7)
		}
	}

	if ph.ptype != picI && ph.ptype != picP {
		// B/BI not needed for thumbnails; full parse deferred to M7.
		return ph, nil
	}

	// Common I/P prefix: buffer fullness + quantizer.
	ph.bf = uint8(r.u(7))
	ph.pqindex = uint8(r.u(5))
	if ph.pqindex == 0 {
		return nil, fmt.Errorf("vc1: PQINDEX == 0 is reserved")
	}
	if ph.pqindex <= 8 {
		ph.halfqp = r.flag()
	}
	switch sh.quantizer {
	case 0: // implicit (Table 36)
		ph.pquant = implicitPQuant[ph.pqindex]
		ph.uniform = ph.pqindex <= 8
	case 1: // explicit, per-frame PQUANTIZER (1=uniform, 0=nonuniform)
		ph.pquant = ph.pqindex
		ph.uniform = r.flag()
	case 2: // nonuniform for all frames
		ph.pquant = ph.pqindex
		ph.uniform = false
	case 3: // uniform for all frames
		ph.pquant = ph.pqindex
		ph.uniform = true
	}

	if ph.ptype == picP {
		// Remaining P-picture header (MVRANGE/MVMODE/…) is M5.
		ph.bitOffset = r.bitPos()
		return ph, nil
	}

	// I picture: finish the header up to the macroblock layer.
	if sh.extendedMV && sh.profile == ProfileMain {
		// Present in main-profile I pictures; the value is ignored for I (7.1.1.9)
		// but the bits must be consumed.
		ph.mvrange = readMVRangeVLC(r)
	}
	if sh.multiRes {
		ph.respic = uint8(r.u(2))
	}
	ph.transacfrm = readTransACVLC(r)  // 7.1.1.11
	ph.transacfrm2 = readTransACVLC(r) // 7.1.1.12 (I frames only)
	ph.transdctab = uint8(r.bit())     // 7.1.1.13

	if r.overrun {
		return nil, fmt.Errorf("vc1: bitstream overrun parsing I picture header")
	}
	ph.bitOffset = r.bitPos()
	return ph, nil
}
