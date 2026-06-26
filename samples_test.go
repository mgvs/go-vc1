package vc1

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// sample is a discovered test fixture: a WMV clip plus the companion artifacts
// named <base>.frame0.yuv (golden), <base>.prelf.yuv (golden pre-loop-filter)
// and <base>.oracle.txt (instrumented-ffmpeg dump), if present. Fixtures are
// discovered by globbing testdata/*.wmv so no real filenames appear in tests.
type sample struct {
	wmv, yuv, prelf, oracle string
}

func discoverSamples(t *testing.T) []sample {
	t.Helper()
	ms, _ := filepath.Glob(filepath.Join("testdata", "*.wmv"))
	sort.Strings(ms)
	var out []sample
	for _, m := range ms {
		if _, err := os.Stat(m); err != nil { // skip broken symlinks
			continue
		}
		base := strings.TrimSuffix(m, ".wmv")
		out = append(out, sample{
			wmv:    m,
			yuv:    base + ".frame0.yuv",
			prelf:  base + ".prelf.yuv",
			oracle: base + ".oracle.txt",
		})
	}
	return out
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// primarySample returns the first discovered fixture that has an oracle dump
// (for the per-MB/per-block verification tests), skipping if none.
func primarySample(t *testing.T) sample {
	t.Helper()
	for _, s := range discoverSamples(t) {
		if fileExists(s.oracle) {
			return s
		}
	}
	t.Skip("no test sample with an oracle dump in testdata/")
	return sample{}
}

// loadFrame0 opens the primary fixture and returns its decoder plus the first
// (I) frame payload.
func loadFrame0(t *testing.T) (*Decoder, []byte) {
	t.Helper()
	return decodeFirst(t, primarySample(t).wmv)
}

func decodeFirst(t *testing.T, path string) (*Decoder, []byte) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("sample missing: %v", err)
	}
	dx, err := OpenASF(data)
	if err != nil {
		t.Fatalf("OpenASF: %v", err)
	}
	fourcc, w, h, extradata := dx.Codec()
	dec, err := NewDecoder(fourcc, w, h, extradata)
	if err != nil {
		t.Fatalf("NewDecoder: %v", err)
	}
	p, err := dx.ReadPacket()
	if err != nil {
		t.Fatalf("ReadPacket: %v", err)
	}
	return dec, p.Data
}

// oracleMB is one macroblock's reference data from the instrumented-ffmpeg dump.
type oracleMB struct {
	cbp    int
	acpred int
	blocks [6][64]int // dequantized coefficients, ffmpeg natural order
	trans  [6][64]int // post-inverse-transform residual
}

// loadOracle parses an instrumented-ffmpeg dump (MBH/BLK/TRB lines) keyed by (mbx,mby).
func loadOracle(t *testing.T, path string) map[[2]int]*oracleMB {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("oracle missing (run re/oracle.sh): %v", err)
	}
	defer f.Close()
	out := map[[2]int]*oracleMB{}
	mb := func(x, y int) *oracleMB {
		k := [2]int{x, y}
		if out[k] == nil {
			out[k] = &oracleMB{}
		}
		return out[k]
	}
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		fld := strings.Fields(sc.Text())
		switch {
		case len(fld) >= 7 && fld[0] == "MBH":
			m := mb(atoi(fld[1]), atoi(fld[2]))
			m.cbp = atoi(fld[4])
			m.acpred = atoi(fld[6])
		case len(fld) >= 7 && fld[0] == "BLK":
			m := mb(atoi(fld[1]), atoi(fld[2]))
			k := atoi(fld[3])
			ci := 0
			for i := 6; i < len(fld) && ci < 64; i++ {
				if fld[i] == ":" {
					continue
				}
				m.blocks[k][ci] = atoi(fld[i])
				ci++
			}
		case len(fld) >= 5 && fld[0] == "TRB":
			m := mb(atoi(fld[1]), atoi(fld[2]))
			k := atoi(fld[3])
			ci := 0
			for i := 4; i < len(fld) && ci < 64; i++ {
				if fld[i] == ":" {
					continue
				}
				m.trans[k][ci] = atoi(fld[i])
				ci++
			}
		}
	}
	return out
}
