package vc1

// vlc is a prefix-code (variable-length code) decoder built from a table of
// (codeword, length, symbol) entries. VC-1 codewords are MSB-first. Because the
// codes are prefix-free, the first match found while extending the read bit by
// bit is the unique decode.
type vlc struct {
	byLen  map[uint8]map[uint32]int32
	maxLen uint8
}

// newVLC builds a decoder from parallel symbol→(code,len) data. codes[i] is the
// {codeword, length} for symbol i. Codewords may be up to 32 bits.
func newVLC(codes [][2]uint32) *vlc {
	v := &vlc{byLen: map[uint8]map[uint32]int32{}}
	for sym, cl := range codes {
		code := cl[0]
		l := uint8(cl[1])
		if l == 0 {
			continue
		}
		if l > v.maxLen {
			v.maxLen = l
		}
		m := v.byLen[l]
		if m == nil {
			m = map[uint32]int32{}
			v.byLen[l] = m
		}
		m[code] = int32(sym)
	}
	return v
}

// newVLC16 builds a decoder from 16-bit codeword data (codewords ≤ 16 bits).
func newVLC16(codes [][2]uint16) *vlc {
	c := make([][2]uint32, len(codes))
	for i := range codes {
		c[i] = [2]uint32{uint32(codes[i][0]), uint32(codes[i][1])}
	}
	return newVLC(c)
}

// decode reads one codeword MSB-first and returns its symbol. ok is false on a
// code not present in the table or on bitstream overrun.
func (v *vlc) decode(r *bitReader) (sym int32, ok bool) {
	var code uint32
	for l := uint8(1); l <= v.maxLen; l++ {
		code = code<<1 | uint32(r.bit())
		if m, has := v.byLen[l]; has {
			if s, found := m[code]; found {
				return s, !r.overrun
			}
		}
	}
	return 0, false
}
