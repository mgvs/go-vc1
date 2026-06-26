package vc1

// bitReader reads bits MSB-first, the convention used throughout the VC-1
// bitstream (SMPTE 421M). Reads past the end of the buffer yield 0 bits and set
// the overrun flag, so callers can decode defensively without bounds checks on
// every field.
type bitReader struct {
	data    []byte
	pos     int // bit position
	overrun bool
}

func newBitReader(b []byte) *bitReader { return &bitReader{data: b} }

func (r *bitReader) bitPos() int { return r.pos }
func (r *bitReader) left() int   { return len(r.data)*8 - r.pos }
func (r *bitReader) eof() bool   { return r.pos >= len(r.data)*8 }

// align advances to the next byte boundary.
func (r *bitReader) align() {
	if r.pos&7 != 0 {
		r.pos = (r.pos + 7) &^ 7
	}
}

// bit reads one bit (0 past EOF).
func (r *bitReader) bit() int {
	if r.pos >= len(r.data)*8 {
		r.pos++
		r.overrun = true
		return 0
	}
	b := int(r.data[r.pos>>3]>>(7-uint(r.pos&7))) & 1
	r.pos++
	return b
}

// u reads n bits MSB-first as an unsigned value (n in 0..32).
func (r *bitReader) u(n int) uint32 {
	var v uint32
	for i := 0; i < n; i++ {
		v = v<<1 | uint32(r.bit())
	}
	return v
}

// flag reads a single bit as a bool.
func (r *bitReader) flag() bool { return r.bit() != 0 }

// peek returns the next n bits without consuming them.
func (r *bitReader) peek(n int) uint32 {
	save, ov := r.pos, r.overrun
	v := r.u(n)
	r.pos, r.overrun = save, ov
	return v
}

// show returns the next n bits as a "0101" string (for reverse-engineering
// inspection / oracle traces).
func (r *bitReader) show(n int) string {
	save, ov := r.pos, r.overrun
	buf := make([]byte, n)
	for i := 0; i < n; i++ {
		buf[i] = byte('0' + r.bit())
	}
	r.pos, r.overrun = save, ov
	return string(buf)
}
