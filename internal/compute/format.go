package compute

import (
	"strings"

	"github.com/shopspring/decimal"

	"frost/internal/dataset"
	"frost/internal/num"
)

// Display 是输出格式化参数：分隔符、是否带括号、小数位。
type Display struct {
	Separator string
	Brackets  bool
	Decimals  int
}

func (d Display) separator() string {
	if d.Separator == "" {
		return " "
	}
	return d.Separator
}

// Numbers 把数值列表拼成一行。
func (d Display) Numbers(v []decimal.Decimal) string {
	parts := make([]string, len(v))
	for i, item := range v {
		parts[i] = num.Format(item, d.Decimals)
	}
	return strings.Join(parts, d.separator())
}

// Strings 把字符串列表拼成一行。
func (d Display) Strings(v []string) string {
	return strings.Join(v, d.separator())
}

// Letters 把码点列表按字符拼接。
func (d Display) Letters(v []decimal.Decimal) string {
	parts := make([]string, len(v))
	for i, item := range v {
		parts[i] = string(rune(item.IntPart()))
	}
	return strings.Join(parts, d.separator())
}

// Matrix 每行一行，行内用分隔符；带括号时输出 [[..]\n[..]]。
func (d Display) Matrix(m dataset.Matrix) string {
	sep := d.separator()
	var b strings.Builder
	if d.Brackets {
		b.WriteString("[[")
	}
	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			if c > 0 {
				b.WriteString(sep)
			}
			b.WriteString(num.Format(m.At(r, c), d.Decimals))
		}
		if d.Brackets {
			b.WriteString("]")
			if r != m.Rows-1 {
				b.WriteString("\n[")
			}
		} else if r != m.Rows-1 {
			b.WriteString("\n")
		}
	}
	if d.Brackets {
		b.WriteString("]")
	}
	return b.String()
}
