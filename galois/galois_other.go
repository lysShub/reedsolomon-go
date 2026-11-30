//go:build !amd64 && !arm64
// +build !amd64,!arm64

package galois

func mulVect(c byte, i, o []byte)    { mulVect_go(c, i, o) }
func mulXorVect(c byte, i, o []byte) { mulXorVect_go(c, i, o) }
func xorVect(i, o []byte)            { xorVect_go(i, o) }
func lastIndex(s []byte, v byte) int { return lastIndex_go(s, v) }
