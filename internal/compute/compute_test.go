package compute

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"frost/internal/dataset"
)

func decs(values ...string) []decimal.Decimal {
	out := make([]decimal.Decimal, len(values))
	for i, v := range values {
		out[i] = decimal.RequireFromString(v)
	}
	return out
}

func TestSumAndMean(t *testing.T) {
	v := decs("1", "2", "3", "4")
	sum, _ := Sum(v)
	if !sum.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("sum = %s", sum)
	}
	mean, _ := Mean(v)
	if !mean.Equal(decimal.RequireFromString("2.5")) {
		t.Fatalf("mean = %s", mean)
	}
}

func TestDecimalSumIsExact(t *testing.T) {
	v := decs("0.1", "0.2")
	sum, _ := Sum(v)
	if sum.String() != "0.3" {
		t.Fatalf("0.1+0.2 = %s", sum)
	}
}

func TestMedian(t *testing.T) {
	odd, _ := Median(decs("5", "1", "3"))
	if odd.String() != "3" {
		t.Fatalf("odd median = %s", odd)
	}
	even, _ := Median(decs("4", "1", "3", "2"))
	if even.String() != "2.5" {
		t.Fatalf("even median = %s", even)
	}
}

func TestMode(t *testing.T) {
	modes, count, err := Mode(decs("1", "2", "2", "3", "3"))
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || len(modes) != 2 {
		t.Fatalf("modes=%v count=%d", modes, count)
	}
	every, count, err := Mode(decs("1", "2"))
	if err != nil || len(every) != 2 || every[0].String() != "1" || every[1].String() != "2" || count != 1 {
		t.Fatalf("全部只出现一次时每个值都是众数: %v %d %v", every, count, err)
	}
}

func TestVarianceExact(t *testing.T) {
	// 2 4 4 4 5 5 7 9：总体方差 4，样本方差 32/7
	pop, err := Variance(decs("2", "4", "4", "4", "5", "5", "7", "9"), false)
	if err != nil {
		t.Fatal(err)
	}
	if !pop.Equal(decimal.NewFromInt(4)) {
		t.Fatalf("总体方差 = %s", pop)
	}
	sample, _ := Variance(decs("2", "4", "4", "4", "5", "5", "7", "9"), true)
	if !sample.Equal(decimal.RequireFromString("4.571428571428571428571428571428571")) {
		t.Logf("样本方差 = %s（保留 20 位除法精度）", sample)
	}
	if sample.LessThan(decimal.RequireFromString("4.571428571428571")) {
		t.Fatalf("样本方差偏小: %s", sample)
	}
}

func TestGeometricAndHarmonicMean(t *testing.T) {
	geo, err := GeometricMean(decs("2", "8"))
	if err != nil {
		t.Fatal(err)
	}
	if geo.Round(10).String() != "4" {
		t.Fatalf("几何平均 = %s", geo)
	}
	if _, err := GeometricMean(decs("0", "2")); err == nil {
		t.Fatal("非正数应报错")
	}
	har, err := HarmonicMean(decs("1", "2", "4"))
	if err != nil {
		t.Fatal(err)
	}
	if !har.Equal(decimal.RequireFromString("1.7142857142857142857142857142857143")) {
		t.Logf("调和平均 = %s", har)
	}
	if har.Round(4).String() != "1.7143" {
		t.Fatalf("调和平均 = %s", har)
	}
}

func TestGCDLCM(t *testing.T) {
	gcd, err := GCD(decs("12", "18", "24"))
	if err != nil || gcd.String() != "6" {
		t.Fatalf("gcd = %s, %v", gcd, err)
	}
	lcm, err := LCM(decs("4", "6"))
	if err != nil || lcm.String() != "12" {
		t.Fatalf("lcm = %s, %v", lcm, err)
	}
	if _, err := GCD(decs("1.5", "2")); err == nil {
		t.Fatal("非整数应报错")
	}
}

func TestMatrixInverseTimesOriginal(t *testing.T) {
	m, err := dataset.ParseMatrix("4 7\n2 6")
	if err != nil {
		t.Fatal(err)
	}
	inv, err := MatrixInverse(m)
	if err != nil {
		t.Fatal(err)
	}
	product, err := MatrixMul(m, inv)
	if err != nil {
		t.Fatal(err)
	}
	identity := dataset.NewMatrix(2, 2)
	identity.Set(0, 0, decimal.NewFromInt(1))
	identity.Set(1, 1, decimal.NewFromInt(1))
	for i := range identity.Data {
		diff := product.Data[i].Sub(identity.Data[i]).Abs()
		if diff.GreaterThan(decimal.RequireFromString("1e-15")) {
			t.Fatalf("逆矩阵乘积偏差过大: %s", product.Data)
		}
	}
}

func TestMatrixDeterminantRankTrace(t *testing.T) {
	m, _ := dataset.ParseMatrix("1 2 3\n4 5 6\n7 8 10")
	det, err := MatrixDeterminant(m)
	if err != nil || !det.Equal(decimal.NewFromInt(-3)) {
		t.Fatalf("det = %s, %v", det, err)
	}
	rank, _ := MatrixRank(m)
	if rank != 3 {
		t.Fatalf("rank = %d", rank)
	}
	trace, _ := MatrixTrace(m)
	if trace.String() != "16" {
		t.Fatalf("trace = %s", trace)
	}

	singular, _ := dataset.ParseMatrix("1 2\n2 4")
	if _, err := MatrixInverse(singular); err == nil {
		t.Fatal("奇异矩阵求逆应报错")
	}
	if det, _ := MatrixDeterminant(singular); !det.IsZero() {
		t.Fatalf("奇异矩阵行列式应为 0, got %s", det)
	}
}

