// reedsolomon encode/reconst
package reedsolomon

import (
	"slices"

	"github.com/lysShub/debug-go"
	"github.com/lysShub/reedsolomon-go/encodec"
	"github.com/lysShub/reedsolomon-go/galois"
)

type Para struct {
	Groupsize uint8 // total blocks in a group, = data + parity
	Datasize  uint8 // data  blocks in a group
}

func (p Para) Paritysize() uint8 { return p.Groupsize - p.Datasize }
func (p Para) Valid() bool {
	return p.Groupsize > 0 && p.Datasize > 0 && p.Groupsize >= p.Datasize
}

// Encode encoding the idx-th data-block, idx must be 0 on first call.
//
//	para  : reed-solomon encodec parameter
//	data  : idx-th data-block in the group
//	idx   : position of this data-block in the group
//	parity: parity blocks, require len(parity) >= para.Paritysize and
//	        len(parity[i]) >= len(data), not require be zero.
func Encode(para Para, data []byte, idx uint8, parity [][]byte) {
	if debug.Debug() {
		debug.Less(idx, para.Datasize)
		debug.GreaterOrEqual(len(parity), int(para.Paritysize()))
		debug.GreaterOrEqual(slices.Min(lens(parity[:para.Paritysize()])), len(data))
	}
	parity = parity[:para.Paritysize()]

	matrix := Cache.matrix(para)
	for i, p := range parity {
		// row: i  col: idx
		c := matrix[int(i)*int(para.Datasize)+int(idx)]

		if idx == 0 {
			galois.MulVect(c, data, p)
			clear(p[len(data):])
		} else {
			galois.MulXorVect(c, data, p)
		}
	}
}

// Reconst reconstruct lost data-blocks.
//
//	para   : reed-solomon encodec parameter
//	blocks : received blocks, data and parity block, require are in-ordered
//	indexs : index of each block
//	reconst: reconstructed data-blocks, require len(reconst) >= para.Datasize-len(datablocks) and
//	         len(reconst[i]) >= len(blocks[j]), not require be zero.
func Reconst(para Para, blocks [][]byte, indexs []uint8, reconst [][]byte) int {
	if para.Groupsize == para.Datasize {
		return 0 // no rs encoding
	}
	if len(blocks) < int(para.Datasize) {
		return 0 // too many blocks lost
	}
	if debug.Debug() {
		debug.Equal(len(blocks), len(indexs))
		debug.Equal(len(indexs), len(slices.Compact(indexs)))
		debug.Less(slices.Max(indexs), para.Groupsize)
		debug.True(slices.IsSorted(indexs))
	}
	blocks = blocks[:para.Datasize]
	indexs = indexs[:para.Datasize]

	var (
		d             = int(para.Datasize)
		pidx, missing = lossDatablocks(para, indexs)
		m             = len(missing)               //
		n             = len(blocks[len(blocks)-1]) // parity 块长度 = 最大数据块长度，直接取，无需遍历。
	)
	if m == 0 {
		return 0 // no lost data block
	}
	if debug.Debug() {
		debug.GreaterOrEqual(len(reconst), m)
		debug.GreaterOrEqual(slices.Min(lens(reconst)), n)
	}
	reconst = reconst[:m]

	// matrix 编解码矩阵, paritysize 行 datasize 列
	var matrix = Cache.matrix(para)

	// 残差写进 reconst：reconst[i] = parity_t - Σ已知数据贡献
	for i := 0; i < m; i++ {
		r := reconst[i][:n]
		copy(r, blocks[pidx+i])

		row := (int(indexs[pidx+i]) - d) * d
		for j := 0; j < pidx; j++ {
			galois.MulXorVect(matrix[row+int(indexs[j])], blocks[j], r)
		}
	}

	// A 是 m×m 小矩阵：A[i][j] = 第 i 条 parity 方程里第 j 个缺失数据块的系数。
	var a []byte
	if an := m * m; an <= 512 {
		var buf [512]byte
		a = buf[:an]
	} else {
		buf := encodec.Pooler.Get(an)
		a = buf[:an]
		defer encodec.Pooler.Put(buf)
	}
	for i := 0; i < m; i++ {
		var row = (int(indexs[pidx+i]) - d) * d
		for j := 0; j < m; j++ {
			a[i*m+j] = matrix[row+missing[j]]
		}
	}

	// 用 A 与 reconst 里的残差原地解 A·X = 残差：消元后 A=I，reconst 即 X。
	encodec.Eliminate(a, reconst, n)
	return m
}

func lens(s [][]byte) (lens []int) {
	for _, e := range s {
		lens = append(lens, len(e))
	}
	return lens
}

// lossDatablocks
// pidx   : indexs 中首个 parityblock 的位置（= 收到的datablock数）
// missing: 丢失的 datablock 索引
func lossDatablocks(p Para, indexs []uint8) (pidx int, missing []int) {
	for i := 0; i < int(p.Datasize); i++ {
		if pidx < len(indexs) && int(indexs[pidx]) == i {
			pidx++
		} else {
			missing = append(missing, i)
		}
	}
	return
}
