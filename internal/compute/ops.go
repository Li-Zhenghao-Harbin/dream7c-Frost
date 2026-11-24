package compute

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"frost/internal/dataset"
	"frost/internal/num"
)

// Result 是引擎的返回值；Kind 决定上层读哪个字段。
type Result struct {
	Kind   string // number | list | matrix
	Number decimal.Decimal
	List   []decimal.Decimal
	Matrix dataset.Matrix
	Note   string
}

// Group 标识一个操作需要什么形状的输入。
type Group string

const (
	GroupValues  Group = "values"  // 一段数值
	GroupMatrix  Group = "matrix"  // 一个矩阵
	GroupMatrix2 Group = "matrix2" // 两个矩阵
)

// OpSpec 是操作元信息。
type OpSpec struct {
	Label string
	Group Group
}

var opSpecs = map[string]OpSpec{
	"sum":        {"求和", GroupValues},
	"max":        {"最大值", GroupValues},
	"min":        {"最小值", GroupValues},
	"range":      {"极差", GroupValues},
	"mean":       {"平均值", GroupValues},
	"median":     {"中位值", GroupValues},
	"mode":       {"众数", GroupValues},
	"geomean":    {"几何平均值", GroupValues},
	"harmean":    {"调和平均值", GroupValues},
	"pvariance":  {"总体方差", GroupValues},
	"svariance":  {"样本方差", GroupValues},
	"pstddev":    {"总体标准差", GroupValues},
	"sstddev":    {"样本标准差", GroupValues},
	"cv":         {"离散系数", GroupValues},
	"abs":        {"绝对值", GroupValues},
	"neg":        {"相反数", GroupValues},
	"ceil":       {"向上取整", GroupValues},
	"floor":      {"向下取整", GroupValues},
	"round":      {"四舍五入", GroupValues},
	"gcd":        {"最大公约数", GroupValues},
	"lcm":        {"最小公倍数", GroupValues},
	"sin":        {"正弦值", GroupValues},
	"cos":        {"余弦值", GroupValues},
	"tan":        {"正切值", GroupValues},
	"mtrace":     {"矩阵的迹", GroupMatrix},
	"mtranspose": {"矩阵的转置", GroupMatrix},
	"msquare":    {"矩阵的平方", GroupMatrix},
	"mrank":      {"矩阵的秩", GroupMatrix},
	"minverse":   {"逆矩阵", GroupMatrix},
	"mdet":       {"行列式的值", GroupMatrix},
	"madd":       {"矩阵加法", GroupMatrix2},
	"mmul":       {"矩阵乘法", GroupMatrix2},
	"mscalar":    {"数乘矩阵", GroupMatrix2},
}

// Lookup 查操作元信息。
func Lookup(op string) (OpSpec, bool) {
	spec, ok := opSpecs[op]
	return spec, ok
}

