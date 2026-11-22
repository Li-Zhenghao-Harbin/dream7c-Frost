package compute

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"unicode"

	"github.com/shopspring/decimal"

	"frost/internal/dataset"
	"frost/internal/num"
)

// maxGeneratedItems 是单次生成的项数上限，挡住误输入的 999999999。
const maxGeneratedItems = 1_000_000

// Generated 是生成结果：列表、矩阵、文本三选一。
type Generated struct {
	Kind   string // list | matrix | text
	List   []decimal.Decimal
	Matrix dataset.Matrix
	Text   string
}

// GenerateRequest 是「生成数据」的全部参数。
type GenerateRequest struct {
	Kind   string
	Min    string
	Max    string
	Count  int
	Text   string
	Init   string
	Step   string
	Value  string
	Rows   int
	Cols   int
	Square bool
}

// Generate 按类型生成数据。
func Generate(req GenerateRequest) (Generated, error) {
	switch req.Kind {
	case "number":
		return generateNumbers(req)
	case "letter":
		return generateLetters(req)
	case "string":
		return generateString(req)
	case "arithmetic":
		return generateArithmetic(req)
	case "geometric":
		return generateGeometric(req)
	case "matrix":
		return generateMatrix(req)
	case "identity":
		return generateIdentity(req)
	default:
		return Generated{}, fmt.Errorf("未知的生成类型 %q", req.Kind)
	}
}

func generateNumbers(req GenerateRequest) (Generated, error) {
	lo, err := num.Parse(req.Min)
	if err != nil {
		return Generated{}, fmt.Errorf("最小值: %w", err)
	}
	hi, err := num.Parse(req.Max)
	if err != nil {
		return Generated{}, fmt.Errorf("最大值: %w", err)
	}
	if !num.IsInteger(lo) || !num.IsInteger(hi) {
		return Generated{}, errors.New("随机整数的最小值和最大值必须是整数")
	}
	if lo.GreaterThan(hi) {
		return Generated{}, errors.New("最小值不能大于最大值")
	}
	if req.Count <= 0 || req.Count > maxGeneratedItems {
		return Generated{}, fmt.Errorf("个数必须在 1 到 %d 之间", maxGeneratedItems)
	}

	minInt, maxInt := lo.IntPart(), hi.IntPart()
	span := maxInt - minInt + 1
	if span <= 0 {
		return Generated{}, errors.New("取值范围过大")
	}
	out := make([]decimal.Decimal, req.Count)
	for i := range out {
		out[i] = decimal.NewFromInt(minInt + rand.Int64N(span))
	}
	return Generated{Kind: "list", List: out}, nil
}

// maxCharSpan 限制随机字符的可选范围，避免一个跨半个 Unicode 的区间。
const maxCharSpan = 65536

func generateLetters(req GenerateRequest) (Generated, error) {
	lo, hi := []rune(req.Min), []rune(req.Max)
	if len(lo) != 1 || len(hi) != 1 {
		return Generated{}, errors.New("起止字符必须是单个字符")
	}
	start, end := lo[0], hi[0]
	for _, r := range []rune{start, end} {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return Generated{}, errors.New("起止字符必须是可见字符")
		}
	}
	if start > end {
		return Generated{}, errors.New("起始字符不能大于终止字符")
	}
	if end-start > maxCharSpan {
		return Generated{}, fmt.Errorf("起止字符范围不能超过 %d 个字符", maxCharSpan)
	}
	if req.Count <= 0 || req.Count > maxGeneratedItems {
		return Generated{}, fmt.Errorf("个数必须在 1 到 %d 之间", maxGeneratedItems)
	}

	span := int64(end-start) + 1
	out := make([]decimal.Decimal, req.Count)
	for i := range out {
		out[i] = decimal.NewFromInt(int64(start) + rand.Int64N(span))
	}
	// 字符按码点回传，由上层拼成文本。
	return Generated{Kind: "letters", List: out}, nil
}

func generateString(req GenerateRequest) (Generated, error) {
	if req.Count <= 0 || req.Count > maxGeneratedItems {
		return Generated{}, fmt.Errorf("重复次数必须在 1 到 %d 之间", maxGeneratedItems)
	}
	parts := make([]string, req.Count)
	for i := range parts {
		parts[i] = req.Text
	}
	return Generated{Kind: "text", Text: strings.Join(parts, " ")}, nil
}

