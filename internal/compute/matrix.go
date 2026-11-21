package compute

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"frost/internal/dataset"
)

// pivotEpsilon 是消元时判定「主元为 0」的阈值。
// decimal 本身精确，这个阈值只用来挡住输入里的近零噪声。
var pivotEpsilon = decimal.RequireFromString("1e-18")

// MatrixAdd 矩阵加法，要求同型。
func MatrixAdd(a, b dataset.Matrix) (dataset.Matrix, error) {
	if a.Rows != b.Rows || a.Cols != b.Cols {
		return dataset.Matrix{}, fmt.Errorf("两个矩阵尺寸不同（%d×%d 与 %d×%d）", a.Rows, a.Cols, b.Rows, b.Cols)
	}
	out := dataset.NewMatrix(a.Rows, a.Cols)
	for i := range out.Data {
		out.Data[i] = a.Data[i].Add(b.Data[i])
	}
	return out, nil
}

// MatrixMul 矩阵乘法，要求左矩阵列数等于右矩阵行数。
func MatrixMul(a, b dataset.Matrix) (dataset.Matrix, error) {
	if a.Cols != b.Rows {
		return dataset.Matrix{}, fmt.Errorf("无法相乘：左矩阵 %d×%d，右矩阵 %d×%d", a.Rows, a.Cols, b.Rows, b.Cols)
	}
	out := dataset.NewMatrix(a.Rows, b.Cols)
	for i := 0; i < a.Rows; i++ {
		for k := 0; k < a.Cols; k++ {
			av := a.At(i, k)
			if av.IsZero() {
				continue
			}
			for j := 0; j < b.Cols; j++ {
				out.Set(i, j, out.At(i, j).Add(av.Mul(b.At(k, j))))
			}
		}
	}
	return out, nil
}

// MatrixScalar 数乘矩阵。
func MatrixScalar(k decimal.Decimal, m dataset.Matrix) dataset.Matrix {
	out := dataset.NewMatrix(m.Rows, m.Cols)
	for i := range out.Data {
		out.Data[i] = m.Data[i].Mul(k)
	}
	return out
}

// MatrixTranspose 转置。
func MatrixTranspose(m dataset.Matrix) dataset.Matrix {
	out := dataset.NewMatrix(m.Cols, m.Rows)
	for i := 0; i < m.Rows; i++ {
		for j := 0; j < m.Cols; j++ {
			out.Set(j, i, m.At(i, j))
		}
	}
	return out
}

// MatrixTrace 迹：主对角线之和，非方阵取 min(行,列)。
func MatrixTrace(m dataset.Matrix) (decimal.Decimal, error) {
	if m.Rows == 0 || m.Cols == 0 {
		return decimal.Zero, ErrEmptyData
	}
	sum := decimal.Zero
	n := m.Rows
	if m.Cols < n {
		n = m.Cols
	}
	for i := 0; i < n; i++ {
		sum = sum.Add(m.At(i, i))
	}
	return sum, nil
}

// MatrixSquare 矩阵平方，要求方阵。
func MatrixSquare(m dataset.Matrix) (dataset.Matrix, error) {
	if m.Rows != m.Cols {
		return dataset.Matrix{}, errors.New("矩阵平方要求行数与列数相等")
	}
	return MatrixMul(m, m)
}

// MatrixRank 矩阵的秩（列主元消元）。
func MatrixRank(m dataset.Matrix) (int, error) {
	if m.Rows == 0 || m.Cols == 0 {
		return 0, ErrEmptyData
	}
	work := m.Clone()
	rank := 0
	for col := 0; col < m.Cols && rank < m.Rows; col++ {
		pivot, best := -1, decimal.Zero
		for r := rank; r < m.Rows; r++ {
			v := work.At(r, col).Abs()
			if v.GreaterThan(best) {
				best, pivot = v, r
			}
		}
		if pivot < 0 || best.LessThan(pivotEpsilon) {
			continue
		}
		if pivot != rank {
			swapRows(&work, pivot, rank)
		}
		pivotValue := work.At(rank, col)
		for r := rank + 1; r < m.Rows; r++ {
			factor := work.At(r, col).Div(pivotValue)
			if factor.IsZero() {
				continue
			}
			for c := col; c < m.Cols; c++ {
				work.Set(r, c, work.At(r, c).Sub(work.At(rank, c).Mul(factor)))
			}
		}
		rank++
	}
	return rank, nil
}

