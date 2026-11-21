// Package dataset 把一段纯文本切成数值或字符串，并承载矩阵形状。
//
// 原版每个操作都重新 Split 一遍、还只认空格；这里统一成一处分词规则，
// 分隔符为空格、制表、逗号、分号、回车、换行，连续分隔符视为一个。
package dataset

import (
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// ErrEmpty 表示文本里没有任何数据项。
var ErrEmpty = errors.New("没有可用的数据")

// IsSeparator 判断单字节是否是分隔符。
func IsSeparator(b byte) bool {
	switch b {
	case ' ', '\t', ',', ';', '\n', '\r':
		return true
	}
	return false
}

// Split 单遍扫描切分文本；结果不含空项。
func Split(text string) []string {
	out := make([]string, 0, 32)
	start := -1
	for i := 0; i < len(text); i++ {
		if IsSeparator(text[i]) {
			if start >= 0 {
				out = append(out, text[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, text[start:])
	}
	return out
}

// Count 返回数据项数。
func Count(text string) int {
	count, inToken := 0, false
	for i := 0; i < len(text); i++ {
		if IsSeparator(text[i]) {
			inToken = false
			continue
		}
		if !inToken {
			count++
			inToken = true
		}
	}
	return count
}

// CountLines 返回行数（末尾换行不额外计一行）。
func CountLines(text string) int {
	if text == "" {
		return 0
	}
	lines := 1
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lines++
		}
	}
	if text[len(text)-1] == '\n' {
		lines--
	}
	return lines
}

// ParseError 指出第几项不是数字，前端可直接展示。
type ParseError struct {
	Index int
	Token string
}

func (e *ParseError) Error() string {
	if e.Index == 0 {
		return fmt.Sprintf("%q 不是数字", e.Token)
	}
	return fmt.Sprintf("第 %d 项 %q 不是数字", e.Index, e.Token)
}

// ParseValues 把文本切成分隔的十进制数。
func ParseValues(text string) ([]decimal.Decimal, error) {
	fields := Split(text)
	if len(fields) == 0 {
		return nil, ErrEmpty
	}
	out := make([]decimal.Decimal, 0, len(fields))
	for i, field := range fields {
		d, err := decimal.NewFromString(field)
		if err != nil {
			return nil, &ParseError{Index: i + 1, Token: field}
		}
		out = append(out, d)
	}
	return out, nil
}

// Matrix 是行优先的一维矩阵，比 [][]decimal 少一层分配。
type Matrix struct {
	Rows int
	Cols int
	Data []decimal.Decimal
}

// NewMatrix 建一个零矩阵。
func NewMatrix(rows, cols int) Matrix {
	return Matrix{Rows: rows, Cols: cols, Data: make([]decimal.Decimal, rows*cols)}
}

// At 读元素，下标越界时返回 0（调用前应保证形状）。
func (m Matrix) At(r, c int) decimal.Decimal {
	return m.Data[r*m.Cols+c]
}

// Set 写元素。
func (m *Matrix) Set(r, c int, v decimal.Decimal) {
	m.Data[r*m.Cols+c] = v
}

// Clone 深拷贝。
func (m Matrix) Clone() Matrix {
	data := make([]decimal.Decimal, len(m.Data))
	copy(data, m.Data)
	return Matrix{Rows: m.Rows, Cols: m.Cols, Data: data}
}

// MatrixError 指出矩阵哪一行不合规。
type MatrixError struct {
	Line     int
	Got      int
	Expected int
}

func (e *MatrixError) Error() string {
	return fmt.Sprintf("第 %d 行有 %d 个数，与第 1 行的 %d 个不一致", e.Line, e.Got, e.Expected)
}

// ParseMatrix 按行解析矩阵：行内用空格/制表/逗号/分号分隔，空行忽略。
// 行首行尾的方括号会被忽略，这样带括号的矩阵结果可以直接粘回来继续算。
func ParseMatrix(text string) (Matrix, error) {
	rows := make([][]decimal.Decimal, 0, 16)
	lineNo, total := 0, 0
	start := 0
	for i := 0; i <= len(text); i++ {
		if i < len(text) && text[i] != '\n' {
			continue
		}
		line := text[start:i]
		start = i + 1
		lineNo++
		fields := Split(line)
		if len(fields) == 0 {
			continue
		}
		row := make([]decimal.Decimal, 0, len(fields))
		for _, field := range fields {
			token := strings.Trim(field, "[]")
			if token == "" {
				continue
			}
			d, err := decimal.NewFromString(token)
			if err != nil {
				return Matrix{}, &ParseError{Index: len(row) + 1, Token: token}
			}
			row = append(row, d)
		}
		if len(row) == 0 {
			continue
		}
		if len(rows) > 0 && len(row) != len(rows[0]) {
			return Matrix{}, &MatrixError{Line: lineNo, Got: len(row), Expected: len(rows[0])}
		}
		rows = append(rows, row)
		total += len(row)
	}
	if len(rows) == 0 {
		return Matrix{}, ErrEmpty
	}

	matrix := Matrix{Rows: len(rows), Cols: len(rows[0]), Data: make([]decimal.Decimal, 0, total)}
	for _, row := range rows {
		matrix.Data = append(matrix.Data, row...)
	}
	return matrix, nil
}
