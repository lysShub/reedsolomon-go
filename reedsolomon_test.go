package reedsolomon_test

import (
	"bytes"
	"crypto/rand"
	mrand "math/rand"
	"slices"
	"testing"

	"github.com/lysShub/reedsolomon-go"
)

func makes(rows, cols int) (v [][]byte) {
	for i := 0; i < rows; i++ {
		v = append(v, make([]byte, cols))
	}
	return v
}
func deletes[T any](s []T, idxs ...int) []T {
	slices.Sort(idxs)
	for j := len(idxs) - 1; j >= 0; j-- {
		i := idxs[j]
		s = slices.Delete(s, i, i+1)
	}
	return s
}

func Test_Base(t *testing.T) {
	t.Run("{2, 3} one data block lost", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 3, Datasize: 2}

		// data: first 2 data blocks, last 1 parity
		var datas = make([][]byte, 2)
		datas[0] = []byte{1, 2, 3, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
		datas[1] = []byte{4, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
		var parity = makes(1, len(datas[0]))

		{ // encode
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
		}

		var blocks = append(datas, parity...)
		blocks = deletes(blocks, 1) // lose datas[1]

		{ // reconst
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{0, 2}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.Equal(datas[1], reconst[0]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

	t.Run("{3, 5} one data block lost", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 5, Datasize: 3}

		var datas = make([][]byte, 3)
		datas[0] = []byte{1, 2, 3, 4}
		datas[1] = []byte{4, 3, 0, 0}
		datas[2] = []byte{2, 1, 6, 9}
		var parity = makes(2, len(datas[0]))

		{ // encode
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
			reedsolomon.Encode(para, datas[2], 2, parity)
		}

		var blocks = append(datas, parity...)
		blocks = deletes(blocks, 1) // lose datas[1]

		{ // reconst
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{1, 2, 3, 4}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.Equal(datas[1], reconst[0]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

	t.Run("{3, 5} one data and one parity lost", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 5, Datasize: 3}

		var datas = make([][]byte, 3)
		datas[0] = []byte{1, 2, 3, 4}
		datas[1] = []byte{4, 3, 0, 0}
		datas[2] = []byte{2, 1, 6, 9}
		var parity = makes(2, len(datas[0]))

		{ // encode
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
			reedsolomon.Encode(para, datas[2], 2, parity)
		}

		var blocks = append(datas, parity...)
		blocks = deletes(blocks, 1, 3)

		{ // reconst
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{0, 2, 4}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.Equal(datas[1], reconst[0]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

	t.Run("{3, 5} two parity blocks lost", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 5, Datasize: 3}

		var datas = make([][]byte, 3)
		datas[0] = []byte{1, 2, 3, 4}
		datas[1] = []byte{4, 3, 0, 0}
		datas[2] = []byte{2, 1, 6, 9}
		var parity = makes(2, len(datas[0]))

		{ // encode
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
			reedsolomon.Encode(para, datas[2], 2, parity)
		}

		var blocks = append(datas, parity...)
		blocks = deletes(blocks, 3, 4)

		{ // reconst
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{0, 1, 2}, reconst)
			if n != 0 {
				t.Fatalf("n = %d, want 0", n)
			}
		}
	})

	t.Run("datasize ==  1", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 3, Datasize: 1}

		// data: first 1 data block, last 2 parity
		var datas = make([][]byte, 1)
		datas[0] = []byte{1, 2, 3, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
		var parity = makes(2, len(datas[0]))

		{ // encode
			reedsolomon.Encode(para, datas[0], 0, parity)
		}

		var blocks = append(datas, parity...)
		blocks = deletes(blocks, 0, 2) // lose datas[0,2]

		{ // reconst
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{1}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.Equal(datas[0], reconst[0]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})
}

func Test_NotAlign(t *testing.T) {
	// test encode/reconstruct with unaligned block lengths

	var buildBlocks = func(datas [][]byte, parity [][]byte) [][]byte {
		var blocks [][]byte

		size := 0
		for _, e := range datas {
			blocks = append(blocks, slices.Clone(e))
			size = max(size, len(e))
		}
		for _, e := range parity {
			// parity length = longest data length
			blocks = append(blocks, slices.Clone(e[:size]))
		}
		return blocks
	}

	t.Run("{2, 3} block length mismatch 1", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 3, Datasize: 2}
		var datas = make([][]byte, 2)
		datas[0] = []byte{1, 2, 3, 4}
		datas[1] = []byte{4, 3}

		var parity = makes(0xff, 0xff)
		{
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
		}

		var blocks = buildBlocks(datas, parity[:para.Paritysize()])
		blocks = deletes(blocks, 1)

		{
			var reconst = makes(0xff, 0xff)
			n := reedsolomon.Reconst(para, blocks, []uint8{0, 2}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.HasPrefix(reconst[0], datas[1]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

	t.Run("{2, 3} block length mismatch 2", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 3, Datasize: 2}
		var datas = make([][]byte, 2)
		datas[0] = []byte{1, 2, 3, 4}
		datas[1] = []byte{4, 3}

		var parity = makes(0xff, 0xff)
		{
			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
		}

		var blocks = buildBlocks(datas, parity[:para.Paritysize()])
		blocks = deletes(blocks, 0)

		{
			var reconst = makes(1, len(datas[0]))
			n := reedsolomon.Reconst(para, blocks, []uint8{1, 2}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.HasPrefix(reconst[0], datas[0]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

	t.Run("{2, 3} parity matrix nonzero, datas[0] not longest", func(t *testing.T) {
		var para = reedsolomon.Para{Groupsize: 3, Datasize: 2}

		var datas = make([][]byte, 2)
		datas[0] = []byte{4, 3}
		datas[1] = []byte{1, 2, 3, 4}

		var parity = makes(0xff, 0xff)
		for _, e := range parity {
			rand.Read(e)
		}
		{
			// require parity[i][len(datas[0]):] zero
			for _, e := range parity {
				clear(e[len(datas[0]):])
			}

			reedsolomon.Encode(para, datas[0], 0, parity)
			reedsolomon.Encode(para, datas[1], 1, parity)
		}

		var blocks = buildBlocks(datas, parity[:para.Paritysize()])
		blocks = deletes(blocks, 1)

		{
			var reconst = makes(0xff, 0xff)
			for _, e := range reconst {
				rand.Read(e)
			}
			// require reconst[i][len(blocks[0]):] zero
			for _, e := range reconst {
				clear(e[len(blocks[0]):])
			}

			n := reedsolomon.Reconst(para, blocks, []uint8{0, 2}, reconst)
			if n != 1 {
				t.Fatalf("n = %d, want 1", n)
			}
			if !bytes.HasPrefix(reconst[0], datas[1]) {
				t.Fatalf("reconst mismatch")
			}
		}
	})

}

// Test_Reconst_Random checks Reconst against the original data across random
// parameters, unequal block lengths and random loss patterns.
func Test_Reconst_Random(t *testing.T) {
	rng := mrand.New(mrand.NewSource(0x5eed))

	for iter := 0; iter < 300; iter++ {
		g := uint8(2 + rng.Intn(30))
		d := uint8(1 + rng.Intn(int(g)))
		para := reedsolomon.Para{Groupsize: g, Datasize: d}

		maxlen := 1
		datas := make([][]byte, d)
		for i := range datas {
			n := 1 + rng.Intn(16)
			b := make([]byte, n)
			rng.Read(b)
			datas[i] = b
			maxlen = max(maxlen, n)
		}

		parity := makes(int(para.Paritysize()), maxlen)
		if para.Paritysize() > 0 {
			for i := range datas {
				reedsolomon.Encode(para, datas[i], uint8(i), parity)
			}
		}

		var blocks [][]byte
		for _, b := range datas {
			blocks = append(blocks, slices.Clone(b))
		}
		for _, b := range parity {
			blocks = append(blocks, slices.Clone(b))
		}

		maxLoss := int(g - d)
		loss := 0
		if maxLoss > 0 {
			loss = rng.Intn(maxLoss + 1)
		}
		lost := make(map[int]bool, loss)
		for _, x := range rng.Perm(int(g))[:loss] {
			lost[x] = true
		}

		var rblocks [][]byte
		var ridx []uint8
		for i := 0; i < int(g); i++ {
			if !lost[i] {
				rblocks = append(rblocks, blocks[i])
				ridx = append(ridx, uint8(i))
			}
		}

		var missing []int
		for i := 0; i < int(d); i++ {
			if lost[i] {
				missing = append(missing, i)
			}
		}

		rec := makes(int(d), maxlen)
		n := reedsolomon.Reconst(para, rblocks, ridx, rec)
		if n != len(missing) {
			t.Fatalf("iter %d para {%d,%d} lost %v: n = %d, want %d", iter, g, d, lost, n, len(missing))
		}
		for u, di := range missing {
			if !bytes.HasPrefix(rec[u], datas[di]) {
				t.Fatalf("iter %d para {%d,%d} lost %v: reconst[%d] mismatch", iter, g, d, lost, u)
			}
		}
	}
}

// Test_Reconst_LargeM_Pool exercises the pool-backed A scratch branch
// (m*m > 512) by losing many data blocks.
func Test_Reconst_LargeM_Pool(t *testing.T) {
	const g, d = 60, 35
	para := reedsolomon.Para{Groupsize: g, Datasize: d}

	const maxlen = 16
	datas := makes(d, maxlen)
	for i := range datas {
		for j := range datas[i] {
			datas[i][j] = byte(i*7 + j)
		}
	}
	parity := makes(g-d, maxlen)
	for i := range datas {
		reedsolomon.Encode(para, datas[i], uint8(i), parity)
	}

	var blocks [][]byte
	for _, b := range datas {
		blocks = append(blocks, slices.Clone(b))
	}
	for _, b := range parity {
		blocks = append(blocks, slices.Clone(b))
	}

	// 丢 24 个数据块：m=24，m*m=576 > 512，走 Pooler。
	const loss = 24
	lost := make(map[int]bool, loss)
	for i := 0; i < loss; i++ {
		lost[i] = true
	}
	var rblocks [][]byte
	var ridx []uint8
	for i, b := range blocks {
		if !lost[i] {
			rblocks = append(rblocks, b)
			ridx = append(ridx, uint8(i))
		}
	}

	rec := makes(loss, maxlen)
	if n := reedsolomon.Reconst(para, rblocks, ridx, rec); n != loss {
		t.Fatalf("n = %d, want %d", n, loss)
	}
	for i := 0; i < loss; i++ {
		if !bytes.HasPrefix(rec[i], datas[i]) {
			t.Fatalf("reconst[%d] mismatch", i)
		}
	}
}

// Test_Reconst_NonDestructive checks that Reconst does not modify the
// received blocks (it writes residuals into the output buffers instead).
func Test_Reconst_NonDestructive(t *testing.T) {
	const g, d, blen = 12, 8, 16
	para := reedsolomon.Para{Groupsize: g, Datasize: d}

	datas := makes(d, blen)
	for i := range datas {
		for j := range datas[i] {
			datas[i][j] = byte(i + j + 1)
		}
	}
	parity := makes(g-d, blen)
	for i := range datas {
		reedsolomon.Encode(para, datas[i], uint8(i), parity)
	}

	var blocks [][]byte
	for _, b := range datas {
		blocks = append(blocks, slices.Clone(b))
	}
	for _, b := range parity {
		blocks = append(blocks, slices.Clone(b))
	}
	bak := make([][]byte, len(blocks))
	for i := range blocks {
		bak[i] = slices.Clone(blocks[i])
	}

	lost := map[int]bool{1: true, 4: true}
	var rblocks [][]byte
	var ridx []uint8
	for i, b := range blocks {
		if !lost[i] {
			rblocks = append(rblocks, b)
			ridx = append(ridx, uint8(i))
		}
	}
	rec := makes(len(lost), blen)
	if n := reedsolomon.Reconst(para, rblocks, ridx, rec); n != len(lost) {
		t.Fatalf("n = %d, want %d", n, len(lost))
	}
	for i := range blocks {
		if !bytes.Equal(blocks[i], bak[i]) {
			t.Fatalf("block %d was modified", i)
		}
	}
}

func Benchmark_Encode(b *testing.B) {
	b.Run("large", func(b *testing.B) {
		benchEncode(b, reedsolomon.Para{Groupsize: 255, Datasize: 250}, 1400)
	})
	b.Run("small", func(b *testing.B) {
		benchEncode(b, reedsolomon.Para{Groupsize: 8, Datasize: 4}, 1400)
	})
}
func benchEncode(b *testing.B, para reedsolomon.Para, blen int) {
	g, d := int(para.Groupsize), int(para.Datasize)
	datas := makes(d, blen)
	for i := range datas {
		for j := range datas[i] {
			datas[i][j] = byte(i + j)
		}
	}
	parity := makes(g-d, blen)
	reedsolomon.Encode(para, datas[0], 0, parity)

	b.ReportAllocs()
	for b.Loop() {
		for i, data := range datas {
			reedsolomon.Encode(para, data, uint8(i), parity)
		}
	}
}

func Benchmark_Reconst(b *testing.B) {
	b.Run("large", func(b *testing.B) {
		benchReconst(b, reedsolomon.Para{Groupsize: 255, Datasize: 250}, 1400, []int{10, 50, 120})
	})
	b.Run("small", func(b *testing.B) {
		benchReconst(b, reedsolomon.Para{Groupsize: 8, Datasize: 4}, 1400, []int{1, 3})
	})
}
func benchReconst(b *testing.B, para reedsolomon.Para, blen int, lostIdx []int) {
	g, d := int(para.Groupsize), int(para.Datasize)
	datas := makes(d, blen)
	for i := range datas {
		for j := range datas[i] {
			datas[i][j] = byte(i + j)
		}
	}
	parity := makes(g-d, blen)
	for i := range datas {
		reedsolomon.Encode(para, datas[i], uint8(i), parity)
	}

	blocks := make([][]byte, 0, g)
	blocks = append(blocks, datas...)
	blocks = append(blocks, parity...)

	lost := make(map[int]bool, len(lostIdx))
	for _, i := range lostIdx {
		lost[i] = true
	}
	var rblocks [][]byte
	var ridx []uint8
	for i, blk := range blocks {
		if !lost[i] {
			rblocks = append(rblocks, blk)
			ridx = append(ridx, uint8(i))
		}
	}
	reconst := makes(len(lostIdx), blen)

	b.ReportAllocs()
	for b.Loop() {
		reedsolomon.Reconst(para, rblocks, ridx, reconst)
	}
}
