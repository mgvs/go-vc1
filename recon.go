package vc1

// Frame reconstruction: decode every macroblock, inverse-transform each block,
// and write the clamped samples into the planar YCbCr frame.

func clamp8(v int32) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

// reconstruct decodes the whole I picture into a Frame (before the loop filter).
// For this Simple/Main stream overlap is off (PQUANT < 9) and range reduction is
// off, so intra reconstruction is just clamp(inverse-transform).
func (f *iFrameDecoder) reconstruct() (*Frame, error) {
	w, h := f.d.width, f.d.height
	cw, ch := (w+1)/2, (h+1)/2
	fr := &Frame{
		Y: make([]byte, w*h), Cb: make([]byte, cw*ch), Cr: make([]byte, cw*ch),
		YStride: w, CStride: cw, Width: w, Height: h,
	}

	var out mbBlocks
	for mby := 0; mby < f.mbH; mby++ {
		for mbx := 0; mbx < f.mbW; mbx++ {
			if err := f.decodeMB(mbx, mby, &out); err != nil {
				return nil, err
			}
			for n := 0; n < 6; n++ {
				blk := out[n]
				invTransform8x8(&blk)
				switch {
				case n < 4: // luma
					bx := mbx*16 + (n&1)*8
					by := mby*16 + (n>>1)*8
					putBlock(fr.Y, fr.YStride, w, h, bx, by, &blk)
				case n == 4: // Cb
					putBlock(fr.Cb, fr.CStride, cw, ch, mbx*8, mby*8, &blk)
				default: // Cr
					putBlock(fr.Cr, fr.CStride, cw, ch, mbx*8, mby*8, &blk)
				}
			}
		}
	}
	return fr, nil
}

// putBlock writes an 8x8 clamped block into a plane at (bx,by), clipping to the
// plane bounds.
func putBlock(plane []byte, stride, pw, ph, bx, by int, blk *[64]int32) {
	for r := 0; r < 8; r++ {
		y := by + r
		if y >= ph {
			break
		}
		row := y * stride
		for c := 0; c < 8; c++ {
			x := bx + c
			if x >= pw {
				break
			}
			plane[row+x] = clamp8(blk[r*8+c])
		}
	}
}
