# go-vc1

A **SMPTE VC-1** video decoder in **pure Go** — no cgo, no external binaries,
cross-platform. Targets **WMV3** (VC-1 Simple/Main profile) and **WVC1** (VC-1
Advanced profile).

This is a **decoder only** (no encoder).

> ## ⚠️ WORK IN PROGRESS — EDUCATIONAL / RESEARCH
>
> A clean-room study of the VC-1 bitstream (written from the public **SMPTE 421M**
> standard text, cross-checked bit-exactly against FFmpeg `vc1dec` used purely as
> a black-box oracle — see [`NOTICE`](NOTICE)), and a study of how LLMs perform at
> reverse-engineering hard video formats. Dead-ends are kept as part of the record.
>
> **For production use**, reach for **FFmpeg** (LGPL): `ffmpeg -i in.wmv out.png`.
>
> **PATENT NOTE:** VC-1 is *not* royalty-free (MPEG-LA VC-1 pool). Licensing for
> production use is the user's responsibility.

## Goal: thumbnails for `cm`

The intended use is generating thumbnails, which need only the **first I-frame**.
That makes milestones **M0–M4 the MVP** (no motion compensation, no inter
frames). See [`SPEC.md`](SPEC.md) for the full implementation plan.

## Milestone roadmap

| # | Milestone | Difficulty | State |
|---|-----------|:---:|:---:|
| M0 | Containers (ASF/AVI) + bitstream reader | S | ✅ |
| M1 | Headers — sequence + picture (Simple/Main) | S–M | ✅ |
| M2 | I-frame intra core: DC/AC pred, coeff VLC, dequant | L | ✅ |
| M3 | Inverse transforms (8×8; 8×4/4×8/4×4 for inter) | M | ✅ (8×8) |
| M4 | Overlap smoothing + in-loop deblocking → **bit-exact I-frame** | L | ✅ |
| → | **✅ MVP DONE: WMV3 I-frame decodes byte-exact vs ffmpeg** | | |
| M5 | P-frames: MV + intensity compensation | L | ⬜ |
| M6 | Sub-pel interpolation + motion compensation | M–L | ⬜ |
| M7 | B-frames | M | ⬜ |
| M8 | Advanced Profile (WVC1): start codes/EBDU, entry-point, range map | M–L | ⬜ |
| M9 | Advanced interlace (field/frame) — skippable for thumbnails | XL | ⬜ |

Rough effort: **MVP (M0–M4) ≈ 6–8 weeks**; + WVC1 (M8) ≈ +2 weeks; full
playback (M5–M9) ≈ +10–16 weeks.

## Layout (planned)

```
go-vc1/
  SPEC.md            implementation spec + milestones (start here)
  spec/REFERENCE.md  external references (SMPTE 421M, ffmpeg, Kostya's blog…)
  go.mod  LICENSE  NOTICE
```

## References

See [`spec/REFERENCE.md`](spec/REFERENCE.md).
