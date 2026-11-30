// Small dense symmetric eigensolver and matrix helpers for survey covariance,
// observability analysis, and damped Gauss-Newton updates.

package survey

import (
	"cmp"
	"math"
	"slices"
)

// jacobiEigenSym computes all eigenvalues and orthonormal eigenvectors of an
// n×n real symmetric matrix a using cyclic Jacobi rotations:
//
//	a = V · diag(vals) · Vᵀ
//
// Eigenvalues are returned sorted descending; vecs[i][k] is component i of
// eigenvector k corresponding to vals[k]. The input slice is not mutated.
func jacobiEigenSym(a [][]float64) (vals []float64, vecs [][]float64) {
	n := len(a)
	if n == 0 {
		return nil, nil
	}
	d := make([][]float64, n)
	v := make([][]float64, n)
	for i := range n {
		d[i] = make([]float64, n)
		copy(d[i], a[i])
		v[i] = make([]float64, n)
		v[i][i] = 1.0
	}

	const maxSweeps = 80
	for range maxSweeps {
		maxOff := 0.0
		for p := range n {
			for q := p + 1; q < n; q++ {
				if abs := math.Abs(d[p][q]); abs > maxOff {
					maxOff = abs
				}
			}
		}
		if maxOff < 1e-14 {
			break
		}

		for p := range n {
			for q := p + 1; q < n; q++ {
				apq := d[p][q]
				if math.Abs(apq) < 1e-15 {
					continue
				}
				app := d[p][p]
				aqq := d[q][q]
				tau := (aqq - app) / (2.0 * apq)
				var t float64
				if tau >= 0 {
					t = 1.0 / (tau + math.Hypot(1.0, tau))
				} else {
					t = -1.0 / (-tau + math.Hypot(1.0, tau))
				}
				c := 1.0 / math.Hypot(1.0, t)
				s := t * c

				d[p][p] = app - t*apq
				d[q][q] = aqq + t*apq
				d[p][q] = 0.0
				d[q][p] = 0.0

				for r := range n {
					if r == p || r == q {
						continue
					}
					drp := d[r][p]
					drq := d[r][q]
					d[r][p] = c*drp - s*drq
					d[p][r] = d[r][p]
					d[r][q] = s*drp + c*drq
					d[q][r] = d[r][q]
				}
				for r := range n {
					vrp := v[r][p]
					vrq := v[r][q]
					v[r][p] = c*vrp - s*vrq
					v[r][q] = s*vrp + c*vrq
				}
			}
		}
	}

	order := make([]int, n)
	for i := range n {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		return cmp.Compare(d[j][j], d[i][i])
	})

	vals = make([]float64, n)
	vecs = make([][]float64, n)
	for i := range n {
		vecs[i] = make([]float64, n)
	}
	for k, orig := range order {
		vals[k] = d[orig][orig]
		for i := range n {
			vecs[i][k] = v[i][orig]
		}
	}
	return vals, vecs
}

// normalMatrix computes Jᵀ · diag(weights) · J (n×n symmetric). If weights is
// nil, unit weights are used.
func normalMatrix(jac [][]float64, weights []float64, n int) [][]float64 {
	ata := make([][]float64, n)
	for i := range n {
		ata[i] = make([]float64, n)
	}
	for rowIdx, row := range jac {
		w := 1.0
		if weights != nil {
			w = weights[rowIdx]
		}
		if w == 0 {
			continue
		}
		for i := range n {
			wi := w * row[i]
			if wi == 0 {
				continue
			}
			for j := i; j < n; j++ {
				ata[i][j] += wi * row[j]
			}
		}
	}
	for i := range n {
		for j := range i {
			ata[i][j] = ata[j][i]
		}
	}
	return ata
}

// solveSymPosDef solves (A + lambda·D) · dx = rhs for symmetric positive
// semi-definite A using its eigendecomposition, clamping tiny eigenvalues for
// numerical safety during damped iterations.
func solveDampedNormal(ata [][]float64, rhs []float64, lambda float64) []float64 {
	n := len(rhs)
	damped := make([][]float64, n)
	for i := range n {
		damped[i] = make([]float64, n)
		copy(damped[i], ata[i])
		scale := damped[i][i]
		if scale < 1.0 {
			scale = 1.0
		}
		damped[i][i] += lambda * scale
	}
	vals, vecs := jacobiEigenSym(damped)
	out := make([]float64, n)
	for k, ev := range vals {
		if ev <= 1e-15 {
			continue
		}
		proj := 0.0
		for i := range n {
			proj += vecs[i][k] * rhs[i]
		}
		coeff := proj / ev
		for i := range n {
			out[i] += coeff * vecs[i][k]
		}
	}
	return out
}

// invertFromEigen forms V · diag(1/vals) · Vᵀ assuming all vals > 0.
func invertFromEigen(vals []float64, vecs [][]float64) [][]float64 {
	n := len(vals)
	inv := make([][]float64, n)
	for i := range n {
		inv[i] = make([]float64, n)
	}
	for k, ev := range vals {
		invEv := 1.0 / ev
		for i := range n {
			vi := vecs[i][k] * invEv
			for j := i; j < n; j++ {
				inv[i][j] += vi * vecs[j][k]
			}
		}
	}
	for i := range n {
		for j := range i {
			inv[i][j] = inv[j][i]
		}
	}
	return inv
}

func quadForm(mat [][]float64, vec []float64) float64 {
	sum := 0.0
	for i, vi := range vec {
		if vi == 0 {
			continue
		}
		rowSum := 0.0
		for j, vj := range vec {
			rowSum += mat[i][j] * vj
		}
		sum += vi * rowSum
	}
	return sum
}
