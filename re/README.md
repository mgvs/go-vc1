# re/ — reverse-engineering & black-box tooling

Clean-room tooling used to build and verify the decoder. Nothing here ships in
the library; it documents how the Go tables were produced and how decoded
state is checked against a behavioural oracle.

**Provenance rule:** the SMPTE 421M spec text is the source of truth for all
tables. FFmpeg is used only as an instrumented *black box* — its intermediate
state is dumped and diffed, never its source translated. See `../NOTICE`.

## Table extractors (spec → Go)

Both read the spec text (`../spec/s421m.txt`, produced by
`pdftotext -layout ../spec/s421m.pdf`) and emit Go source:

- `gen_dc.py` → `../dc_table.go` — intra DC differential VLC tables
  (SMPTE 421M §11.7, Tables 173-176).
- `gen_ac.py` → `../ac_table.go` — all eight AC coding sets
  (High/Low-Motion + Mid/High-Rate × Intra/Inter, Tables 177-232) plus the
  four 8×8 zig-zag descan tables.

Run from this directory:

    python3 gen_dc.py
    python3 gen_ac.py

The zig-zag scan tables are hard-coded in `gen_ac.py`: two cells per scan table
fail to render in the spec PDF, so the scan arrays were recovered from the
ffmpeg oracle (`ZZ` dump, see below) — a factual constant, not copied code.

## ffmpeg oracle

`oracle.sh` runs an instrumented ffmpeg that prints per-MB / per-block /
per-transform / scan-table state to stderr, gated behind `VC1_DUMP`. The Go
tests diff their decoded values against this dump (and against a plain
`ffmpeg -i in.wmv -frames:v 1 -f rawvideo` golden frame).

The instrumentation added to ffmpeg's `libavcodec/vc1_block.c`
(`vc1_decode_i_blocks`) is recorded in `ffmpeg-vc1-dump.c`. Reconfigure
ffmpeg with the vc1/wmv3 decoders + asf demuxer, apply those snippets, and
`make ffmpeg_g`. Dump lines:

    ZZ  <table> : <64 scan indices>                  (4 zig-zag tables)
    MBH <mbx> <mby> cbp <cbp> acpred <bit>           (per macroblock)
    BLK <mbx> <mby> <blk> coded <bit> : <64 coeffs>  (dequantized, pre-transform)
    TRB <mbx> <mby> <blk> : <64 residual>            (post inverse-transform)
