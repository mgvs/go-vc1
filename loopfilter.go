package vc1

// VC-1 in-loop deblocking filter for I pictures (SMPTE 421M §8.6.1 / §8.6.4).
// All 8x8 horizontal block boundaries are filtered first, then all vertical
// boundaries; frame borders are not filtered. The integer arithmetic mirrors
// ffmpeg's vc1_filter_line for bit-exactness.

func absI(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign31(x int) int {
	if x < 0 {
		return -1
	}
	return 0
}

// filterLine filters one pixel pair across a block boundary. p[pos] is P5 (the
// first sample past the boundary); samples are taken at multiples of stride.
// Returns 1 if the boundary was deemed filterable (Figure 82 result).
func filterLine(p []byte, pos, stride, pq int) int {
	g := func(o int) int { return int(p[pos+o*stride]) }
	a0 := (2*(g(-2)-g(1)) - 5*(g(-1)-g(0)) + 4) >> 3
	a0s := sign31(a0)
	a0 = (a0 ^ a0s) - a0s // abs
	if a0 >= pq {
		return 0
	}
	a1 := absI((2*(g(-4)-g(-1)) - 5*(g(-3)-g(-2)) + 4) >> 3)
	a2 := absI((2*(g(0)-g(3)) - 5*(g(1)-g(2)) + 4) >> 3)
	if a1 >= a0 && a2 >= a0 {
		return 0
	}
	clip := g(-1) - g(0)
	cs := sign31(clip)
	clip = ((clip ^ cs) - cs) >> 1
	if clip == 0 {
		return 0
	}
	a3 := a1
	if a2 < a1 {
		a3 = a2
	}
	d := 5 * (a3 - a0)
	ds := sign31(d)
	d = ((d ^ ds) - ds) >> 3
	ds ^= a0s
	if (ds ^ cs) == 0 {
		if d > clip {
			d = clip
		}
		d = (d ^ ds) - ds // restore sign
		p[pos-stride] = clamp8(int32(g(-1) - d))
		p[pos] = clamp8(int32(g(0) + d))
	}
	return 1
}

// filterEdge filters a boundary of `length` pixels in 4-pixel segments. step
// advances along the edge; stride crosses it. The 3rd pixel of each segment is
// filtered first and gates the other three.
func filterEdge(p []byte, base, step, stride, length, pq int) {
	for i := 0; i+4 <= length; i += 4 {
		s := base + i*step
		if filterLine(p, s+2*step, stride, pq) == 1 {
			filterLine(p, s+0*step, stride, pq)
			filterLine(p, s+1*step, stride, pq)
			filterLine(p, s+3*step, stride, pq)
		}
	}
}

// loopFilterPlane filters all internal 8x8 boundaries of one plane: horizontal
// boundaries first, then vertical.
func loopFilterPlane(p []byte, w, h, stride, pq int) {
	for by := 8; by < h; by += 8 { // horizontal boundaries: cross vertically
		filterEdge(p, by*stride, 1, stride, w, pq)
	}
	for bx := 8; bx < w; bx += 8 { // vertical boundaries: cross horizontally
		filterEdge(p, bx, stride, 1, h, pq)
	}
}

// loopFilter applies the I-picture deblocking filter to all three planes.
func (f *iFrameDecoder) loopFilter(fr *Frame) {
	pq := int(f.ph.pquant)
	cw, ch := (f.d.width+1)/2, (f.d.height+1)/2
	loopFilterPlane(fr.Y, f.d.width, f.d.height, fr.YStride, pq)
	loopFilterPlane(fr.Cb, cw, ch, fr.CStride, pq)
	loopFilterPlane(fr.Cr, cw, ch, fr.CStride, pq)
}
