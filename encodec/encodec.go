package encodec

import (
	"github.com/lysShub/bytespool-go"
	"github.com/lysShub/debug-go"
)

var Pooler bytespool.Pool[[]byte, byte]

func Matrix(matrix []byte, grousize, datasize uint8) int {
	g, d := int(grousize), int(datasize)

	if debug.Debug() {
		debug.GreaterOrEqual(len(matrix), g*d)
	}
	return encodeMatrix(matrix, g, d)
}

const stackAlloc = 1024 + 512

func encodeMatrix(dst []byte, g, d int) int {
	total := g*d + 4*d*d

	if total <= stackAlloc {
		var b [stackAlloc]byte
		return encodeMatrixBuf(dst, b[:], g, d)
	} else {
		b := Pooler.Get(total)
		defer Pooler.Put(b)
		return encodeMatrixBuf(dst, b, g, d)
	}
}
func encodeMatrixBuf(dst, buf []byte, g, d int) int {
	baseMatrixBuf(dst, buf, g, d)

	var idxs [256]int
	for i := range idxs[:d] {
		idxs[i] = i
	}
	rows := delRows(dst[:g*d], g, idxs[:d]...)
	return rows * d
}

func baseMatrixBuf(dst, buf []byte, g, d int) {
	vm := buf[:g*d]
	sq := buf[g*d : g*d+d*d]
	inv := buf[g*d+d*d : g*d+2*d*d]
	work := buf[g*d+2*d*d : g*d+4*d*d]

	vandermonde(vm, g)
	sub(sq, vm, g, 0, 0, d, d)
	invert(inv, work, sq, d)
	mul(dst, vm, g, inv, d)
}