func generateArithmetic(req GenerateRequest) (Generated, error) {
	init, err := num.Parse(req.Init)
	if err != nil {
		return Generated{}, fmt.Errorf("初值: %w", err)
	}
	step, err := num.Parse(req.Step)
	if err != nil {
		return Generated{}, fmt.Errorf("步长: %w", err)
	}
	if req.Count <= 0 || req.Count > maxGeneratedItems {
		return Generated{}, fmt.Errorf("项数必须在 1 到 %d 之间", maxGeneratedItems)
	}
	out := make([]decimal.Decimal, req.Count)
	value := init
	for i := range out {
		out[i] = value
		value = value.Add(step)
	}
	return Generated{Kind: "list", List: out}, nil
}

func generateGeometric(req GenerateRequest) (Generated, error) {
	init, err := num.Parse(req.Init)
	if err != nil {
		return Generated{}, fmt.Errorf("初值: %w", err)
	}
	ratio, err := num.Parse(req.Step)
	if err != nil {
		return Generated{}, fmt.Errorf("公比: %w", err)
	}
	if ratio.IsZero() {
		return Generated{}, errors.New("公比不能为 0")
	}
	if req.Count <= 0 || req.Count > maxGeneratedItems {
		return Generated{}, fmt.Errorf("项数必须在 1 到 %d 之间", maxGeneratedItems)
	}
	out := make([]decimal.Decimal, req.Count)
	value := init
	for i := range out {
		out[i] = value
		value = value.Mul(ratio)
	}
	return Generated{Kind: "list", List: out}, nil
}

func matrixSize(req GenerateRequest) (rows, cols int, err error) {
	rows, cols = req.Rows, req.Cols
	if req.Square {
		cols = rows
	}
	if rows <= 0 || cols <= 0 {
		return 0, 0, errors.New("行数和列数必须为正整数")
	}
	if rows > 200 || cols > 200 {
		return 0, 0, errors.New("矩阵尺寸不能超过 200×200")
	}
	return rows, cols, nil
}

func generateMatrix(req GenerateRequest) (Generated, error) {
	rows, cols, err := matrixSize(req)
	if err != nil {
		return Generated{}, err
	}
	value, err := num.Parse(req.Value)
	if err != nil {
		return Generated{}, fmt.Errorf("填充值: %w", err)
	}
	m := dataset.NewMatrix(rows, cols)
	for i := range m.Data {
		m.Data[i] = value
	}
	return Generated{Kind: "matrix", Matrix: m}, nil
}

func generateIdentity(req GenerateRequest) (Generated, error) {
	rows, cols, err := matrixSize(req)
	if err != nil {
		return Generated{}, err
	}
	if rows != cols {
		return Generated{}, errors.New("单位矩阵必须是方阵")
	}
	m := dataset.NewMatrix(rows, cols)
	for i := 0; i < rows; i++ {
		m.Set(i, i, decimal.NewFromInt(1))
	}
	return Generated{Kind: "matrix", Matrix: m}, nil
}

// maxQuickItems 是行内快速生成的上限：结果直接写回编辑区，太大界面会卡住。
const maxQuickItems = 100_000

// QuickSequence 解析「起-止」或「起-步长-止」，展开成等差数列。
//
// 步长取绝对值，方向由起止决定；不越过终点，正好落在终点时包含终点：
//
//	1-2-10  → 1 3 5 7 9
//	10-3-1  → 10 7 4 1
//	2-5     → 2 3 4 5
func QuickSequence(expr string) ([]decimal.Decimal, error) {
	parts := strings.Split(strings.TrimSpace(expr), "-")
	if len(parts) != 2 && len(parts) != 3 {
		return nil, errors.New("格式应为「起-止」或「起-步长-止」")
	}
	nums := make([]decimal.Decimal, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("格式应为「起-止」或「起-步长-止」")
		}
		value, err := num.Parse(part)
		if err != nil {
			return nil, fmt.Errorf("%q 不是数字", part)
		}
		nums[i] = value
	}

	start, end := nums[0], nums[len(nums)-1]
	step := decimal.NewFromInt(1)
	if len(nums) == 3 {
		step = nums[1].Abs()
		if step.IsZero() {
			return nil, errors.New("步长不能为 0")
		}
	}
	ascending := start.LessThan(end)
	delta := step
	if !ascending {
		delta = step.Neg()
	}

	out := make([]decimal.Decimal, 0, 16)
	for value := start; ; value = value.Add(delta) {
		out = append(out, value)
		if value.Equal(end) {
			break
		}
		if len(out) >= maxQuickItems {
			return nil, fmt.Errorf("快速生成最多 %d 项", maxQuickItems)
		}
		next := value.Add(delta)
		if ascending && next.GreaterThan(end) {
			break
		}
		if !ascending && next.LessThan(end) {
			break
		}
	}
	return out, nil
}
