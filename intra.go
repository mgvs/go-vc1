package vc1

import "errors"

var errBitstream = errors.New("vc1: bitstream overrun or invalid code")

// iFrameDecoder decodes a progressive Simple/Main I picture, macroblock by
// macroblock. The macroblock grid is 16×16 luma samples; chroma is 4:2:0.
type iFrameDecoder struct {
	d        *Decoder
	ph       *pictureHeader
	r        *bitReader
	mbW, mbH int

	// Quantized DC per block, per plane (0=Y, 1=Cb, 2=Cr), for DC prediction.
	dcQ    [3][]int
	planeW [3]int

	// Quantized col0/row0 AC coefficients per block, per plane, for AC prediction.
	acCol [3][][8]int
	acRow [3][][8]int

	// Predicted coded-block flags on the luma b8 grid (for CBPCY prediction).
	codedBlk []uint8

	// Escape mode 3 frame-level state.
	esc3LevelLen int
	esc3RunLen   int
}

// mbIntra holds the per-macroblock header fields of an I-picture macroblock.
type mbIntra struct {
	cbpRaw int  // raw 6-bit CBPCY from the VLC (bit5=block0 … bit0=block5)
	acpred bool // AC prediction flag
}

// newIFrame positions a decoder at the macroblock layer of an already
// header-parsed I picture (ph from parsePictureHeaderSM on the same payload).
func (d *Decoder) newIFrame(ph *pictureHeader, payload []byte) *iFrameDecoder {
	r := newBitReader(payload)
	r.pos = ph.bitOffset
	mbW := (d.width + 15) / 16
	mbH := (d.height + 15) / 16
	f := &iFrameDecoder{d: d, ph: ph, r: r, mbW: mbW, mbH: mbH}
	// Luma block grid is 2× the MB grid; each chroma plane is the MB grid.
	f.planeW = [3]int{mbW * 2, mbW, mbW}
	planeH := [3]int{mbH * 2, mbH, mbH}
	for p := 0; p < 3; p++ {
		n := f.planeW[p] * planeH[p]
		f.dcQ[p] = make([]int, n)
		f.acCol[p] = make([][8]int, n)
		f.acRow[p] = make([][8]int, n)
	}
	f.codedBlk = make([]uint8, mbW*2*mbH*2)
	return f
}

// readMBHeader decodes the CBPCY and ACPRED at the start of an I-picture
// macroblock (SMPTE 421M §7.1.2 / Table 27).
func (f *iFrameDecoder) readMBHeader() (mbIntra, bool) {
	sym, ok := cbpcyIVLC.decode(f.r)
	if !ok {
		return mbIntra{}, false
	}
	acpred := f.r.flag()
	return mbIntra{cbpRaw: int(sym), acpred: acpred}, true
}

// codedBlockPred predicts a luma block's coded flag from neighbours and stores
// the result (SMPTE 421M / ffmpeg vc1_coded_block_pred). bc,br are luma b8 coords.
func (f *iFrameDecoder) codedBlockPred(bc, br, diff int) int {
	w := f.mbW * 2
	at := func(c, r int) int {
		if c < 0 || r < 0 {
			return 0
		}
		return int(f.codedBlk[r*w+c])
	}
	a := at(bc-1, br)   // left
	b := at(bc-1, br-1) // top-left
	c := at(bc, br-1)   // top
	pred := c
	if b == c {
		pred = a
	}
	res := pred ^ diff
	f.codedBlk[br*w+bc] = uint8(res)
	return res
}

// mbBlocks holds the six decoded 8x8 coefficient blocks of one macroblock
// (raster order), matching the oracle's per-block dump.
type mbBlocks [6][64]int32

// decodeMB decodes one I-picture macroblock at grid position (mbx,mby).
func (f *iFrameDecoder) decodeMB(mbx, mby int, out *mbBlocks) error {
	mbh, ok := f.readMBHeader()
	if !ok {
		return errBitstream
	}
	pqLE8 := f.ph.pqindex <= 8
	lumaSet := acSetIntra(int(f.ph.transacfrm2), pqLE8)
	chromaSet := acSetInter(int(f.ph.transacfrm), pqLE8)
	for n := 0; n < 6; n++ {
		raw := (mbh.cbpRaw >> (5 - n)) & 1
		var plane, bc, br int
		var luma bool
		var cs *acCodingSet
		if n < 4 { // luma
			plane, luma, cs = 0, true, lumaSet
			bc = mbx*2 + (n & 1)
			br = mby*2 + (n >> 1)
			raw = f.codedBlockPred(bc, br, raw)
		} else { // chroma: Cb=plane1, Cr=plane2
			plane = n - 3
			luma, cs = false, chromaSet
			bc, br = mbx, mby
		}
		if err := f.decodeIntraBlock(plane, bc, br, luma, raw == 1, mbh.acpred, cs, &out[n]); err != nil {
			return err
		}
	}
	return nil
}
