package encodec

import (
	"slices"

	"github.com/lysShub/reedsolomon-go/galois"
)

type Matrix []byte // row-major matrix

func (m Matrix) Row(rowi, cols int) []byte {
	return m[rowi*cols : (rowi+1)*cols]
}

// vandermonde create a vandermonde-matrix
func vandermonde(dst Matrix, rows int) {
	cols := len(dst) / rows
	for rowi := 0; rowi < rows; rowi++ {
		row := dst.Row(rowi, cols)
		for coli := range row {
			row[coli] = galois.Pow(byte(rowi), byte(coli))
		}
	}
}

// sub extract sub-matrix from m
func sub(dst, m Matrix, rows int, rmin, cmin, rmax, cmax int) {
	cols := len(m) / rows
	w := cmax - cmin
	for ri := rmin; ri < rmax; ri++ {
		copy(dst.Row(ri-rmin, w), m.Row(ri, cols)[cmin:cmax])
	}
}

func mul(dst, l Matrix, lrows int, r Matrix, rrows int) {
	lcols := len(l) / lrows
	rcols := len(r) / rrows
	for i := 0; i < lrows; i++ {
		row := dst.Row(i, rcols)
		lrow := l.Row(i, lcols)
		for j := 0; j < rcols; j++ {
			row[j] = mulColSum(r, rrows, lrow, j)
		}
	}
}

func mulColSum(m Matrix, rows int, s []byte, c int) (sum byte) {
	mCols := len(m) / rows
	for j, e := range s {
		v := galois.Mul(e, m.Row(j, mCols)[c])
		sum = galois.Add(sum, v)
	}
	return sum
}

func swapRow(m Matrix, rows int, r1, r2 int) {
	if r1 == r2 {
		return
	}
	cols := len(m) / rows
	a := m.Row(r1, cols)
	b := m.Row(r2, cols)
	for i := range a {
		a[i], b[i] = b[i], a[i]
	}
}

func delRows(m Matrix, rows int, idxs ...int) int {
	if len(idxs) == 0 {
		return rows
	}
	cols := len(m) / rows
	w := 0
	for r := 0; r < rows; r++ {
		if slices.Contains(idxs, r) {
			continue
		}
		if w != r {
			copy(m.Row(w, cols), m.Row(r, cols))
		}
		w++
	}
	return w
}

// invert calculate m's invert-matrix into dst.
// dst and m are n*n; work must hold at least n*n bytes.
func invert(dst, work, m Matrix, n int) {
	a := work[:n*n]
	copy(a, m[:n*n])

	clear(dst[:n*n])
	for r := 0; r < n; r++ {
		dst[r*n+r] = 1
	}

	eliminate(a, dst[:n*n], n)
}
func eliminate(a, b Matrix, rows int) {
	bcols := len(b) / rows
	for r := 0; r < rows; r++ {
		p := r
		for p < rows && a.Row(p, rows)[r] == 0 {
			p++
		}
		if p == rows {
			panic("singular matrix")
		}
		if p != r {
			swapRow(a, rows, r, p)
			swapRow(b, rows, r, p)
		}
		arow := a.Row(r, rows)
		brow := b.Row(r, bcols)
		if q := galois.Div(1, arow[r]); q != 1 {
			galois.MulVectGo(q, arow[r:], arow[r:])
			galois.MulVect(q, brow, brow)
		}
		for r2 := 0; r2 < rows; r2++ {
			if r2 == r {
				continue
			}
			ar2 := a.Row(r2, rows)
			if f := ar2[r]; f != 0 {
				galois.MulXorVectGo(f, arow[r:], ar2[r:])
				galois.MulXorVect(f, brow, b.Row(r2, bcols))
			}
		}
	}
}

// Eliminate solves a*x = b over GF(2^8), in place.
//
//	a: is a rows×rows matrix and is reduced to identity.
//	b: is rows×bcols (bcols = len(b)/rows); on return b holds x.
func Eliminate(a, b Matrix, rows int) { eliminate(a, b, rows) }
