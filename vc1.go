// Package vc1 is a clean-room, pure-Go decoder for SMPTE VC-1 (SMPTE 421M):
// WMV3 (Simple/Main profile) and WVC1 (Advanced profile). It targets thumbnail
// generation, so the current focus is decoding the first I-frame.
//
// It is written from the public SMPTE 421M standard text and VLC tables, and
// cross-checked for bit-exactness against FFmpeg's vc1 decoder used purely as a
// black-box oracle. No FFmpeg/NihAV source is translated or copied. See NOTICE.
//
// Status: milestone-based. M0 (container demux + bit reader) implemented;
// M1–M4 (headers → I-frame intra → transforms → overlap/loop filter) in
// progress. See SPEC.md for the roadmap.
package vc1

import "errors"

var (
	// ErrBadContainer is returned when the input is not a parseable ASF/.wmv file.
	ErrBadContainer = errors.New("vc1: not a valid ASF/WMV container")
	// ErrUnsupported is returned for codecs or bitstream features not yet implemented.
	ErrUnsupported = errors.New("vc1: unsupported stream or feature")
)

// Profile identifies the VC-1 profile carried by a stream.
type Profile int

const (
	ProfileUnknown  Profile = iota
	ProfileSimple           // WMV3, simple
	ProfileMain             // WMV3, main
	ProfileAdvanced         // WVC1 / WMVA
)

func (p Profile) String() string {
	switch p {
	case ProfileSimple:
		return "Simple"
	case ProfileMain:
		return "Main"
	case ProfileAdvanced:
		return "Advanced"
	default:
		return "Unknown"
	}
}

// ProfileFromFourCC maps a container FourCC to the carriage form. The precise
// Simple-vs-Main distinction is only known after parsing the sequence header
// (M1); this returns ProfileMain for WMV3 as the common case.
func ProfileFromFourCC(fourcc string) Profile {
	switch fourcc {
	case "WMV3", "wmv3":
		return ProfileMain // refined by the sequence header in M1
	case "WVC1", "wvc1", "WMVA", "wmva":
		return ProfileAdvanced
	default:
		return ProfileUnknown
	}
}

// Frame is a decoded picture in planar YCbCr 4:2:0 (8-bit). Chroma planes are
// half resolution in both dimensions.
type Frame struct {
	Y, Cb, Cr        []byte
	YStride, CStride int
	Width, Height    int
}

// Decoder holds VC-1 stream state across frames. For WMV3/Main the sequence
// header arrives once via codec-private extradata; for Advanced it is in-band.
type Decoder struct {
	profile   Profile
	fourcc    string
	width     int
	height    int
	seqHeader []byte // codec-private (STRUCT_C) for WMV3

	seq *seqHeader // parsed sequence header (Simple/Main)
}

// NewDecoder constructs a decoder from container-level codec information: the
// FourCC, frame dimensions, and the codec-private sequence header (extradata).
// For WMV3 (Simple/Main) the STRUCT_C extradata is parsed here.
func NewDecoder(fourcc string, width, height int, seqHeader []byte) (*Decoder, error) {
	p := ProfileFromFourCC(fourcc)
	if p == ProfileUnknown {
		return nil, ErrUnsupported
	}
	d := &Decoder{
		profile:   p,
		fourcc:    fourcc,
		width:     width,
		height:    height,
		seqHeader: append([]byte(nil), seqHeader...),
	}
	if p != ProfileAdvanced {
		sh, err := parseStructC(seqHeader)
		if err != nil {
			return nil, err
		}
		d.seq = sh
		d.profile = sh.profile // refine Simple vs Main from STRUCT_C
	}
	return d, nil
}

// Profile reports the decoder's VC-1 profile.
func (d *Decoder) Profile() Profile { return d.profile }

// DecodeFrame decodes one compressed frame payload into a Frame. Currently the
// progressive Simple/Main I-picture path is implemented (bit-exact vs ffmpeg);
// P/B pictures and the Advanced profile are not yet supported.
func (d *Decoder) DecodeFrame(payload []byte) (*Frame, error) {
	if d.seq == nil {
		return nil, ErrUnsupported // Advanced profile (M8)
	}
	ph, err := d.parsePictureHeaderSM(payload)
	if err != nil {
		return nil, err
	}
	if ph.ptype != picI {
		return nil, ErrUnsupported // inter frames: M5+
	}
	f := d.newIFrame(ph, payload)
	fr, err := f.reconstruct()
	if err != nil {
		return nil, err
	}
	if d.seq.loopFilter {
		f.loopFilter(fr)
	}
	return fr, nil
}
