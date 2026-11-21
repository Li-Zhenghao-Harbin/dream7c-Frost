// Package solstice 实现「霜降」的迷你脚本语言。
//
// 语法：<操作> <数据源> [条件...] [修饰...] [去向]，多条命令用反斜杠分隔。
//
// 原版按「行」切词（words = str.Split('\n')），对缩进和空格敏感；
// 这里改成按空白切词，行内怎么写都等价，同时保留全部原有关键字。
package solstice

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// Source 是数据来源：字面量或某个文档。
type Source struct {
	Kind   string // literal | f1 | f2 | f | output
	Tokens []string
}

// Filter 是 select/count/split 上的比较条件。
type Filter struct {
	Op    string // > < >= <= = != *
	Value decimal.Decimal
}

// Command 是一条解析后的命令。
type Command struct {
	Raw      string
	Op       string
	Source   Source
	Filters  []Filter
	Reverse  bool
	Distinct bool
	By       int
	Into     int
	HasBy    bool
	HasInto  bool
	Target   string // f1 | f2 | f | output | clipboard；空表示 output
}

const (
	targetOutput    = "output"
	targetClipboard = "clipboard"
)

// label 是操作的中文名，用于输出区标题。
var labels = map[string]string{
	"sum": "求和", "prod": "乘积", "max": "最大值", "min": "最小值",
	"mean": "平均值", "median": "中位值", "mode": "众数", "range": "极差",
	"var": "总体方差", "vars": "样本方差", "sd": "总体标准差", "sds": "样本标准差",
	"cv":  "离散系数",
	"abs": "绝对值", "neg": "相反数", "ceil": "向上取整", "floor": "向下取整",
	"round": "四舍五入", "sqrt": "平方根", "exp": "指数", "fac": "阶乘",
	"sin": "正弦值", "cos": "余弦值", "tan": "正切值",
	"pow": "幂", "mod": "取余", "perm": "排列数", "comb": "组合数",
	"gcd": "最大公约数", "lcm": "最小公倍数", "rnd": "随机数",
	"sort": "排序", "select": "筛选", "count": "计数", "split": "分行",
}

func isKnownOp(op string) (string, bool) {
	label, ok := labels[op]
	return label, ok
}

