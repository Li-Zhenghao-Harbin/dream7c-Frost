// Package num 是全局唯一的数字出入口：解析、格式化、取整。
//
// 全项目用 decimal（十进制浮点）而不是 float64：
// 输入本来就是十进制字面量，只有十进制存法能让 0.1+0.2 精确等于 0.3，
// 也才能让 1e16+1 这种整数运算不丢位。
package num

import (
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"
)

// DivisionPrecision 是除法保留位数；显示时再按设置四舍五入。
// 40 位足够 15 位显示，也给行列式/求逆的多步消元留出余量。
const DivisionPrecision = 40

// MaxDisplayPlaces 是界面允许的最大小数位。
const MaxDisplayPlaces = 15

func init() {
	decimal.DivisionPrecision = DivisionPrecision
}

// Parse 解析一个十进制字面量。
func Parse(s string) (decimal.Decimal, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return decimal.Zero, fmt.Errorf("空值不是数字")
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, fmt.Errorf("%q 不是数字", s)
	}
	return d, nil
}

// Format 按小数位四舍五入（远离零），去掉尾随 0，不输出科学计数法。
func Format(d decimal.Decimal, places int) string {
	if places < 0 {
		places = 0
	}
	if places > MaxDisplayPlaces {
		places = MaxDisplayPlaces
	}
	q := d.Round(int32(places))
	if q.IsZero() {
		return "0"
	}
	return q.String()
}

// FormatFloat 是 sqrt/三角函数的唯一回程，NaN/Inf 显示为破折号而不是 panic。
func FormatFloat(f float64, places int) string {
	if math.IsNaN(f) {
		return "结果不是实数"
	}
	if math.IsInf(f, 0) {
		return "结果超出范围"
	}
	return Format(decimal.NewFromFloat(f), places)
}

// FromFloat 把无理运算结果转回 decimal，后续运算继续走十进制。
func FromFloat(f float64) decimal.Decimal {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return decimal.Zero
	}
	return decimal.NewFromFloat(f)
}

// IsInteger 判断是否为整数（3.0 算整数）。
func IsInteger(d decimal.Decimal) bool {
	return d.Equal(d.Truncate(0))
}

// Clamp 把 places 拉进合法区间。
func Clamp(places int) int {
	if places < 0 {
		return 0
	}
	if places > MaxDisplayPlaces {
		return MaxDisplayPlaces
	}
	return places
}
