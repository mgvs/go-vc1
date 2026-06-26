/* VC1_DUMP instrumentation for ffmpeg's libavcodec/vc1_block.c.
 *
 * These four snippets are inserted into vc1_decode_i_blocks() to make ffmpeg an
 * instrumented black-box oracle. All are gated on getenv("VC1_DUMP") so a normal
 * build is unaffected. They are NOT part of go-vc1 — they document how the
 * oracle dump (consumed by re/oracle.sh and the Go tests) is produced. ffmpeg is
 * used only as a behavioural reference; no ffmpeg source is translated into Go.
 */

/* (1) Scan tables — once, before the macroblock loop (after codingset2 is set,
 *      before "Set DC scale"). Emits the four zig-zag descan tables. */
if (getenv("VC1_DUMP")) {
    int zt, zi;
    for (zt = 0; zt < 4; zt++) {
        fprintf(stderr, "ZZ %d :", zt);
        for (zi = 0; zi < 64; zi++) fprintf(stderr, " %d", v->zz_8x8[zt][zi]);
        fprintf(stderr, "\n");
    }
}

/* (2) MB header — right after `v->s.ac_pred = get_bits1(&v->gb);`. */
if (getenv("VC1_DUMP"))
    fprintf(stderr, "MBH %d %d cbp %d acpred %d\n", s->mb_x, s->mb_y, cbp, v->s.ac_pred);

/* (3) Dequantized block (pre-transform) — inside the `for (k...)` loop, right
 *      after the vc1_decode_i_block(...) call. */
if (getenv("VC1_DUMP")) {
    int16_t *blk = v->block[v->cur_blk_idx][block_map[k]];
    int z;
    fprintf(stderr, "BLK %d %d %d coded %d :", s->mb_x, s->mb_y, k, val);
    for (z = 0; z < 64; z++) fprintf(stderr, " %d", blk[z]);
    fprintf(stderr, "\n");
}

/* (4) Inverse-transformed residual — right after the
 *      v->vc1dsp.vc1_inv_trans_8x8(...) call in the same loop. */
if (getenv("VC1_DUMP")) {
    int16_t *blk = v->block[v->cur_blk_idx][block_map[k]];
    int z;
    fprintf(stderr, "TRB %d %d %d :", s->mb_x, s->mb_y, k);
    for (z = 0; z < 64; z++) fprintf(stderr, " %d", blk[z]);
    fprintf(stderr, "\n");
}