// MatrixDeterminant 行列式，要求方阵。
// 用 Bareiss 无分数消元：整数矩阵全程只做精确除法，结果不会有浮点尾巴。
func MatrixDeterminant(m dataset.Matrix) (decimal.Decimal, error) {
	if m.Rows != m.Cols {
		return decimal.Zero, errors.New("行列式要求行数与列数相等")
	}
	n := m.Rows
	if n == 0 {
		return decimal.Zero, ErrEmptyData
	}
	if n == 1 {
		return m.At(0, 0), nil
	}

	work := m.Clone()
	sign := decimal.NewFromInt(1)
	previous := decimal.NewFromInt(1)

	for k := 0; k < n-1; k++ {
		if work.At(k, k).IsZero() {
			pivot := -1
			for r := k + 1; r < n; r++ {
				if !work.At(r, k).IsZero() {
					pivot = r
					break
				}
			}
			if pivot < 0 {
				return decimal.Zero, nil
			}
			swapRows(&work, pivot, k)
			sign = sign.Neg()
		}
		pivotValue := work.At(k, k)
		for i := k + 1; i < n; i++ {
			for j := k + 1; j < n; j++ {
				numerator := work.At(i, j).Mul(pivotValue).Sub(work.At(i, k).Mul(work.At(k, j)))
				work.Set(i, j, numerator.Div(previous))
			}
		}
		previous = pivotValue
	}
	return sign.Mul(work.At(n-1, n-1)), nil
}

// MatrixInverse 逆矩阵（高斯-约当消元），要求方阵且行列式非零。
func MatrixInverse(m dataset.Matrix) (dataset.Matrix, error) {
	if m.Rows != m.Cols {
		return dataset.Matrix{}, errors.New("求逆要求行数与列数相等")
	}
	n := m.Rows
	if n == 0 {
		return dataset.Matrix{}, ErrEmptyData
	}

	work := dataset.Matrix{Rows: n, Cols: n * 2, Data: make([]decimal.Decimal, n*n*2)}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			work.Set(i, j, m.At(i, j))
		}
		work.Set(i, n+i, decimal.NewFromInt(1))
	}

	for col := 0; col < n; col++ {
		pivot, best := -1, decimal.Zero
		for r := col; r < n; r++ {
			v := work.At(r, col).Abs()
			if v.GreaterThan(best) {
				best, pivot = v, r
			}
		}
		if pivot < 0 || best.LessThan(pivotEpsilon) {
			return dataset.Matrix{}, errors.New("矩阵不可逆：行列式为 0")
		}
		if pivot != col {
			swapRows(&work, pivot, col)
		}
		pivotValue := work.At(col, col)
		for c := 0; c < n*2; c++ {
			work.Set(col, c, work.At(col, c).Div(pivotValue))
		}
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			factor := work.At(r, col)
			if factor.IsZero() {
				continue
			}
			for c := 0; c < n*2; c++ {
				work.Set(r, c, work.At(r, c).Sub(work.At(col, c).Mul(factor)))
			}
		}
	}

	out := dataset.NewMatrix(n, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			out.Set(i, j, work.At(i, n+j))
		}
	}
	return out, nil
}

func swapRows(m *dataset.Matrix, a, b int) {
	if a == b {
		return
	}
	for c := 0; c < m.Cols; c++ {
		va, vb := m.At(a, c), m.At(b, c)
		m.Set(a, c, vb)
		m.Set(b, c, va)
	}
}
