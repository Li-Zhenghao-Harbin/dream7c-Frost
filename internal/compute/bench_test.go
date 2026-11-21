package compute

import (
	"strings"
	"testing"

	"frost/internal/dataset"
)

func bigText(n int) string {
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = "123.456"
	}
	return strings.Join(parts, " ")
}

func BenchmarkParseAndSum50k(b *testing.B) {
	text := bigText(50_000)
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		values, err := dataset.ParseValues(text)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := Sum(values); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMatrixInverse20(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 20; i++ {
		for j := 0; j < 20; j++ {
			if i == j {
				sb.WriteString("4 ")
			} else {
				sb.WriteString("1 ")
			}
		}
		sb.WriteString("\n")
	}
	m, err := dataset.ParseMatrix(sb.String())
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := MatrixInverse(m); err != nil {
			b.Fatal(err)
		}
	}
}
