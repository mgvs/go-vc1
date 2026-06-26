package vc1

// Intra DC differential decode, DC prediction and DC inverse-quantization for
// Simple/Main I pictures (SMPTE 421M §8.1.3.1–8.1.3.3).

// DC prediction direction (also reused for AC prediction in M2.5).
const (
	predLeft = 0
	predTop  = 1
)

var (
	dcLowLumaVLC    = newVLC(dcLowLumaCodes[:])
	dcLowChromaVLC  = newVLC(dcLowChromaCodes[:])
	dcHighLumaVLC   = newVLC(dcHighLumaCodes[:])
	dcHighChromaVLC = newVLC(dcHighChromaCodes[:])
)

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// dcStepSize derives DCStepSize from MQUANT (SMPTE 421M §8.1.3.3).
func dcStepSize(mquant int) int {
	switch {
	case mquant == 1 || mquant == 2:
		return 2 * mquant
	case mquant == 3 || mquant == 4:
		return 8
	default: // >= 5
		return mquant/2 + 6
	}
}

// decodeDCDiff decodes one DC differential (DCCOEF + escape/extquant + sign),
// per the pseudo-code of Figure 37. luma selects the luma vs chroma VLC.
func (f *iFrameDecoder) decodeDCDiff(luma bool) (int, bool) {
	var v *vlc
	switch {
	case f.ph.transdctab == 0 && luma:
		v = dcLowLumaVLC
	case f.ph.transdctab == 0:
		v = dcLowChromaVLC
	case luma:
		v = dcHighLumaVLC
	default:
		v = dcHighChromaVLC
	}
	sym, ok := v.decode(f.r)
	if !ok {
		return 0, false
	}
	dcdiff := int(sym)
	if dcdiff != 0 {
		q := int(f.ph.pquant) // MQUANT == PQUANT for Simple/Main I pictures
		if dcdiff == dcEscapeSym {
			switch q {
			case 1:
				dcdiff = int(f.r.u(10))
			case 2:
				dcdiff = int(f.r.u(9))
			default:
				dcdiff = int(f.r.u(8))
			}
		} else {
			switch q {
			case 1:
				dcdiff = dcdiff*4 + int(f.r.u(2)) - 3
			case 2:
				dcdiff = dcdiff*2 + int(f.r.u(1)) - 1
			}
		}
		if f.r.bit() == 1 { // DCSIGN
			dcdiff = -dcdiff
		}
	}
	return dcdiff, true
}

// defaultDCPred returns the default predictor used for unavailable neighbours.
func (f *iFrameDecoder) defaultDCPred(step int) int {
	if f.d.seq.overlap && f.ph.pquant >= 9 {
		return 0
	}
	return (1024 + (step >> 1)) / step
}

// blockDC decodes the DC of one intra block at plane-block coordinates (bc,br),
// applies the Simple/Main DC predictor (Figure 39), stores the quantized DC for
// neighbour prediction, and returns the dequantized DC plus the prediction
// direction (predLeft/predTop).
func (f *iFrameDecoder) blockDC(plane, bc, br int, luma bool) (dc, dir int, ok bool) {
	step := dcStepSize(int(f.ph.pquant))
	def := f.defaultDCPred(step)
	pw := f.planeW[plane]
	at := func(c, r int, avail bool) int {
		if !avail {
			return def
		}
		return f.dcQ[plane][r*pw+c]
	}
	A := at(bc, br-1, br > 0)             // top
	B := at(bc-1, br-1, br > 0 && bc > 0) // top-left
	C := at(bc-1, br, bc > 0)             // left

	var pred int
	if absInt(B-A) <= absInt(B-C) {
		dir, pred = predLeft, C
	} else {
		dir, pred = predTop, A
	}

	diff, ok := f.decodeDCDiff(luma)
	if !ok {
		return 0, 0, false
	}
	q := pred + diff
	f.dcQ[plane][br*pw+bc] = q
	return q * step, dir, true
}
