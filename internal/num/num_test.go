package num

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestDecimalArithmeticIsExact(t *testing.T) {
	a, _ := Parse("0.1")
	b, _ := Parse("0.2")
	if got := Format(a.Add(b), 15); got != "0.3" {
		t.Fatalf("0.1+0.2 = %s, want 0.3", got)
	}

	big, _ := Parse("10000000000000000") // 1e16
	one, _ := Parse("1")
	if got := Format(big.Add(one), 0); got != "10000000000000001" {
		t.Fatalf("1e16+1 = %s", got)
	}
}

func TestFormatTrimsZeros(t *testing.T) {
	cases := []struct {
		value  string
		places int
		want   string
	}{
		{"2", 15, "2"},
		{"2.5000", 15, "2.5"},
		{"0.333333333333333333", 5, "0.33333"},
		{"-0.0000001", 3, "0"},
		{"1.005", 2, "1.01"},
		{"1234567890123456", 0, "1234567890123456"},
	}
	for _, c := range cases {
		d := decimal.RequireFromString(c.value)
		if got := Format(d, c.places); got != c.want {
			t.Errorf("Format(%s,%d) = %s, want %s", c.value, c.places, got, c.want)
		}
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, err := Parse("1.2.3"); err == nil {
		t.Fatal("1.2.3 应当解析失败")
	}
	if _, err := Parse(""); err == nil {
		t.Fatal("空字符串应当解析失败")
	}
	if _, err := Parse("1e3"); err != nil {
		t.Fatalf("科学计数法应当可用: %v", err)
	}
}
