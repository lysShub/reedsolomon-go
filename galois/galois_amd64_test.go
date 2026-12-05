//go:build amd64
// +build amd64

package galois

import (
	"testing"
)

func Test_Vect_GFNI(t *testing.T) {
	if !useGFNI {
		t.Skip("GFNI not supported")
	}
	test_vect(t, vectFuncs{
		mulVect_gfni,
		mulXorVect_gfni,
		xorVect_simd,
		lastIndex_simd,
	})
}

func Benchmark_Vect_GFNI(b *testing.B) {
	if !useGFNI {
		b.Skip("GFNI not supported")
	}
	bench_vect(b, vectFuncs{
		mulVect_gfni,
		mulXorVect_gfni,
		xorVect_simd,
		lastIndex_simd,
	})
}
