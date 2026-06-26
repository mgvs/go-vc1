# go-vc1 — Implementation Spec & Milestones

Pure-Go, no-cgo, clean-room decoder for **SMPTE VC-1** (SMPTE 421M):

- **WMV3** — VC-1 *Simple* / *Main* profile (FourCC `WMV3`).
- **WVC1** — VC-1 *Advanced* profile (FourCC `WVC1` / `WMVA`).

> **Primary goal for `cm`: thumbnails.** A thumbnail needs only the **first
> I-frame**, which removes the entire inter path (motion vectors, motion
> compensation, sub-pel, B-frames). That makes **M0–M4 the MVP**; everything
> after is for full playback and is optional for the thumbnail use case.
>
> ## ✅ MVP COMPLETE — M0–M4 done. A WMV3 (Simple/Main) progressive I-frame
> decodes **byte-exact vs ffmpeg** (`TestM4Golden`: full 320×240 YCbCr frame,
> including the in-loop deblocking filter). Public API: `OpenASF` → `NewDecoder`
> → `DecodeFrame`. Overlap not exercised by the fixture (PQUANT<9); range
> reduction off. Next: M8 (Advanced/WVC1) for broader coverage; M5–M7 (inter)
> only if full playback is ever needed.

VC-1 sits roughly between MPEG-4 ASP and H.264 in complexity. Compared with an
H.263-based codec, the genuinely new/expensive pieces are:
**overlap transform**, the **VC-1 in-loop deblocking filter**, the four
transform sizes (8×8 / 8×4 / 4×8 / 4×4), **bitplane coding**, and — in Advanced
profile — **start codes (EBDU)** and **interlace**.

---

## Provenance / methodology (read first)

- **Spec source:** SMPTE 421M text. The VLC tables (transform AC coding sets,
  CBPCY, MV, BFRACTION, etc.) are *published in the standard* — transcribing
  them from the standard is clean (it is a spec, not disassembly).
- **Oracle:** FFmpeg `vc1dec`, instrumented as a **black box**. Dump per-MB /
  per-block intermediate state (coefficients before/after dequant, predicted
  pixels, MVs, post-overlap, post-loopfilter) and compare against go output.
  **Never translate or copy** ffmpeg (LGPL) or NihAV (AGPL) source. See `NOTICE`.
- **Build the oracle rig early (in M2).** Debugging overlap + loop filter (M4)
  blind is a trap — a per-edge / per-block dump is what makes those phases
  tractable.
- Keep dead-ends in the record.

---

## Bitstream layout differences (important)

| | Simple / Main (`WMV3`) | Advanced (`WVC1`) |
|---|---|---|
| Container carriage | ASF / AVI; seq info in codec-private | ASF / AVI / MPEG-TS; in-band |
| Sequence header | in `STREAMINFO` codec-private blob | in-band SEQ BDU (`0x0F`) |
| Start codes | **none** (raw bit layout) | **yes** — BDU start codes `0x000001xx` + EBDU emulation-prevention (`0x000003`) |
| Entry point header | n/a | yes (`0x0E`) |
| Interlace | no | optional (field / frame pictures) |
| Range mapping | range reduction flag | range mapping (luma/chroma) |

This split is why M0/M1 handle Simple/Main first and Advanced (start codes,
entry-point, range mapping) is deferred to M8.

---

## Milestones

Difficulty: **S** small · **M** medium · **L** large · **XL** very large.
Time estimates are rough solo engineer-effort, not commitments.

### M0 — Containers + bitstream plumbing — **S** — ✅ DONE
- ASF (`.wmv`) demuxer: locate video stream, extract codec-private (sequence
  header blob for WMV3), pull frame payloads. AVI(`WMV3`) demuxer as a bonus.
  *AVI deferred — ASF only.*
- MSB-first bit reader (`bit`/`u`/`peek`/`show`/`align`, overrun-safe).
- Package skeleton: `Decoder`, `Frame` (YCbCr 4:2:0), `NewDecoder`/`DecodeFrame`.
- **Done when:** can split a `.wmv` into a sequence header + a list of frame
  byte-payloads. ✅
- **Result** (`asf_test.go`): FourCC `WMV3`, frame size, 4-byte STRUCT_C
  sequence header, frames demuxed with keyframe flags.
- **Files:** `bits.go`, `asf.go`, `vc1.go`, `asf_test.go`.

### M1 — Headers (Simple / Main) — **S–M** — ✅ DONE
- Sequence header (STRUCT_C, Table 263): PROFILE(0/4/12), FRMRTQ/BITRTQ,
  LOOPFILTER, MULTIRES, FASTUVMC, EXTENDED_MV, DQUANT, VSTRANSFORM, OVERLAP,
  SYNCMARKER, RANGERED, MAXBFRAMES, QUANTIZER, FINTERPFLAG + reserved-bit
  validation (Res3=0/Res4=1/Res5=0/Res6=1). `seqheader.go`.
