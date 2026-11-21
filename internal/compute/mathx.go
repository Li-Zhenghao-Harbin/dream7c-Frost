package compute

import (
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/shopspring/decimal"

	"frost/internal/num"
)

// Map 对每一项施加同一个函数。
func Map(v []decimal.Decimal, fn func(decimal.Decimal) decimal.Decimal) []decimal.Decimal {
	out := make([]decimal.Decimal, len(v))
	for i, d := range v {
		out[i] = fn(d)
	}
	return out
}

// Abs 绝对值。
func Abs(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal { return d.Abs() })
}

// Neg 相反数。
func Neg(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal { return d.Neg() })
}

// Ceil 向上取整。
func Ceil(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal { return d.Ceil() })
}

// Floor 向下取整。
func Floor(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal { return d.Floor() })
}

// Round 四舍五入到整数。
func Round(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal { return d.Round(0) })
}

// Sin 正弦（角度制）。
func Sin(v []decimal.Decimal) []decimal.Decimal { return trig(v, math.Sin) }

// Cos 余弦（角度制）。
func Cos(v []decimal.Decimal) []decimal.Decimal { return trig(v, math.Cos) }

// Tan 正切（角度制）。
func Tan(v []decimal.Decimal) []decimal.Decimal { return trig(v, math.Tan) }

func trig(v []decimal.Decimal, fn func(float64) float64) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal {
		f, _ := d.Float64()
		return num.FromFloat(fn(f * math.Pi / 180))
	})
}

// Sqrt 平方根；负数给出 NaN，由格式化层显示为「结果不是实数」。
func Sqrt(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal {
		f, _ := d.Float64()
		return num.FromFloat(math.Sqrt(f))
	})
}

// Exp e 的幂。
func Exp(v []decimal.Decimal) []decimal.Decimal {
	return Map(v, func(d decimal.Decimal) decimal.Decimal {
		f, _ := d.Float64()
		return num.FromFloat(math.Exp(f))
	})
}

// Factorial 阶乘；上限 1000 防止误操作把界面卡死。
func Factorial(n int64) (decimal.Decimal, error) {
	if n < 0 {
		return decimal.Zero, errors.New("阶乘只接受非负整数")
	}
	if n > 1000 {
		return decimal.Zero, errors.New("阶乘参数不能超过 1000")
	}
	result := decimal.NewFromInt(1)
	for i := int64(2); i <= n; i++ {
		result = result.Mul(decimal.NewFromInt(i))
	}
	return result, nil
}

// FactorialEach 对每一项求阶乘，非整数或负数报错。
func FactorialEach(v []decimal.Decimal) ([]decimal.Decimal, error) {
	out := make([]decimal.Decimal, len(v))
	for i, d := range v {
		if !num.IsInteger(d) {
			return nil, fmt.Errorf("第 %d 项 %s 不是整数", i+1, d.String())
		}
		value, err := Factorial(d.IntPart())
		if err != nil {
			return nil, fmt.Errorf("第 %d 项: %w", i+1, err)
		}
		out[i] = value
	}
	return out, nil
}

// Pow 幂运算；整数指数精确，非整数指数落回 float64。
func Pow(base, exponent decimal.Decimal) (decimal.Decimal, error) {
	if base.IsZero() && exponent.IsNegative() {
		return decimal.Zero, errors.New("0 不能取负次幂")
	}
	if num.IsInteger(exponent) {
		e := exponent.IntPart()
		if e > 10000 || e < -10000 {
			return decimal.Zero, errors.New("指数过大")
		}
		return base.Pow(decimal.NewFromInt(e)), nil
	}
	b, _ := base.Float64()
	e, _ := exponent.Float64()
	value := math.Pow(b, e)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return decimal.Zero, errors.New("幂运算结果不是实数")
	}
	return num.FromFloat(value), nil
}

// Mod 取余。
func Mod(a, b decimal.Decimal) (decimal.Decimal, error) {
	if b.IsZero() {
		return decimal.Zero, errors.New("除数不能为 0")
	}
	return a.Mod(b), nil
}

// Perm 排列数 A(n,k)。
func Perm(n, k int64) (decimal.Decimal, error) {
	if n < 0 || k < 0 || n < k {
		return decimal.Zero, errors.New("排列要求 n ≥ k ≥ 0")
	}
	result := decimal.NewFromInt(1)
	for i := int64(0); i < k; i++ {
		result = result.Mul(decimal.NewFromInt(n - i))
	}
	return result, nil
}

// Comb 组合数 C(n,k)。
func Comb(n, k int64) (decimal.Decimal, error) {
	if n < 0 || k < 0 || n < k {
		return decimal.Zero, errors.New("组合要求 n ≥ k ≥ 0")
	}
	if k > n-k {
		k = n - k
	}
	result := decimal.NewFromInt(1)
	for i := int64(1); i <= k; i++ {
		result = result.Mul(decimal.NewFromInt(n - k + i)).Div(decimal.NewFromInt(i))
	}
	return result, nil
}

func bigInts(v []decimal.Decimal) ([]*big.Int, error) {
	out := make([]*big.Int, len(v))
	for i, d := range v {
		if !num.IsInteger(d) {
			return nil, fmt.Errorf("第 %d 项 %s 不是整数", i+1, d.String())
		}
		out[i] = new(big.Int).Abs(d.BigInt())
	}
	return out, nil
}

// GCD 最大公约数。
func GCD(v []decimal.Decimal) (decimal.Decimal, error) {
	if len(v) == 0 {
		return decimal.Zero, ErrEmptyData
	}
	ints, err := bigInts(v)
	if err != nil {
		return decimal.Zero, err
	}
	result := ints[0]
	for _, n := range ints[1:] {
		result = new(big.Int).GCD(nil, nil, result, n)
		if result.Sign() == 0 {
			break
		}
	}
	return decimal.NewFromBigInt(result, 0), nil
}

// LCM 最小公倍数。
func LCM(v []decimal.Decimal) (decimal.Decimal, error) {
	if len(v) == 0 {
		return decimal.Zero, ErrEmptyData
	}
	ints, err := bigInts(v)
	if err != nil {
		return decimal.Zero, err
	}
	result := new(big.Int).Set(ints[0])
	for _, n := range ints[1:] {
		if result.Sign() == 0 || n.Sign() == 0 {
			result = big.NewInt(0)
			continue
		}
		gcd := new(big.Int).GCD(nil, nil, result, n)
		result = new(big.Int).Div(new(big.Int).Mul(result, n), gcd)
	}
	return decimal.NewFromBigInt(result, 0), nil
}