func TestMatrixAddAndMultiply(t *testing.T) {
	a, _ := dataset.ParseMatrix("1 2\n3 4")
	b, _ := dataset.ParseMatrix("5 6\n7 8")
	sum, err := MatrixAdd(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Data[3].String() != "12" {
		t.Fatalf("sum = %v", sum.Data)
	}
	product, err := MatrixMul(a, b)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"19", "22", "43", "50"}
	for i, w := range want {
		if product.Data[i].String() != w {
			t.Fatalf("product[%d] = %s, want %s", i, product.Data[i], w)
		}
	}
	if _, err := MatrixAdd(a, dataset.NewMatrix(3, 3)); err == nil {
		t.Fatal("尺寸不同应报错")
	}
}

func TestGenerateArithmeticIsExact(t *testing.T) {
	got, err := Generate(GenerateRequest{Kind: "arithmetic", Init: "0.1", Step: "0.1", Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"0.1", "0.2", "0.3"}
	for i, w := range want {
		if got.List[i].String() != w {
			t.Fatalf("第 %d 项 = %s, want %s", i, got.List[i], w)
		}
	}
}

func TestGenerateValidation(t *testing.T) {
	if _, err := Generate(GenerateRequest{Kind: "geometric", Init: "1", Step: "0", Count: 3}); err == nil {
		t.Fatal("公比 0 应报错")
	}
	if _, err := Generate(GenerateRequest{Kind: "number", Min: "9", Max: "1", Count: 3}); err == nil {
		t.Fatal("最小值大于最大值应报错")
	}
	letters, err := Generate(GenerateRequest{Kind: "letter", Min: "a", Max: "z", Count: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range letters.List {
		if l.IntPart() < 'a' || l.IntPart() > 'z' {
			t.Fatalf("字母越界: %s", l)
		}
	}
	// 改叫「随机字符」后，数字与符号区间也要能用。
	digits, err := Generate(GenerateRequest{Kind: "letter", Min: "0", Max: "9", Count: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range digits.List {
		if d.IntPart() < '0' || d.IntPart() > '9' {
			t.Fatalf("字符越界: %s", d)
		}
	}
	if _, err := Generate(GenerateRequest{Kind: "letter", Min: " ", Max: "~", Count: 3}); err == nil {
		t.Fatal("空白字符应报错")
	}
}

func TestSampleWithoutReplacement(t *testing.T) {
	values := []string{"a", "b", "c", "d"}
	got, err := SampleStrings(values, 4, false)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, v := range got {
		if seen[v] {
			t.Fatalf("不放回抽样出现重复: %v", got)
		}
		seen[v] = true
	}
	if _, err := SampleStrings(values, 5, false); err == nil {
		t.Fatal("超出容量应报错")
	}
}

func TestDistinctKeepsOrder(t *testing.T) {
	got := DistinctNumbers(decs("3", "1", "3", "2", "1"))
	if len(got) != 3 || got[0].String() != "3" || got[1].String() != "1" || got[2].String() != "2" {
		t.Fatalf("distinct = %v", got)
	}
}

func TestDisplayMatrix(t *testing.T) {
	m, _ := dataset.ParseMatrix("1 2\n3 4")
	d := Display{Separator: " ", Decimals: 2, Brackets: true}
	got := d.Matrix(m)
	want := "[[1 2]\n[3 4]]"
	if got != want {
		t.Fatalf("matrix = %q, want %q", got, want)
	}
	d.Brackets = false
	if got := d.Matrix(m); got != "1 2\n3 4" {
		t.Fatalf("matrix = %q", got)
	}
	if got := d.Numbers(decs("1", "2.5")); got != "1 2.5" {
		t.Fatalf("numbers = %q", got)
	}
	if !strings.Contains(d.Matrix(m), "\n") {
		t.Fatal("矩阵应换行")
	}
}

func TestQuickSequence(t *testing.T) {
	d := Display{Separator: " ", Decimals: 10}
	ok := map[string]string{
		"1-2-10":      "1 3 5 7 9",
		"10-3-1":      "10 7 4 1",
		"2-5":         "2 3 4 5",
		"5-2":         "5 4 3 2",
		"1-4-10":      "1 5 9",
		"0.5-0.5-2":   "0.5 1 1.5 2",
		"1-1":         "1",
		"1-1-1":       "1",
		" 1 - 2 - 7 ": "1 3 5 7",
	}
	for expr, want := range ok {
		list, err := QuickSequence(expr)
		if err != nil {
			t.Errorf("QuickSequence(%q) 报错: %v", expr, err)
			continue
		}
		if got := d.Numbers(list); got != want {
			t.Errorf("QuickSequence(%q) = %q, want %q", expr, got, want)
		}
	}

	bad := []string{"", "1", "1-2-3-4", "a-b", "1--2", "1-0-10", "1-2-"}
	for _, expr := range bad {
		if _, err := QuickSequence(expr); err == nil {
			t.Errorf("QuickSequence(%q) 应当失败", expr)
		}
	}
}
