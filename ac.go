package vc1

// AC coefficient decode for Simple/Main I pictures: run-level (Figure 41/42) with
// all three escape modes, zig-zag descan, AC prediction (Figure 48) and inverse
// quantization (§8.1.3.8). Mirrors ffmpeg's vc1_decode_i_block for bit-exactness.

// acCodingSet bundles one AC coding set's tables/constants (§8.1.3.4).
type acCodingSet struct {
	vlc           *vlc
	run, level    []uint8
	deltaLevelRun [2][]uint8 // [last] indexed by run (escape mode 1)
	deltaRunLevel [2][]uint8 // [last] indexed by level (escape mode 2)
	startLast     int
	escape        int
}

var (
	hmIntraSet = &acCodingSet{newVLC(hmIntraVLCCodes[:]), hmIntraRun[:], hmIntraLevel[:], [2][]uint8{hmIntraDeltaLevelRun0[:], hmIntraDeltaLevelRun1[:]}, [2][]uint8{hmIntraDeltaRunLevel0[:], hmIntraDeltaRunLevel1[:]}, hmIntraStartLast, hmIntraEscape}
	hmInterSet = &acCodingSet{newVLC(hmInterVLCCodes[:]), hmInterRun[:], hmInterLevel[:], [2][]uint8{hmInterDeltaLevelRun0[:], hmInterDeltaLevelRun1[:]}, [2][]uint8{hmInterDeltaRunLevel0[:], hmInterDeltaRunLevel1[:]}, hmInterStartLast, hmInterEscape}
	lmIntraSet = &acCodingSet{newVLC(lmIntraVLCCodes[:]), lmIntraRun[:], lmIntraLevel[:], [2][]uint8{lmIntraDeltaLevelRun0[:], lmIntraDeltaLevelRun1[:]}, [2][]uint8{lmIntraDeltaRunLevel0[:], lmIntraDeltaRunLevel1[:]}, lmIntraStartLast, lmIntraEscape}
	lmInterSet = &acCodingSet{newVLC(lmInterVLCCodes[:]), lmInterRun[:], lmInterLevel[:], [2][]uint8{lmInterDeltaLevelRun0[:], lmInterDeltaLevelRun1[:]}, [2][]uint8{lmInterDeltaRunLevel0[:], lmInterDeltaRunLevel1[:]}, lmInterStartLast, lmInterEscape}
	mrIntraSet = &acCodingSet{newVLC(mrIntraVLCCodes[:]), mrIntraRun[:], mrIntraLevel[:], [2][]uint8{mrIntraDeltaLevelRun0[:], mrIntraDeltaLevelRun1[:]}, [2][]uint8{mrIntraDeltaRunLevel0[:], mrIntraDeltaRunLevel1[:]}, mrIntraStartLast, mrIntraEscape}
	mrInterSet = &acCodingSet{newVLC(mrInterVLCCodes[:]), mrInterRun[:], mrInterLevel[:], [2][]uint8{mrInterDeltaLevelRun0[:], mrInterDeltaLevelRun1[:]}, [2][]uint8{mrInterDeltaRunLevel0[:], mrInterDeltaRunLevel1[:]}, mrInterStartLast, mrInterEscape}
	hrIntraSet = &acCodingSet{newVLC(hrIntraVLCCodes[:]), hrIntraRun[:], hrIntraLevel[:], [2][]uint8{hrIntraDeltaLevelRun0[:], hrIntraDeltaLevelRun1[:]}, [2][]uint8{hrIntraDeltaRunLevel0[:], hrIntraDeltaRunLevel1[:]}, hrIntraStartLast, hrIntraEscape}
	hrInterSet = &acCodingSet{newVLC(hrInterVLCCodes[:]), hrInterRun[:], hrInterLevel[:], [2][]uint8{hrInterDeltaLevelRun0[:], hrInterDeltaLevelRun1[:]}, [2][]uint8{hrInterDeltaRunLevel0[:], hrInterDeltaRunLevel1[:]}, hrInterStartLast, hrInterEscape}
)

// acSetIntra selects the luma (intra) AC coding set from the TRANSACFRM2 index
// and PQINDEX (SMPTE 421M Tables 71/72).
func acSetIntra(index int, pqindexLE8 bool) *acCodingSet {
	switch index {
	case 0:
		if pqindexLE8 {
			return hrIntraSet
		}
		return lmIntraSet
	case 1:
		return hmIntraSet
	default: // 2
		return mrIntraSet
	}
}

// acSetInter selects the chroma (inter) AC coding set from the TRANSACFRM index.
func acSetInter(index int, pqindexLE8 bool) *acCodingSet {
	switch index {
	case 0:
		if pqindexLE8 {
			return hrInterSet
		}
		return lmInterSet
	case 1:
		return hmInterSet
	default: // 2
		return mrInterSet
	}
}

// decode210 reads the ESCMODE-style code (Table 58): "1"→0, "01"→1, "00"→2.
func (f *iFrameDecoder) decode210() int {
	if f.r.bit() == 1 {
		return 0
	}
	return 2 - f.r.bit()
}

// getUnary counts the bits read until a `stop`-valued bit (or limit), matching
// ffmpeg's get_unary: each non-stop bit increments the count; the stop bit ends
// it (consumed). Up to limit non-stop bits are read.
func (f *iFrameDecoder) getUnary(stop, limit int) int {
	n := 0
	for n < limit {
		if f.r.bit() == stop {
			break
		}
		n++
	}
	return n
}