- Picture header I/P (Table 16/19): INTERPFRM, FRMCNT, RANGEREDFRM, PTYPE
  (Table 33 FLC / Table 34 VLC), BF, PQINDEX→PQUANT (Table 36 implicit +
  explicit), HALFQP, PQUANTIZER, MVRANGE (Table 37), RESPIC, TRANSACFRM/2
  (Table 39), TRANSDCTAB. P/B header bodies deferred (M5/M7). `picture.go`.
- **Done when:** I-frame header fields parse to known-good values. ✅
- **Result** (`picture_test.go`): STRUCT_C `4e391a01` → Main, loopFilter=overlap=
  vstransform=1, dquant=1, quantizer=0(implicit), maxBFrames=0. Frame types
  I,P,P,P,P,P match the ffprobe oracle. I-frame: PQINDEX=7→PQUANT=7 uniform,
  HALFQP=0, TRANSACFRM=TRANSACFRM2=1, TRANSDCTAB=1; MB layer starts at bit 21
  (matches hand count 2+1+7+5+1+2+2+1).

### M2 — I-frame intra core (entropy) — **L** (~2–3 weeks)  ⟵ biggest chunk, 🔄 IN PROGRESS
- Macroblock layer for I-pictures.
- ~~Bitplane coding~~ — **NOT needed for Simple/Main**: ACPRED is a per-MB 1-bit
  field (§7.1.3.2), not a frame-level bitplane. Bitplanes are Advanced-only →
  moved to M8.
- Intra **DC prediction** (predictor selection, DC step / DCStepSize).
- Intra **AC prediction** (top/left, direction from DC predictor).
- **Coefficient VLC** — the largest table-transcription effort: the transform
  AC coding sets (multiple tables, escape coding), CBPCY table.
- **Dequantization**: uniform and non-uniform quantizers.
- **Done when:** dequantized coefficient blocks for an I-frame match ffmpeg
  per-MB (pre-transform).

Sub-steps & status:
- **M2.0 oracle rig** ✅ — instrumented `ffmpeg_g` (`Salamander/ffmpeg`, reconfigured
  with vc1/wmv3/asf; `VC1_DUMP` env in `vc1_block.c`) dumps per-MB CBPCY/ACPRED +
  per-block dequantized coeffs. Regen via `re/oracle.sh`. Codingset notes: I-luma uses INTRA AC tables
  (CS by TRANSACFRM2, pqindex≤8→HIGH_RATE else LOW_MOT for idx0), I-chroma uses
  INTER AC tables (CS by TRANSACFRM); DC scale = wmv3_dc_scale_table[pquant].
- **M2.1 MB header** ✅ — CBPCY I-VLC (Table 168, `cbpcy_table.go`) + ACPRED bit +
  generic prefix-VLC decoder (`vlc.go`). MB(0,0) cbp=40 acpred=1 matches oracle
  (`intra_test.go`). Full 300-MB iteration is gated on block decode (M2.3/2.4).
- **M2.3 DC** ✅ — DC-diff VLC (Tables 173-176, `dc_table.go`, extracted from the
  spec; low/high-motion × luma/chroma, sym 119=ESCAPE) + Figure 37 escape/extquant
  + DCSIGN; Simple/Main DC predictor (Figure 39, default_pred for unavailable);
  DCStepSize (§8.1.3.3) + dequant. `dc.go`. MB(0,0) block0 DC=1638 matches oracle
  (`(114+68)*9`). MQUANT==PQUANT (no per-MB VOPDQUANT in Simple/Main I).
- **M2.4 AC VLC** ✅ — **all 8 coding sets** (High/Low-Motion + Mid/High-Rate ×
  Intra/Inter, Tables 177-232, `ac_table.go` auto-sized from spec); coding-set
  selection by TRANSACFRM2 (luma) / TRANSACFRM (chroma) + PQINDEX (Tables 71/72,
  `acSetIntra`/`acSetInter`); run-level decode (Figure 41/42) with all 3 escape
  modes (ESCMODE Table 58, delta tables, mode-3 FLC); scan zz[1/2/3] by ACPRED+
  dir (Table 73), raster placement. `ac.go`. Verified across High-Motion and
  Mid-Rate streams.
- **M2.5 AC pred + dequant + full-frame verify** ✅ — AC prediction (Figure 48,
  transposed layout left_blk_sh=0/top_blk_sh=3 for this res_fasttx stream) with
  per-plane col0/row0 neighbour stores; CBPCY luma prediction; inverse AC quant.
