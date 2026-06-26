#!/bin/sh
# Run the instrumented ffmpeg oracle on a WMV3 clip and capture its per-MB /
# per-block / per-transform / scan-table dump for diffing against the Go decoder.
#
# Requires a local ffmpeg built with the vc1/wmv3 decoders + asf demuxer and the
# VC1_DUMP instrumentation from ffmpeg-vc1-dump.c applied to
# libavcodec/vc1_block.c (vc1_decode_i_blocks). Reconfigure example:
#   ./configure --disable-everything --disable-doc --disable-network \
#     --enable-decoder=vc1 --enable-decoder=wmv3 --enable-parser=vc1 \
#     --enable-demuxer=asf --enable-protocol=file \
#     --enable-muxer=null --enable-encoder=rawvideo --enable-muxer=rawvideo
#   make ffmpeg_g
#
# Dump format (stderr):
#   ZZ  <table> : <64 scan indices>
#   MBH <mbx> <mby> cbp <cbp> acpred <bit>
#   BLK <mbx> <mby> <blk> coded <bit> : <64 dequantized coeffs, pre-transform>
#   TRB <mbx> <mby> <blk> : <64 residual, post inverse-transform>
#
# Usage: oracle.sh <ffmpeg_g> <input.wmv> <out.txt>
# ffmpeg exits non-zero after -frames:v 1 (early EOF); the dump is still complete.
FFMPEG="${1:?path to instrumented ffmpeg_g}"
IN="${2:?input .wmv}"
OUT="${3:?output dump file}"
VC1_DUMP=1 "$FFMPEG" -hide_banner -loglevel error -an -i "$IN" -frames:v 1 -f null /dev/null 2>"$OUT" || true
echo "wrote $OUT: $(grep -c '^MBH' "$OUT") MBs, $(grep -c '^BLK' "$OUT") blocks"