// decodeACSymbol decodes one (run, signed level, last) triplet (Figure 41).
func (f *iFrameDecoder) decodeACSymbol(cs *acCodingSet) (run, level int, last, ok bool) {
	idx, ok := cs.vlc.decode(f.r)
	if !ok {
		return 0, 0, false, false
	}
	if int(idx) != cs.escape {
		run = int(cs.run[idx])
		level = int(cs.level[idx])
		last = int(idx) >= cs.startLast
		if f.r.bit() == 1 {
			level = -level
		}
		return run, level, last, true
	}

	// Escape coding.
	mode := f.decode210()
	if mode != 2 {
		idx2, ok := cs.vlc.decode(f.r)
		if !ok || int(idx2) >= cs.escape {
			return 0, 0, false, false
		}
		run = int(cs.run[idx2])
		level = int(cs.level[idx2])
		last = int(idx2) >= cs.startLast
		li := 0
		if last {
			li = 1
		}
		if mode == 0 { // mode 1: delta level indexed by run
			level += int(cs.deltaLevelRun[li][run])
		} else { // mode 2: delta run indexed by level
			run += int(cs.deltaRunLevel[li][level]) + 1
		}
		if f.r.bit() == 1 {
			level = -level
		}
		return run, level, last, true
	}

	// Mode 3: fixed-length codes.
	last = f.r.bit() == 1
	if f.esc3LevelLen == 0 {
		if int(f.ph.pquant) < 8 { // dquantfrm is 0 in Simple/Main I — table 59
			f.esc3LevelLen = int(f.r.u(3))
			if f.esc3LevelLen == 0 {
				f.esc3LevelLen = int(f.r.u(2)) + 8
			}
		} else { // table 60
			f.esc3LevelLen = f.getUnary(1, 6) + 2
		}
		f.esc3RunLen = 3 + int(f.r.u(2))
	}
	run = int(f.r.u(f.esc3RunLen))
	sign := f.r.bit()
	level = int(f.r.u(f.esc3LevelLen))
	if sign == 1 {
		level = -level
	}
	return run, level, last, true
}

// decodeIntraBlock decodes one intra 8x8 block (raster order) into blk: DC
// (predicted + dequantized), run-level AC placed via the selected scan, AC
// prediction from neighbours, and inverse quantization.
func (f *iFrameDecoder) decodeIntraBlock(plane, bc, br int, luma, coded, acpred bool, cs *acCodingSet, blk *[64]int32) error {
	*blk = [64]int32{} // clear: run-level only writes nonzero positions
	dc, dir, ok := f.blockDC(plane, bc, br, luma)
	if !ok {
		return errBitstream
	}
	blk[0] = int32(dc)

	scale := 2*int(f.ph.pquant) + f.halfPQ()
	pw := f.planeW[plane]
	col := f.acCol[plane]
	row := f.acRow[plane]
	idx := br*pw + bc

	if coded {
		scan := &zzScan[1]
		if acpred {
			if dir == predTop {
				scan = &zzScan[2]
			} else {
				scan = &zzScan[3]
			}
		}
		i := 1
		last := false
		for !last {
			run, level, lf, ok := f.decodeACSymbol(cs)
			if !ok {
				return errBitstream
			}
			last = lf
			i += run
			if i > 63 {
				break
			}
			blk[scan[i]] = int32(level)
			i++
		}

		// AC prediction (quantized domain, before dequant). This stream uses the
		// transposed block layout (left_blk_sh=0, top_blk_sh=3): column0 = blk[k],
		// row0 = blk[k<<3].
		if acpred {
			if dir == predLeft {
				if bc > 0 {
					n := &col[idx-1]
					for k := 1; k < 8; k++ {
						blk[k] += int32(n[k])
					}
				}
			} else {
				if br > 0 {
					n := &row[idx-pw]
					for k := 1; k < 8; k++ {
						blk[k<<3] += int32(n[k])
					}
				}
			}
		}
		// Save quantized col0/row0 for neighbour prediction.
		for k := 1; k < 8; k++ {
			col[idx][k] = int(blk[k])
			row[idx][k] = int(blk[k<<3])
		}
		// Inverse AC quantization.
		for k := 1; k < 64; k++ {
			if blk[k] != 0 {
				blk[k] *= int32(scale)
				if !f.ph.uniform {
					if blk[k] < 0 {
						blk[k] -= int32(f.ph.pquant)
					} else {
						blk[k] += int32(f.ph.pquant)
					}
				}
			}
		}
		return nil
	}

	// Uncoded block: only AC prediction may contribute (transposed layout).
	if acpred {
		if dir == predLeft {
			if bc > 0 {
				n := &col[idx-1]
				for k := 1; k < 8; k++ {
					col[idx][k] = n[k]
					blk[k] = dequantAC(int32(n[k]), scale, f.ph)
				}
			}
		} else {
			if br > 0 {
				n := &row[idx-pw]
				for k := 1; k < 8; k++ {
					row[idx][k] = n[k]
					blk[k<<3] = dequantAC(int32(n[k]), scale, f.ph)
				}
			}
		}
	}
	return nil
}

// dequantAC applies inverse AC quantization to a single quantized level.
func dequantAC(level int32, scale int, ph *pictureHeader) int32 {
	if level == 0 {
		return 0
	}
	v := level * int32(scale)
	if !ph.uniform {
		if v < 0 {
			v -= int32(ph.pquant)
		} else {
			v += int32(ph.pquant)
		}
	}
	return v
}

// halfPQ returns the half-step quantizer offset (1 if HALFQP set, else 0).
func (f *iFrameDecoder) halfPQ() int {
	if f.ph.halfqp {
		return 1
	}
	return 0
}
