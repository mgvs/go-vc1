package vc1

// VC-1 inverse 8x8 transform (SMPTE 421M Annex A), in butterfly form. Two 1-D
// passes over the T8 basis: the first scales by (·+4)>>3, the second by
// (·+64)>>7 with a +1 bias on the last four outputs (the Annex A C8 term).
// Both passes read their input column-wise (stride 8), matching the decoder's
// transposed block layout.

// idct8col runs one 1-D 8-point inverse transform on the eight samples at
// s[base], s[base+8], …, s[base+56], writing to out[obase], out[obase+ostep], …
// rnd is the pre-shift rounding; shift is the right shift; lastBias adds 1 to the
// final four outputs (Annex A C8) when set.
func idct8(s0, s1, s2, s3, s4, s5, s6, s7, rnd int32) (o0, o1, o2, o3, o4, o5, o6, o7 int32) {
	t1 := 12*(s0+s4) + rnd
	t2 := 12*(s0-s4) + rnd
	t3 := 16*s2 + 6*s6
	t4 := 6*s2 - 16*s6
	t5 := t1 + t3
	t6 := t2 + t4
	t7 := t2 - t4
	t8 := t1 - t3
	u1 := 16*s1 + 15*s3 + 9*s5 + 4*s7
	u2 := 15*s1 - 4*s3 - 16*s5 - 9*s7
	u3 := 9*s1 - 16*s3 + 4*s5 + 15*s7
	u4 := 4*s1 - 9*s3 + 15*s5 - 16*s7
	return t5 + u1, t6 + u2, t7 + u3, t8 + u4, t8 - u4, t7 - u3, t6 - u2, t5 - u1
}

// invTransform8x8 applies the VC-1 inverse 8x8 transform in place.
func invTransform8x8(block *[64]int32) {
	var temp [64]int32
	// Pass 1: for each column i, transform and write as row i of temp. (+4)>>3.
	for i := 0; i < 8; i++ {
		o0, o1, o2, o3, o4, o5, o6, o7 := idct8(
			block[i], block[i+8], block[i+16], block[i+24],
			block[i+32], block[i+40], block[i+48], block[i+56], 4)
		temp[i*8+0] = o0 >> 3
		temp[i*8+1] = o1 >> 3
		temp[i*8+2] = o2 >> 3
		temp[i*8+3] = o3 >> 3
		temp[i*8+4] = o4 >> 3
		temp[i*8+5] = o5 >> 3
		temp[i*8+6] = o6 >> 3
		temp[i*8+7] = o7 >> 3
	}
	// Pass 2: for each column i of temp, transform and write block column i.
	// (+64)>>7, with +1 on the last four outputs.
	for i := 0; i < 8; i++ {
		o0, o1, o2, o3, o4, o5, o6, o7 := idct8(
			temp[i], temp[i+8], temp[i+16], temp[i+24],
			temp[i+32], temp[i+40], temp[i+48], temp[i+56], 64)
		block[i] = o0 >> 7
		block[i+8] = o1 >> 7
		block[i+16] = o2 >> 7
		block[i+24] = o3 >> 7
		block[i+32] = (o4 + 1) >> 7
		block[i+40] = (o5 + 1) >> 7
		block[i+48] = (o6 + 1) >> 7
		block[i+56] = (o7 + 1) >> 7
	}
}