// RunValues 执行一段数值上的操作。
func RunValues(op string, a []decimal.Decimal) (Result, error) {
	if len(a) == 0 {
		return Result{}, ErrEmptyData
	}
	single := func(d decimal.Decimal, err error) (Result, error) {
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "number", Number: d}, nil
	}
	list := func(v []decimal.Decimal, err error) (Result, error) {
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "list", List: v}, nil
	}
	need := func(n int) error {
		if len(a) < n {
			return fmt.Errorf("需要 %d 个数，当前只有 %d 个", n, len(a))
		}
		return nil
	}
	asInt := func(i int) (int64, error) {
		if !num.IsInteger(a[i]) {
			return 0, fmt.Errorf("第 %d 项 %s 不是整数", i+1, a[i].String())
		}
		return a[i].IntPart(), nil
	}

	switch op {
	case "sum":
		return single(Sum(a))
	case "max":
		return single(Max(a))
	case "min":
		return single(Min(a))
	case "range":
		return single(Range(a))
	case "mean":
		return single(Mean(a))
	case "median":
		return single(Median(a))
	case "geomean":
		return single(GeometricMean(a))
	case "harmean":
		return single(HarmonicMean(a))
	case "pvariance":
		return single(Variance(a, false))
	case "svariance":
		return single(Variance(a, true))
	case "pstddev":
		return single(StdDev(a, false))
	case "sstddev":
		return single(StdDev(a, true))
	case "cv":
		return single(CoefficientOfVariation(a))
	case "mode":
		values, count, err := Mode(a)
		if err != nil {
			return Result{}, err
		}
		if values == nil {
			return Result{Kind: "text", Note: "每个值都只出现 1 次"}, nil
		}
		return Result{Kind: "list", List: values, Note: fmt.Sprintf("（出现次数：%d）", count)}, nil
	case "abs":
		return list(Abs(a), nil)
	case "neg":
		return list(Neg(a), nil)
	case "ceil":
		return list(Ceil(a), nil)
	case "floor":
		return list(Floor(a), nil)
	case "round":
		return list(Round(a), nil)
	case "gcd":
		return single(GCD(a))
	case "lcm":
		return single(LCM(a))
	case "sin":
		return list(Sin(a), nil)
	case "cos":
		return list(Cos(a), nil)
	case "tan":
		return list(Tan(a), nil)
	case "sqrt":
		return list(Sqrt(a), nil)
	case "exp":
		return list(Exp(a), nil)
	case "fac":
		return list(FactorialEach(a))
	case "pow":
		if err := need(2); err != nil {
			return Result{}, err
		}
		return single(Pow(a[0], a[1]))
	case "mod":
		if err := need(2); err != nil {
			return Result{}, err
		}
		return single(Mod(a[0], a[1]))
	case "perm":
		if err := need(2); err != nil {
			return Result{}, err
		}
		n, err := asInt(0)
		if err != nil {
			return Result{}, err
		}
		k, err := asInt(1)
		if err != nil {
			return Result{}, err
		}
		return single(Perm(n, k))
	case "comb":
		if err := need(2); err != nil {
			return Result{}, err
		}
		n, err := asInt(0)
		if err != nil {
			return Result{}, err
		}
		k, err := asInt(1)
		if err != nil {
			return Result{}, err
		}
		return single(Comb(n, k))
	default:
		return Result{}, fmt.Errorf("未知的数值操作 %q", op)
	}
}

// RunMatrices 执行矩阵操作；GroupMatrix 时 b 用不到。
func RunMatrices(op string, a, b dataset.Matrix) (Result, error) {
	wrap := func(m dataset.Matrix, err error) (Result, error) {
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "matrix", Matrix: m}, nil
	}
	spec, ok := opSpecs[op]
	if !ok || (spec.Group != GroupMatrix && spec.Group != GroupMatrix2) {
		return Result{}, fmt.Errorf("未知的矩阵操作 %q", op)
	}
	if spec.Group == GroupMatrix2 && (b.Rows == 0 || b.Cols == 0) {
		return Result{}, errors.New("第二个矩阵不能为空")
	}

	switch op {
	case "madd":
		return wrap(MatrixAdd(a, b))
	case "mmul":
		return wrap(MatrixMul(a, b))
	case "mscalar":
		if a.Rows*a.Cols != 1 {
			return Result{}, errors.New("数乘的第一个参数必须是单个数字")
		}
		return wrap(MatrixScalar(a.Data[0], b), nil)
	case "mtranspose":
		return wrap(MatrixTranspose(a), nil)
	case "msquare":
		return wrap(MatrixSquare(a))
	case "minverse":
		return wrap(MatrixInverse(a))
	case "mtrace":
		trace, err := MatrixTrace(a)
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "number", Number: trace}, nil
	case "mrank":
		rank, err := MatrixRank(a)
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "number", Number: decimal.NewFromInt(int64(rank))}, nil
	case "mdet":
		det, err := MatrixDeterminant(a)
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: "number", Number: det}, nil
	default:
		return Result{}, fmt.Errorf("未知的矩阵操作 %q", op)
	}
}
