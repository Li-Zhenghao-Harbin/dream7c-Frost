package dataset

import (
	"strings"
	"testing"
)

func TestSplitHandlesAllSeparators(t *testing.T) {
	got := Split("1 2\t3,4;5\n6\r\n7")
	want := []string{"1", "2", "3", "4", "5", "6", "7"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCountMatchesParse(t *testing.T) {
	text := " 1,2 , 3\n4 "
	if Count(text) != 4 {
		t.Fatalf("Count = %d", Count(text))
	}
	values, err := ParseValues(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 4 {
		t.Fatalf("ParseValues = %d 项", len(values))
	}
}

func TestParseValuesReportsPosition(t *testing.T) {
	_, err := ParseValues("1 2 abc")
	if err == nil || !strings.Contains(err.Error(), "第 3 项") {
		t.Fatalf("错误信息应指出第 3 项: %v", err)
	}
}

func TestParseMatrix(t *testing.T) {
	m, err := ParseMatrix("1 2 3\n4 5 6\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 2 || m.Cols != 3 {
		t.Fatalf("形状 %dx%d", m.Rows, m.Cols)
	}
	if m.At(1, 2).String() != "6" {
		t.Fatalf("m[1][2] = %s", m.At(1, 2))
	}
}

func TestParseMatrixRejectsRaggedRows(t *testing.T) {
	_, err := ParseMatrix("1 2\n3 4 5")
	if err == nil || !strings.Contains(err.Error(), "第 2 行") {
		t.Fatalf("应指出第 2 行不一致: %v", err)
	}
}

func TestCountLines(t *testing.T) {
	cases := map[string]int{"": 0, "a": 1, "a\nb": 2, "a\nb\n": 2}
	for text, want := range cases {
		if got := CountLines(text); got != want {
			t.Errorf("CountLines(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestParseMatrixIgnoresBrackets(t *testing.T) {
	m, err := ParseMatrix("[[1 2]\n[3 4]]")
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 2 || m.Cols != 2 {
		t.Fatalf("形状错误: %dx%d", m.Rows, m.Cols)
	}
	if m.At(1, 0).String() != "3" {
		t.Fatalf("值错误: %s", m.At(1, 0))
	}
}
