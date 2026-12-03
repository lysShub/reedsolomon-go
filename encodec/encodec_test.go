package encodec

import (
	"bytes"
	"testing"

	"github.com/lysShub/bytespool-go"
	"github.com/lysShub/debug-go"
)

func Test_Encodec(t *testing.T) {
	cases := []struct {
		g, d uint8
	}{
		{3, 2},
		{5, 3},
		{8, 5},
		{10, 4},
		{20, 8},
		{64, 32},
		{128, 64},
		{255, 254},
		{3, 1},
		{8, 1},
	}

	for _, tc := range cases {
		act := make([]byte, int(tc.g)*int(tc.d))
		n := Matrix(act, tc.g, tc.d)

		rows := int(tc.g) - int(tc.d)
		cols := int(tc.d)
		if n != rows*cols {
			t.Fatalf("%v: shape mismatch: want %dx%d=%d bytes, got %d", tc, rows, cols, rows*cols, n)
		}
		nonZero := false
		for _, v := range act[:n] {
			if v != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			t.Fatalf("%v: all-zero matrix", tc)
		}
	}
}

func Test_Encodec_String(t *testing.T) {
	dst := make([]byte, 8*5)

	n := Matrix(dst, 8, 5)
	exp1 := `[  7,  7,  6,  6,  1]
[  9,  8,  9,  8,  1]
[ 15, 14, 14, 15,  1]`
	if got := matrixString(dst[:n], n/5); got != exp1 {
		t.Fatalf("act1 mismatch:\n%s", got)
	}
}

func Test_swapRow(t *testing.T) {
	m := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	exp := append([]byte(nil), m...)

	swapRow(m, 2, 0, 0)
	if !bytes.Equal(m, exp) {
		t.Fatalf("swapRow(r1==r2) changed matrix: %v", m)
	}

	swapRow(m, 2, 0, 1)
	if !bytes.Equal(m, []byte{5, 6, 7, 8, 1, 2, 3, 4}) {
		t.Fatalf("swapRow(r1!=r2) wrong: %v", m)
	}
}

func Test_bytespool(t *testing.T) {
	bytespool.DebugClear()
	const g, d = 100, 50
	dst := make([]byte, g*d)
	Matrix(dst, g, d)
	if n := bytespool.DebugLength(); n != 0 {
		t.Fatalf("DebugLength = %d, want 0", n)
	}
}

var (
	groupsize uint8 = 8
	datasize  uint8 = 5
)

func Benchmark_baseMatrix(b *testing.B) {
	dst := make([]byte, 255*255)
	buf := make([]byte, 255*255+4*255*255)
	b.ReportAllocs()

	for b.Loop() {
		baseMatrixBuf(dst, buf, int(groupsize), int(datasize))
	}
}

func Benchmark_encodeMatrix(b *testing.B) {
	dst := make([]byte, 255*255)
	b.ReportAllocs()

	for b.Loop() {
		encodeMatrix(dst, int(groupsize), int(datasize))
	}
}

func Test_NoEscape(t *testing.T) {
	if debug.Debug() {
		t.Skip("bytespool debug instrumentation allocates")
	}

	tests := []struct {
		name   string
		g, d   int
		branch string
	}{
		{"stack", 8, 5, "stack"},
		{"pool", 50, 20, "pool"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if total := tt.g*tt.d + 4*tt.d*tt.d; (total <= stackAlloc) != (tt.branch == "stack") {
				t.Fatalf("g=%d d=%d total=%d does not hit %s branch", tt.g, tt.d, total, tt.branch)
			}

			dst := make([]byte, tt.g*tt.d)
			if n := testing.AllocsPerRun(1000, func() {
				encodeMatrix(dst, tt.g, tt.d)
			}); n != 0 {
				t.Fatalf("encodeMatrix(%d, %d) allocs/run = %.1f, want 0", tt.g, tt.d, n)
			}
		})
	}
}
