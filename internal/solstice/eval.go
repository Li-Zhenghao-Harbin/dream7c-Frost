package solstice

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/shopspring/decimal"

	"frost/internal/compute"
	"frost/internal/dataset"
	"frost/internal/num"
)

// Input 是一次求值的上下文。
type Input struct {
	Docs      [2]string
	Active    int
	Output    string
	Ans       string
	Decimals  int
	Separator string
}

// Step 是一条命令的结果。
type Step struct {
	Command string
	OK      bool
	Error   string
	Label   string
	Target  string
	Kind    string
	Text    string
	Ans     string
}

// Outcome 是整段脚本的结果：命令结果 + 命令改写后的文档与 ans。
type Outcome struct {
	Steps  []Step
	Docs   [2]string
	Output string
	Ans    string
}

type applied struct {
	kind   string
	number decimal.Decimal
	list   []decimal.Decimal
	text   string
}

// Run 顺序执行脚本；单条命令失败不影响后续命令。
func Run(source string, in Input) (Outcome, error) {
	commands := splitCommands(source)
	if len(commands) == 0 {
		return Outcome{}, errors.New("没有可执行的命令")
	}

	out := Outcome{Docs: in.Docs, Output: in.Output, Ans: in.Ans}
	display := compute.Display{Separator: in.Separator, Decimals: num.Clamp(in.Decimals)}

	for _, raw := range commands {
		step := Step{Command: raw, Target: targetOutput}
		cmd, err := parse(raw)
		if err != nil {
			step.Error = err.Error()
			out.Steps = append(out.Steps, step)
			continue
		}
		step.Label = labels[cmd.Op]
		step.Target = cmd.Target

		result, err := evaluate(cmd, in, out, display)
		if err != nil {
			step.Error = err.Error()
			out.Steps = append(out.Steps, step)
			continue
		}

		step.OK = true
		step.Kind, step.Text = result.kind, result.render(display)
		out.Ans = result.ansText()
		step.Ans = out.Ans

		switch cmd.Target {
		case "f1":
			out.Docs[0] = step.Text
		case "f2":
			out.Docs[1] = step.Text
		case "f":
			idx := in.Active
			if idx < 0 || idx > 1 {
				idx = 0
			}
			out.Docs[idx] = step.Text
		case "output":
			out.Output = step.Text
		}
		out.Steps = append(out.Steps, step)
	}
	return out, nil
}

func evaluate(cmd Command, in Input, out Outcome, display compute.Display) (applied, error) {
	values, err := loadSource(cmd.Source, out, in)
	if err != nil {
		return applied{}, err
	}
	if cmd.Distinct {
		values = compute.DistinctNumbers(values)
	}
	for _, filter := range cmd.Filters {
		kept := values[:0]
		for _, v := range values {
			if filter.match(v) {
				kept = append(kept, v)
			}
		}
		values = kept
	}

	result, err := apply(cmd, values, display)
	if err != nil {
		return applied{}, err
	}
	if cmd.Reverse && result.kind == "list" {
		result.list = compute.ReverseNumbers(result.list)
	}
	return result, nil
}

func loadSource(src Source, out Outcome, in Input) ([]decimal.Decimal, error) {
	switch src.Kind {
	case "literal":
		return parseLiterals(src.Tokens, out.Ans)
	case "f1":
		return dataset.ParseValues(out.Docs[0])
	case "f2":
		return dataset.ParseValues(out.Docs[1])
	case "f":
		idx := in.Active
		if idx < 0 || idx > 1 {
			idx = 0
		}
		return dataset.ParseValues(out.Docs[idx])
	case "output":
		if strings.TrimSpace(out.Output) == "" {
			return nil, errors.New("输出窗口是空的")
		}
		return dataset.ParseValues(out.Output)
	default:
		return nil, fmt.Errorf("未知的数据来源 %q", src.Kind)
	}
}