// parse 把单条命令解析成结构；错误信息带上下文，方便定位。
func parse(raw string) (Command, error) {
	cmd := Command{Raw: raw}
	tokens := strings.Fields(raw)
	if len(tokens) == 0 {
		return cmd, fmt.Errorf("命令为空")
	}

	op := strings.ToLower(tokens[0])
	label, ok := isKnownOp(op)
	if !ok {
		return cmd, fmt.Errorf("无法识别的操作 %q", tokens[0])
	}
	cmd.Op = op
	_ = label

	i := 1
	if i < len(tokens) && strings.ToLower(tokens[i]) == "from" {
		if i+1 >= len(tokens) {
			return cmd, fmt.Errorf("from 后面缺少来源")
		}
		src := strings.ToLower(tokens[i+1])
		switch src {
		case "f1", "f2", "f", "output":
			cmd.Source = Source{Kind: src}
		default:
			return cmd, fmt.Errorf("from 参数必须是 f1 / f2 / f / output，收到 %q", tokens[i+1])
		}
		i += 2
	} else {
		cmd.Source = Source{Kind: "literal"}
		for i < len(tokens) && !isControlToken(tokens[i]) {
			cmd.Source.Tokens = append(cmd.Source.Tokens, tokens[i])
			i++
		}
		if len(cmd.Source.Tokens) == 0 {
			return cmd, fmt.Errorf("缺少数据：可以写数字，或 from f1 / f2 / f / output")
		}
	}

	for i < len(tokens) {
		token := tokens[i]
		lower := strings.ToLower(token)
		switch {
		case lower == "to":
			if i+1 >= len(tokens) {
				return cmd, fmt.Errorf("to 后面缺少去向")
			}
			target := strings.ToLower(tokens[i+1])
			switch target {
			case "f1", "f2", "f", "output", "clipboard":
				cmd.Target = target
			default:
				return cmd, fmt.Errorf("to 参数必须是 f1 / f2 / f / output / clipboard，收到 %q", tokens[i+1])
			}
			i += 2
			continue
		case lower == "reverse":
			cmd.Reverse = true
			i++
			continue
		case lower == "distinct":
			cmd.Distinct = true
			i++
			continue
		case lower == "no":
			if i+1 >= len(tokens) || strings.ToLower(tokens[i+1]) != "repeat" {
				return cmd, fmt.Errorf("no 只能用于 no repeat")
			}
			cmd.Distinct = true
			i += 2
			continue
		case lower == "by" || lower == "into":
			if i+1 >= len(tokens) {
				return cmd, fmt.Errorf("%s 后面缺少数字", lower)
			}
			n, err := strconv.Atoi(tokens[i+1])
			if err != nil || n <= 0 {
				return cmd, fmt.Errorf("%s 后面必须是正整数，收到 %q", lower, tokens[i+1])
			}
			if lower == "by" {
				cmd.By, cmd.HasBy = n, true
			} else {
				cmd.Into, cmd.HasInto = n, true
			}
			i += 2
			continue
		case lower == "*":
			cmd.Filters = append(cmd.Filters, Filter{Op: "*"})
			i++
			continue
		}

		if op, rest, ok := splitFilter(token); ok {
			value, err := decimal.NewFromString(rest)
			if err != nil {
				return cmd, fmt.Errorf("条件 %q 后面不是数字", op)
			}
			cmd.Filters = append(cmd.Filters, Filter{Op: op, Value: value})
			i++
			continue
		}

		return cmd, fmt.Errorf("无法识别的内容 %q", token)
	}

	if cmd.HasBy && cmd.HasInto {
		return cmd, fmt.Errorf("by 与 into 不能同时使用")
	}
	if (cmd.HasBy || cmd.HasInto) && cmd.Op != "split" {
		return cmd, fmt.Errorf("by / into 只能用于 split")
	}
	if cmd.Target == "" {
		cmd.Target = targetOutput
	}
	return cmd, nil
}

// splitFilter 识别比较运算符，并把别名统一成规范写法。
func splitFilter(token string) (op, rest string, ok bool) {
	for _, candidate := range []string{">=", "<=", "=<", "<>", "!=", "==", ">", "<", "="} {
		if !strings.HasPrefix(token, candidate) {
			continue
		}
		rest = token[len(candidate):]
		switch candidate {
		case "=<":
			candidate = "<="
		case "!=":
			candidate = "<>"
		case "==":
			candidate = "="
		}
		return candidate, rest, true
	}
	return "", "", false
}

// isControlToken 判断一个词是否属于命令关键字（用于结束字面量数据）。
func isControlToken(token string) bool {
	lower := strings.ToLower(token)
	switch lower {
	case "from", "to", "by", "into", "reverse", "distinct", "no":
		return true
	}
	if lower == "*" {
		return true
	}
	_, _, ok := splitFilter(token)
	return ok
}

// match 判断一个值是否满足条件。
func (f Filter) match(v decimal.Decimal) bool {
	switch f.Op {
	case "*":
		return true
	case ">":
		return v.GreaterThan(f.Value)
	case "<":
		return v.LessThan(f.Value)
	case ">=":
		return v.GreaterThanOrEqual(f.Value)
	case "<=":
		return v.LessThanOrEqual(f.Value)
	case "=":
		return v.Equal(f.Value)
	case "<>":
		return !v.Equal(f.Value)
	default:
		return true
	}
}

// splitCommands 按反斜杠切分脚本。
func splitCommands(source string) []string {
	raw := strings.Split(source, `\`)
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}