- ### ✅ **M2 DONE — all 300 MBs of the I-frame match the ffmpeg oracle
  bit-exactly** (`frame_test.go`, dequantized coeffs pre-transform).
  Key finds: ffmpeg fn `vc1_decode_i_block`; block is RASTER post-descan; scan
  tables + transposed layout from oracle (PDF drops 2 cells/scan table); inter
  set runs to index 167 (not 113 — initial mis-size); blocks must be cleared
  per-MB (run-level only writes nonzero).

### M3 — Inverse transforms — **M** — ✅ DONE (8×8)
- VC-1 integer inverse 8×8 transform (Annex A, T8 matrix, two-pass butterfly:
  (·+4)>>3 then (·+64)>>7 with +1 bias on the last 4 outputs = the C8 term);
  reads input column-wise (stride 8) for the transposed res_fasttx layout.
  `transform.go`. (8×4/4×8/4×4 are inter-only — deferred to M5+.)
- **Done when:** spatial residual per block matches ffmpeg (pre-overlap). ✅
- **Result** (`transform_test.go`): all **1800/1800** I-frame blocks match the
  ffmpeg post-transform oracle (TRB) bit-exactly.

### M4 — Plane assembly + in-loop deblocking — **L** — ✅ DONE
- **M4.1 plane assembly + clamp** ✅ — place each inverse-transformed block into
  Y/Cb/Cr (raster, no transpose at put; PQUANT<9 → unsigned clamp, no overlap,
  no range reduction), `recon.go`. Pre-loop-filter frame byte-exact vs
  `ffmpeg -skip_loop_filter` (`TestM4PreLoopFilter`).
- **M4.2 I-picture loop filter** ✅ — all 8×8 boundaries, horizontal then
  vertical, frame borders skipped; 4-pixel segments, 3rd-pair gates the other 3;
  `filterLine` ports ffmpeg's exact integer arithmetic (§8.6.1/§8.6.4).
  `loopfilter.go`.
- **Overlap transform** — NOT needed for this fixture (overlap applies only when
  OVERLAP==1 && PQUANT>=9; here PQUANT=7). Implement when a PQUANT>=9 sample is
  added.
- **Done when:** the first I-frame is bit-exact vs ffmpeg (all planes). ✅
- ### ✅ **MVP REACHED — `TestM4Golden`: full I-frame byte-exact vs ffmpeg.**

### M5 — P-frames: motion vectors + intensity comp — **L** (~2–3 weeks)
- MV modes: 1MV / 4MV / mixed-MV (MVMODE / MVTAB), MV differential VLC.
- MV prediction (median of neighbours; edges), MV range / MVRANGE.
- **Intensity compensation** (LUMSCALE / LUMSHIFT remap of the reference).
- SKIPMB bitplane; CBPCY for inter; inter coefficient VLC sets.

### M6 — Sub-pel interpolation + motion compensation — **M–L** (~1.5–2 weeks)
- Half-pel & quarter-pel; bicubic and bilinear filters; rounding control.
- Luma full/half/quarter-pel, chroma MV derivation, clamp to padded reference.
- **Done when:** P-frames bit-exact vs ffmpeg.

### M7 — B-frames — **M** (~1–1.5 weeks)
- BFRACTION; direct / forward / backward / interpolated modes; B-frame MV
  prediction; not stored as references.

### M8 — Advanced Profile (WVC1) — **M–L** (~1.5–2.5 weeks)
- **BDU start codes** + **EBDU** emulation-prevention removal (`0x000003`).
- Sequence header (in-band), **entry-point header**, HRD params (skip).
- **Range mapping** (luma/chroma map) vs Simple/Main range reduction.
- Display vs coded dimensions / aspect.
- **Done when:** progressive Advanced-profile I-frame thumbnails work.

### M9 — Advanced interlace (field / frame pictures) — **XL** (~3–5 weeks)
- Field/frame picture coding, interlaced MV prediction, field MC.
- **For thumbnails this is largely skippable** — decode progressive / I only and
  fall back to a placeholder on interlaced-field pictures.

---

## Effort summary

| Scenario | Milestones | Rough effort |
|---|---|---|
| **WMV3 thumbnail (MVP)** | M0–M4 | **6–8 weeks** |
| **+ WVC1 (Advanced) thumbnail** | + M8 | **+2 weeks** |
| **Full decoder (playback, all profiles)** | + M5–M9 | **+10–16 weeks** |

For `cm`, the target is **M0–M4 (+ M8 for WVC1)**. M5–M9 are out of scope for
thumbnailing and listed only for completeness.

---

## Test rig (to set up alongside M2)

- `ffmpeg -i in.wmv -frames:v 1 -f rawvideo ref.yuv` → golden first frame.
- Instrumented ffmpeg build dumping per-MB / per-block / per-edge state behind
  env flags, with a matching dump path in this decoder for diffing.
- Per-plane exact-pixel counters + PSNR; per-4×4 diff histogram to localise
  overlap / loop-filter bugs.