func parseLiterals(tokens []string, ans string) ([]decimal.Decimal, error) {
	out := make([]decimal.Decimal, 0, len(tokens))
	for _, token := range tokens {
		switch strings.ToLower(token) {
		case "pi":
			out = append(out, decimal.NewFromFloat(math.Pi))
		case "ee":
			out = append(out, decimal.NewFromFloat(math.E))
		case "ans":
			if strings.TrimSpace(ans) == "" {
				return nil, errors.New("ans 还没有值")
			}
			values, err := dataset.ParseValues(ans)
			if err != nil {
				return nil, fmt.Errorf("ans 不是数值列表: %w", err)
			}
			out = append(out, values...)
		default:
			value, err := num.Parse(token)
			if err != nil {
				return nil, err
			}
			out = append(out, value)
		}
	}
	if len(out) == 0 {
		return nil, dataset.ErrEmpty
	}
	return out, nil
}

func apply(cmd Command, values []decimal.Decimal, display compute.Display) (applied, error) {
	if cmd.Op != "sort" && cmd.Op != "select" && cmd.Op != "count" && cmd.Op != "split" && len(values) == 0 {
		return applied{}, errors.New("没有满足条件的数据")
	}
	number := func(d decimal.Decimal, err error) (applied, error) {
		if err != nil {
			return applied{}, err
		}
		return applied{kind: "number", number: d}, nil
	}
	list := func(v []decimal.Decimal, err error) (applied, error) {
		if err != nil {
			return applied{}, err
		}
		return applied{kind: "list", list: v}, nil
	}
	need := func(n int) error {
		if len(values) < n {
			return fmt.Errorf("需要 %d 个数，当前只有 %d 个", n, len(values))
		}
		return nil
	}
	asInt := func(i int) (int64, error) {
		if !num.IsInteger(values[i]) {
			return 0, fmt.Errorf("第 %d 项 %s 不是整数", i+1, values[i].String())
		}
		return values[i].IntPart(), nil
	}

	switch cmd.Op {
	case "sum":
		return number(compute.Sum(values))
	case "prod":
		if len(values) == 0 {
			return applied{}, dataset.ErrEmpty
		}
		product := decimal.NewFromInt(1)
		for _, v := range values {
			product = product.Mul(v)
		}
		return applied{kind: "number", number: product}, nil
	case "max":
		return number(compute.Max(values))
	case "min":
		return number(compute.Min(values))
	case "mean":
		return number(compute.Mean(values))
	case "median":
		return number(compute.Median(values))
	case "mode":
		modes, _, err := compute.Mode(values)
		if err != nil {
			return applied{}, err
		}
		if modes == nil {
			return applied{kind: "text", text: "没有众数"}, nil
		}
		return applied{kind: "list", list: modes}, nil
	case "range":
		return number(compute.Range(values))
	case "var":
		return number(compute.Variance(values, false))
	case "vars":
		return number(compute.Variance(values, true))
	case "sd":
		return number(compute.StdDev(values, false))
	case "sds":
		return number(compute.StdDev(values, true))
	case "cv":
		return number(compute.CoefficientOfVariation(values))
	case "abs":
		return list(compute.Abs(values), nil)
	case "neg":
		return list(compute.Neg(values), nil)
	case "ceil":
		return list(compute.Ceil(values), nil)
	case "floor":
		return list(compute.Floor(values), nil)
	case "round":
		return list(compute.Round(values), nil)
	case "sqrt":
		return list(compute.Sqrt(values), nil)
	case "exp":
		return list(compute.Exp(values), nil)
	case "fac":
		return list(compute.FactorialEach(values))
	case "sin":
		return list(compute.Sin(values), nil)
	case "cos":
		return list(compute.Cos(values), nil)
	case "tan":
		return list(compute.Tan(values), nil)
	case "gcd":
		return number(compute.GCD(values))
	case "lcm":
		return number(compute.LCM(values))
	case "pow":
		if err := need(2); err != nil {
			return applied{}, err
		}
		return number(compute.Pow(values[0], values[1]))
	case "mod":
		if err := need(2); err != nil {
			return applied{}, err
		}
		return number(compute.Mod(values[0], values[1]))
	case "perm":
		if err := need(2); err != nil {
			return applied{}, err
		}
		n, err := asInt(0)
		if err != nil {
			return applied{}, err
		}
		k, err := asInt(1)
		if err != nil {
			return applied{}, err
		}
		return number(compute.Perm(n, k))
	case "comb":
		if err := need(2); err != nil {
			return applied{}, err
		}
		n, err := asInt(0)
		if err != nil {
			return applied{}, err
		}
		k, err := asInt(1)
		if err != nil {
			return applied{}, err
		}
		return number(compute.Comb(n, k))
	case "rnd":
		if err := need(3); err != nil {
			return applied{}, err
		}
		count, err := asInt(0)
		if err != nil {
			return applied{}, err
		}
		lo, err := asInt(1)
		if err != nil {
			return applied{}, err
		}
		hi, err := asInt(2)
		if err != nil {
			return applied{}, err
		}
		if count <= 0 || count > 1_000_000 {
			return applied{}, errors.New("随机数个数必须在 1 到 1000000 之间")
		}
		if lo > hi {
			return applied{}, errors.New("随机数下界不能大于上界")
		}
		span := hi - lo + 1
		if span <= 0 {
			return applied{}, errors.New("随机数范围过大")
		}
		out := make([]decimal.Decimal, count)
		for i := range out {
			out[i] = decimal.NewFromInt(lo + rand.Int64N(span))
		}
		return applied{kind: "list", list: out}, nil
	case "sort":
		return applied{kind: "list", list: compute.SortNumbers(values, false)}, nil
	case "select":
		return applied{kind: "list", list: append([]decimal.Decimal(nil), values...)}, nil
	case "count":
		return applied{kind: "number", number: decimal.NewFromInt(int64(len(values)))}, nil
	case "split":
		text, err := buildSplit(values, cmd, display)
		if err != nil {
			return applied{}, err
		}
		return applied{kind: "text", text: text}, nil
	default:
		return applied{}, fmt.Errorf("未知的操作 %q", cmd.Op)
	}
}

