//go:build !amd64 && !arm64
// +build !amd64,!arm64

package galois

import (
	"testing"
)

func Test_Vect_GO(t *testing.T) {
	test_vect(t, vectFuncs{
		mulVect_go,
		mulXorVect_go,
		xorVect_go,
		lastIndex_go,
	})
}

func Benchmark_Vect_GO(b *testing.B) {
	bench_vect(b, vectFuncs{
		mulVect_go,
		mulXorVect_go,
		xorVect_go,
		lastIndex_go,
	})
}
