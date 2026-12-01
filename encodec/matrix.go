package encodec

import (
	"slices"

	"github.com/lysShub/reedsolomon-go/galois"
)

type Matrix []byte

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

// invert calculate m's invert-matrix
func invert(dst, work, m Matrix, n int) {
	for r := 0; r < n; r++ {
		wr := work.Row(r, 2*n)
		copy(wr, m.Row(r, n))
		clear(wr[n:])
		wr[n+r] = 1
	}
	gaussianElimination(work, n)
	for r := 0; r < n; r++ {
		copy(dst.Row(r, n), work.Row(r, 2*n)[n:])
	}
}

func gaussianElimination(m Matrix, rows int) {
	cols := len(m) / rows
	for r := 0; r < rows; r++ {
		row := m.Row(r, cols)
		if row[r] == 0 {
			for r2 := r + 1; r2 < rows; r2++ {
				if m[r2*cols+r] != 0 {
					swapRow(m, rows, r, r2)
					row = m.Row(r, cols)
					break
				}
			}
		}
		if row[r] == 0 {
			panic("")
		}

		if row[r] != 1 {
			q := galois.Div(1, row[r])
			galois.MulVect(q, row[r:], row[r:])
		}
		for r2 := r + 1; r2 < rows; r2++ {
			row2 := m.Row(r2, cols)
			q := row2[r]
			if q != 0 {
				galois.MulXorVect(q, row[r:], row2[r:])
			}
		}
	}

	for r := 0; r < rows; r++ {
		row := m.Row(r, cols)
		for r2 := 0; r2 < r; r2++ {
			row2 := m.Row(r2, cols)
			q := row2[r]
			if q != 0 {
				galois.MulXorVect(q, row[r:], row2[r:])
			}
		}
	}
}

// Eliminate solves a*x = b over GF(2^8), in place.
// a is a rows×rows row-major matrix (stride rows) and is reduced to identity.
// b holds rows row-slices of equal length; on return b[u] holds the solution
// for variable u.
func Eliminate(a Matrix, b [][]byte) {
	rows := len(b)
	bcols := len(b[0])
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
		if q := galois.Div(1, arow[r]); q != 1 {
			galois.MulVect(q, arow[r:], arow[r:])
			galois.MulVect(q, b[r][:bcols], b[r][:bcols])
		}
		for r2 := 0; r2 < rows; r2++ {
			if r2 == r {
				continue
			}
			ar2 := a.Row(r2, rows)
			if f := ar2[r]; f != 0 {
				galois.MulXorVect(f, arow[r:], ar2[r:])
				galois.MulXorVect(f, b[r][:bcols], b[r2][:bcols])
			}
		}
	}
}
