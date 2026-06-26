# go-vc1 — External references

What to read, what role each source plays, and the licensing caveat for each.
**Code-provenance rule (see ../NOTICE):** the SMPTE standard is the source of
truth for syntax/tables; ffmpeg and NihAV are **behavioural black-box oracles
only** — read for understanding, never translate or copy.

---

## 1. Primary specification (source of truth)

- **SMPTE 421M / SMPTE ST 421 — "VC-1 Compressed Video Bitstream Format and
  Decoding Process."** The published standard. Contains the full bitstream
  syntax AND the **VLC tables** (transform AC coding sets, CBPCY, MV, BFRACTION,
  …). Transcribing tables from the standard text is clean.
  - ✅ **Local copy:** [`s421m.pdf`](./s421m.pdf) (500 pp; VC-1 Spec draft
    `C24.008-VC1-Spec-DS1`). This is the working reference for M1/M2.
  - There is also a widely-circulated SMPTE *RP 227* / informative material and
    the original Microsoft "VC-1 Technical Overview" whitepaper — useful for the
    high-level picture but the normative tables are in 421M.

## 2. Behavioural oracle (do NOT copy code)

- **FFmpeg `libavcodec/vc1*.c`** (LGPL-2.1+). The de-facto reference decoder and
  our instrumented oracle for per-MB / per-block / per-edge dumps. Build a
  debug ffmpeg, gate dumps behind env flags, diff against go. **No translation.**

---

## 3. Kostya's Boring Codec World — the reverse-engineering write-ups

<https://codecs.multimedia.cx/> — blog of **Kostya Shishkov**, the original
author of FFmpeg's VC-1 decoder. Invaluable for the *why* and for the
undocumented quirks that the spec glosses over. VC-1 category:
<https://codecs.multimedia.cx/category/vc-1/>

Directly useful posts:

| Post | Why it helps |
|---|---|
| [Some notes on old WMV3](https://codecs.multimedia.cx/2010/01/some-notes-on-old-wmv3/) | `RES_RTM` flag → transform-pattern / subblock coding differences in old WMV3. Affects M2/M3. |
| [Complex Profile is supported a bit](https://codecs.multimedia.cx/2007/02/vc-1-complex-profile-is-supported-a-bit/) | `RES_X8`, `RES_FASTTX`, `RES_RTM` reserved-flag meanings in I/P headers (Main/“complex” WMV3). M1. |
| [X8intra is there!](https://codecs.multimedia.cx/2007/11/x8intra-is-there/) | X8 intra keyframe coding (Huffman 8×8 DCT + spatial pred + loop filter) — the WMV9 “complex profile” I-frame path. |
| [VC-1 interlaced: sine-wave expectations](https://codecs.multimedia.cx/2010/08/vc-1-interlaced-sine-wave-expectations/) | Field/interlace MC + bitreading complexity. Relevant only at M9. |
| [VC-1 test source](https://codecs.multimedia.cx/2008/05/vc-1-test-source/) | RCV muxer to wrap raw VC-1 for the reference decoder — handy for the M2 test rig. |
| [Blu-Ray / HD-DVD posts](https://codecs.multimedia.cx/2007/02/hd-dvd-decoding/) | Advanced-profile-in-MPEG-TS carriage; context for M8. |

---

## 4. Reverse-engineering tooling

The clean-room tooling lives in [`../re/`](../re/) — see `../re/README.md`:

- **Table extractors** (`re/gen_dc.py`, `re/gen_ac.py`) — parse the SMPTE 421M
  spec text into the Go VLC/run-level tables (`dc_table.go`, `ac_table.go`).
- **ffmpeg oracle** (`re/oracle.sh` + the `VC1_DUMP` instrumentation in
  `re/ffmpeg-vc1-dump.c`) — an instrumented ffmpeg dumps per-MB / per-block /
  per-transform / scan-table state, diffed byte-for-byte against the Go decoder.

ffmpeg decodes `wmv3`/`vc1` and serves only as a behavioural black box (no code
copied). Note: ffmpeg has **no WMV3/VC-1 encoder**, so samples must be sourced,
not generated; the spec PDF is the source of truth for tables, and a few PDF
cells that fail to render (the zig-zag scan tables) are recovered via the oracle.

WMV3 test samples and golden YUV dumps are kept as local media (outside the
repo); the Go tests skip when they are absent.
