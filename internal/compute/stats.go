package compute

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/shopspring/decimal"
)

// ErrEmptyData 是所有聚合函数对空数据的统一回应。
var ErrEmptyData = errors.New("没有可用的数据")

func requireData(v []decimal.Decimal) error {
	if len(v) == 0 {
		return ErrEmptyData
	}
	return nil
}

// Sum 求和。
func Sum(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	sum := decimal.Zero
	for _, d := range v {
		sum = sum.Add(d)
	}
	return sum, nil
}

// Max 最大值。
func Max(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	best := v[0]
	for _, d := range v[1:] {
		if d.GreaterThan(best) {
			best = d
		}
	}
	return best, nil
}

// Min 最小值。
func Min(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	best := v[0]
	for _, d := range v[1:] {
		if d.LessThan(best) {
			best = d
		}
	}
	return best, nil
}

// Range 极差。
func Range(v []decimal.Decimal) (decimal.Decimal, error) {
	hi, err := Max(v)
	if err != nil {
		return decimal.Zero, err
	}
	lo, err := Min(v)
	if err != nil {
		return decimal.Zero, err
	}
	return hi.Sub(lo), nil
}

// Mean 算术平均。
func Mean(v []decimal.Decimal) (decimal.Decimal, error) {
	sum, err := Sum(v)
	if err != nil {
		return decimal.Zero, err
	}
	return sum.Div(decimal.NewFromInt(int64(len(v)))), nil
}

// Median 中位值（偶数个取中间两个的均值）。
func Median(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	sorted := append([]decimal.Decimal(nil), v...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].LessThan(sorted[j]) })
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2], nil
	}
	return sorted[n/2-1].Add(sorted[n/2]).Div(decimal.NewFromInt(2)), nil
}

// Mode 众数：返回所有出现次数最多的值，以及该次数。
// 全部只出现一次时返回 (nil, 1)，由上层提示「没有众数」。
func Mode(v []decimal.Decimal) ([]decimal.Decimal, int, error) {
	if err := requireData(v); err != nil {
		return nil, 0, err
	}
	counts := make(map[string]int, len(v))
	order := make([]decimal.Decimal, 0, len(v))
	byKey := make(map[string]decimal.Decimal, len(v))
	for _, d := range v {
		key := d.String()
		if _, seen := counts[key]; !seen {
			order = append(order, d)
			byKey[key] = d
		}
		counts[key]++
	}

	best := 0
	for _, n := range counts {
		if n > best {
			best = n
		}
	}
	if best <= 1 {
		return nil, 1, nil
	}

	out := make([]decimal.Decimal, 0, 4)
	for _, d := range order {
		if counts[d.String()] == best {
			out = append(out, byKey[d.String()])
		}
	}
	return out, best, nil
}

// GeometricMean 几何平均值，要求全部为正。
func GeometricMean(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	logSum := 0.0
	for _, d := range v {
		if !d.IsPositive() {
			return decimal.Zero, errors.New("存在非正数，无法计算几何平均值")
		}
		f, _ := d.Float64()
		logSum += math.Log(f)
	}
	return decimal.NewFromFloat(math.Exp(logSum / float64(len(v)))), nil
}

// HarmonicMean 调和平均值，要求全部非零。
func HarmonicMean(v []decimal.Decimal) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	inv := decimal.Zero
	for i, d := range v {
		if d.IsZero() {
			return decimal.Zero, fmt.Errorf("第 %d 项为 0，无法计算调和平均值", i+1)
		}
		inv = inv.Add(decimal.NewFromInt(1).Div(d))
	}
	return decimal.NewFromInt(int64(len(v))).Div(inv), nil
}

// Variance 方差；sample 为 true 时分母取 n-1。
func Variance(v []decimal.Decimal, sample bool) (decimal.Decimal, error) {
	if err := requireData(v); err != nil {
		return decimal.Zero, err
	}
	n := len(v)
	if sample && n < 2 {
		return decimal.Zero, errors.New("样本方差至少需要 2 项")
	}
	mean, err := Mean(v)
	if err != nil {
		return decimal.Zero, err
	}
	total := decimal.Zero
	for _, d := range v {
		diff := d.Sub(mean)
		total = total.Add(diff.Mul(diff))
	}
	divisor := int64(n)
	if sample {
		divisor = int64(n - 1)
	}
	return total.Div(decimal.NewFromInt(divisor)), nil
}

// StdDev 标准差，方差开方这一步落回 float64。
func StdDev(v []decimal.Decimal, sample bool) (decimal.Decimal, error) {
	variance, err := Variance(v, sample)
	if err != nil {
		return decimal.Zero, err
	}
	f, _ := variance.Float64()
	return decimal.NewFromFloat(math.Sqrt(f)), nil
}

// CoefficientOfVariation 离散系数 = 总体标准差 / 平均值。
func CoefficientOfVariation(v []decimal.Decimal) (decimal.Decimal, error) {
	mean, err := Mean(v)
	if err != nil {
		return decimal.Zero, err
	}
	if mean.IsZero() {
		return decimal.Zero, errors.New("平均值为 0，离散系数无定义")
	}
	sd, err := StdDev(v, false)
	if err != nil {
		return decimal.Zero, err
	}
	return sd.Div(mean), nil
}
