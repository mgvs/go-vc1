package vc1

import "fmt"

// seqHeader holds the VC-1 sequence-level parameters. For Simple/Main these come
// from the 32-bit STRUCT_C codec-private blob (SMPTE 421M Table 263, Annex J);
// for Advanced the real sequence header is in-band (M8) and STRUCT_C carries
// only the profile.
type seqHeader struct {
	profileRaw uint8 // STRUCT_C PROFILE field: 0=Simple, 4=Main, 12=Advanced
	profile    Profile

	frmrtqPostproc uint8
	bitrtqPostproc uint8
	loopFilter     bool
	multiRes       bool
	fastUVMC       bool
	extendedMV     bool
	dquant         uint8 // 0..3
	vsTransform    bool
	overlap        bool
	syncMarker     bool
	rangeRed       bool
	maxBFrames     uint8 // 0..7
	quantizer      uint8 // 0=implicit,1=explicit,2=nonuniform,3=uniform
	finterpFlag    bool
}

// parseStructC parses the Simple/Main STRUCT_C sequence header (SMPTE 421M
// Table 263). The reserved bits (Res3=0, Res4=1, Res5=0, Res6=1) are mandated by
// the standard and double as a strong parse-sanity check.
func parseStructC(extradata []byte) (*seqHeader, error) {
	if len(extradata) < 4 {
		return nil, fmt.Errorf("vc1: STRUCT_C too short (%d bytes, need 4)", len(extradata))
	}
	r := newBitReader(extradata[:4])
	sh := &seqHeader{}

	sh.profileRaw = uint8(r.u(4))
	switch sh.profileRaw {
	case 0:
		sh.profile = ProfileSimple
	case 4:
		sh.profile = ProfileMain
	case 12:
		sh.profile = ProfileAdvanced
	default:
		return nil, fmt.Errorf("vc1: reserved STRUCT_C profile value %d", sh.profileRaw)
	}
	if sh.profile == ProfileAdvanced {
		// Advanced STRUCT_C (Table 264): PROFILE(4) + Reserved7(28). The actual
		// sequence header is carried in-band and is parsed in M8.
		return sh, nil
	}

	sh.frmrtqPostproc = uint8(r.u(3))
	sh.bitrtqPostproc = uint8(r.u(5))
	sh.loopFilter = r.flag()
	res3 := r.bit()
	sh.multiRes = r.flag()
	res4 := r.bit()
	sh.fastUVMC = r.flag()
	sh.extendedMV = r.flag()
	sh.dquant = uint8(r.u(2))
	sh.vsTransform = r.flag()
	res5 := r.bit()
	sh.overlap = r.flag()
	sh.syncMarker = r.flag()
	sh.rangeRed = r.flag()
	sh.maxBFrames = uint8(r.u(3))
	sh.quantizer = uint8(r.u(2))
	sh.finterpFlag = r.flag()
	res6 := r.bit()

	if res3 != 0 || res4 != 1 || res5 != 0 || res6 != 1 {
		return nil, fmt.Errorf("vc1: STRUCT_C reserved bits invalid (res3=%d res4=%d res5=%d res6=%d) — not a VC-1 Simple/Main sequence header", res3, res4, res5, res6)
	}
	return sh, nil
}
