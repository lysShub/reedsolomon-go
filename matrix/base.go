package matrix

import (
	"slices"

	"github.com/lysShub/reedsolomon-go/galois"
)

type matrix []byte // row-major matrix

func (m matrix) Row(rowi, cols int) []byte {
	return m[rowi*cols : (rowi+1)*cols]
}

// vandermonde create a vandermonde-matrix
func vandermonde(dst matrix, rows int) {
	cols := len(dst) / rows
	for rowi := 0; rowi < rows; rowi++ {
		row := dst.Row(rowi, cols)
		for coli := range row {
			row[coli] = galois.Pow(byte(rowi), byte(coli))
		}
	}
}

// sub extract sub-matrix from m
func sub(dst, m matrix, rows int, rmin, cmin, rmax, cmax int) {
	cols := len(m) / rows
	w := cmax - cmin
	for ri := rmin; ri < rmax; ri++ {
		copy(dst.Row(ri-rmin, w), m.Row(ri, cols)[cmin:cmax])
	}
}

func mul(dst, l matrix, lrows int, r matrix, rrows int) {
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

func mulColSum(m matrix, rows int, s []byte, c int) (sum byte) {
	mCols := len(m) / rows
	for j, e := range s {
		v := galois.Mul(e, m.Row(j, mCols)[c])
		sum = galois.Add(sum, v)
	}
	return sum
}

func swapRow(m matrix, rows int, r1, r2 int) {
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

func delRows(m matrix, rows int, idxs ...int) int {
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
// dst and m are n*n; work must hold at least 2*n*n bytes.
func invert(dst, work, m matrix, n int) {
	a := work[:n*n]
	copy(a, m[:n*n])

	b := work[n*n : 2*n*n]
	clear(b)
	var rows [255][]byte
	for i := range n {
		r := b.Row(i, n)
		r[i] = 1
		rows[i] = r
	}

	eliminate(a, rows[:n], n)

	for r := 0; r < n; r++ {
		copy(dst.Row(r, n), rows[r])
	}
}

func eliminate(a matrix, b [][]byte, bcols int) {
	const small = 32

	rows := len(b)
	switch {
	case rows <= small && bcols <= small:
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
				b[r], b[p] = b[p], b[r]
			}
			arow := a.Row(r, rows)
			brow := b[r]
			if q := galois.Div(1, arow[r]); q != 1 {
				for c := r; c < rows; c++ {
					arow[c] = galois.Mul(arow[c], q)
				}
				for c := 0; c < bcols; c++ {
					brow[c] = galois.Mul(brow[c], q)
				}
			}
			for r2 := 0; r2 < rows; r2++ {
				if r2 == r {
					continue
				}
				ar2 := a.Row(r2, rows)
				if f := ar2[r]; f != 0 {
					for c := r; c < rows; c++ {
						ar2[c] ^= galois.Mul(f, arow[c])
					}
					br2 := b[r2]
					for c := 0; c < bcols; c++ {
						br2[c] ^= galois.Mul(f, brow[c])
					}
				}
			}
		}

	case rows <= small:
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
				b[r], b[p] = b[p], b[r]
			}
			arow := a.Row(r, rows)
			brow := b[r]
			if q := galois.Div(1, arow[r]); q != 1 {
				for c := r; c < rows; c++ {
					arow[c] = galois.Mul(arow[c], q)
				}
				galois.MulVect(q, brow[:bcols], brow[:bcols])
			}
			for r2 := 0; r2 < rows; r2++ {
				if r2 == r {
					continue
				}
				ar2 := a.Row(r2, rows)
				if f := ar2[r]; f != 0 {
					for c := r; c < rows; c++ {
						ar2[c] ^= galois.Mul(f, arow[c])
					}
					galois.MulXorVect(f, brow[:bcols], b[r2][:bcols])
				}
			}
		}

	case bcols <= small:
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
				b[r], b[p] = b[p], b[r]
			}
			arow := a.Row(r, rows)
			brow := b[r]
			if q := galois.Div(1, arow[r]); q != 1 {
				galois.MulVect(q, arow[r:], arow[r:])
				for c := 0; c < bcols; c++ {
					brow[c] = galois.Mul(brow[c], q)
				}
			}
			for r2 := 0; r2 < rows; r2++ {
				if r2 == r {
					continue
				}
				ar2 := a.Row(r2, rows)
				if f := ar2[r]; f != 0 {
					galois.MulXorVect(f, arow[r:], ar2[r:])
					br2 := b[r2]
					for c := 0; c < bcols; c++ {
						br2[c] ^= galois.Mul(f, brow[c])
					}
				}
			}
		}

	default:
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
				b[r], b[p] = b[p], b[r]
			}
			arow := a.Row(r, rows)
			brow := b[r]
			if q := galois.Div(1, arow[r]); q != 1 {
				galois.MulVect(q, arow[r:], arow[r:])
				galois.MulVect(q, brow[:bcols], brow[:bcols])
			}
			for r2 := 0; r2 < rows; r2++ {
				if r2 == r {
					continue
				}
				ar2 := a.Row(r2, rows)
				if f := ar2[r]; f != 0 {
					galois.MulXorVect(f, arow[r:], ar2[r:])
					galois.MulXorVect(f, brow[:bcols], b[r2][:bcols])
				}
			}
		}
	}
}

// Eliminate solves a*x = b over GF(2^8), in place.
//
//	a: is a rows×rows matrix and is reduced to identity.
//	b: is rows row-slices of length >= bcols; on return b[u] is the solution
//	   for variable u (rows may be permuted by pivoting).
func Eliminate(a matrix, b [][]byte, bcols int) { eliminate(a, b, bcols) }
