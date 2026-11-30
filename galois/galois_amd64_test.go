//go:build amd64
// +build amd64

package galois

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func Test_Vect_GFNI(t *testing.T) {
	if !cpu.X86.HasAVX512GFNI {
		t.Skip("AVX512GFNI not supported")
	}
	test_vect(t, vectFuncs{
		mulVect_gfni,
		mulXorVect_gfni,
		xorVect_simd,
		lastIndex_simd,
	})
}

func Benchmark_Vect_GFNI(b *testing.B) {
	if !cpu.X86.HasAVX512GFNI {
		b.Skip("AVX512GFNI not supported")
	}
	bench_vect(b, vectFuncs{
		mulVect_gfni,
		mulXorVect_gfni,
		xorVect_simd,
		lastIndex_simd,
	})
}