func buildSplit(values []decimal.Decimal, cmd Command, display compute.Display) (string, error) {
	sep := display.Separator
	if sep == "" {
		sep = " "
	}
	if len(values) == 0 {
		return "", nil
	}

	perRow := len(values)
	if cmd.HasBy {
		perRow = cmd.By
	}
	if cmd.HasInto {
		if cmd.Into > len(values) {
			return "", fmt.Errorf("分组数 %d 大于数据项数 %d", cmd.Into, len(values))
		}
		perRow = (len(values) + cmd.Into - 1) / cmd.Into
	}
	if perRow <= 0 {
		return "", errors.New("每行项数必须为正整数")
	}

	var b strings.Builder
	for i, v := range values {
		if i > 0 {
			if i%perRow == 0 {
				b.WriteString("\n")
			} else {
				b.WriteString(sep)
			}
		}
		b.WriteString(num.Format(v, display.Decimals))
	}
	return b.String(), nil
}

func (a applied) render(display compute.Display) string {
	switch a.kind {
	case "number":
		return num.Format(a.number, display.Decimals)
	case "list":
		return display.Numbers(a.list)
	default:
		return a.text
	}
}

// ansText 供后续命令复用：数字原样，列表用空格分隔（便于再次按空格解析）。
func (a applied) ansText() string {
	switch a.kind {
	case "number":
		return a.number.String()
	case "list":
		parts := make([]string, len(a.list))
		for i, v := range a.list {
			parts[i] = v.String()
		}
		return strings.Join(parts, " ")
	default:
		return a.text
	}
}
