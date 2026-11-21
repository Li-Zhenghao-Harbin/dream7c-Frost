package compute

import (
	"errors"
	"math/rand/v2"
	"sort"

	"github.com/shopspring/decimal"
)

// SortNumbers 升序或降序。
func SortNumbers(v []decimal.Decimal, descend bool) []decimal.Decimal {
	out := append([]decimal.Decimal(nil), v...)
	sort.Slice(out, func(i, j int) bool {
		if descend {
			return out[i].GreaterThan(out[j])
		}
		return out[i].LessThan(out[j])
	})
	return out
}

// ReverseNumbers 逆序。
func ReverseNumbers(v []decimal.Decimal) []decimal.Decimal {
	out := make([]decimal.Decimal, len(v))
	for i, d := range v {
		out[len(v)-1-i] = d
	}
	return out
}

// DistinctNumbers 删除重复，保留首次出现的顺序。
func DistinctNumbers(v []decimal.Decimal) []decimal.Decimal {
	seen := make(map[string]struct{}, len(v))
	out := make([]decimal.Decimal, 0, len(v))
	for _, d := range v {
		key := d.String()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, d)
	}
	return out
}

// ShuffleStrings 全排列洗牌。
func ShuffleStrings(v []string) []string {
	out := append([]string(nil), v...)
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// SampleStrings 随机抽样；repeat 为 false 时不放回。
func SampleStrings(v []string, size int, repeat bool) ([]string, error) {
	if len(v) == 0 {
		return nil, ErrEmptyData
	}
	if size <= 0 {
		return nil, errors.New("抽取数量必须大于 0")
	}
	if repeat {
		out := make([]string, size)
		for i := range out {
			out[i] = v[rand.IntN(len(v))]
		}
		return out, nil
	}
	if size > len(v) {
		return nil, errors.New("不放回抽样时，抽取数量不能超过样本容量")
	}
	// 部分 Fisher–Yates：只洗前 size 个位置。
	index := make([]int, len(v))
	for i := range index {
		index[i] = i
	}
	for i := 0; i < size; i++ {
		j := i + rand.IntN(len(index)-i)
		index[i], index[j] = index[j], index[i]
	}
	out := make([]string, size)
	for i := 0; i < size; i++ {
		out[i] = v[index[i]]
	}
	return out, nil
}
