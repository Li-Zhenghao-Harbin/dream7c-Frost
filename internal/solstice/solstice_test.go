package solstice

import (
	"strings"
	"testing"
)

func run(t *testing.T, source string, in Input) Outcome {
	t.Helper()
	if in.Decimals == 0 {
		in.Decimals = 15
	}
	if in.Separator == "" {
		in.Separator = " "
	}
	outcome, err := Run(source, in)
	if err != nil {
		t.Fatalf("Run(%q): %v", source, err)
	}
	return outcome
}

func last(t *testing.T, source string, in Input) Step {
	t.Helper()
	outcome := run(t, source, in)
	if len(outcome.Steps) == 0 {
		t.Fatalf("没有步骤")
	}
	return outcome.Steps[len(outcome.Steps)-1]
}

func TestAggregates(t *testing.T) {
	cases := map[string]string{
		"sum 1 2 3":           "6",
		"sum 0.1 0.2":         "0.3",
		"prod 2 3 4":          "24",
		"max 1 9 3":           "9",
		"min 1 9 3":           "1",
		"mean 1 2 3 4":        "2.5",
		"median 5 1 3":        "3",
		"range 1 9":           "8",
		"var 2 4 4 4 5 5 7 9": "4",
		"sd 2 4 4 4 5 5 7 9":  "2",
		"count 1 2 3":         "3",
	}
	for source, want := range cases {
		step := last(t, source, Input{})
		if !step.OK {
			t.Fatalf("%s 失败: %s", source, step.Error)
		}
		if step.Text != want {
			t.Errorf("%s = %q, want %q", source, step.Text, want)
		}
	}
}

func TestElementwise(t *testing.T) {
	cases := map[string]string{
		"abs -1 -2": "1 2",
		"neg 1 -2":  "-1 2",
		"ceil 1.2":  "2",
		"floor 1.8": "1",
		"round 1.5": "2",
		"sqrt 9":    "3",
		"fac 5":     "120",
		"sin 30":    "0.5",
		"cos 60":    "0.5",
		"tan 45":    "1",
		"pow 2 10":  "1024",
		"mod 10 3":  "1",
		"perm 5 2":  "20",
		"comb 5 2":  "10",
		"gcd 12 18": "6",
		"lcm 4 6":   "12",
	}
	for source, want := range cases {
		step := last(t, source, Input{})
		if !step.OK {
			t.Fatalf("%s 失败: %s", source, step.Error)
		}
		if step.Text != want {
			t.Errorf("%s = %q, want %q", source, step.Text, want)
		}
	}
}

func TestFiltersAndModifiers(t *testing.T) {
	cases := map[string]string{
		"select 1 2 3 4 >2":       "3 4",
		"select 1 2 3 4 >=2":      "2 3 4",
		"select 1 2 3 4 <=2":      "1 2",
		"select 1 2 3 4 =<2":      "1 2",
		"select 1 2 3 4 <>2":      "1 3 4",
		"select 1 2 3 4 !=2":      "1 3 4",
		"select 1 2 2 3 distinct": "1 2 3",
		"select 1 2 3 4 2 *":      "1 2 3 4 2",
		"sort 3 1 2":              "1 2 3",
		"sort 3 1 2 reverse":      "3 2 1",
		"sort 3 1 3 1 distinct":   "1 3",
		"count 1 2 3 >1":          "2",
		"count 1 2 2 2 distinct":  "2",
	}
	for source, want := range cases {
		step := last(t, source, Input{})
		if !step.OK {
			t.Fatalf("%s 失败: %s", source, step.Error)
		}
		if step.Text != want {
			t.Errorf("%s = %q, want %q", source, step.Text, want)
		}
	}
}

func TestSplit(t *testing.T) {
	step := last(t, "split 1 2 3 4 by 2", Input{})
	if step.Text != "1 2\n3 4" {
		t.Fatalf("by 2 = %q", step.Text)
	}
	step = last(t, "split 1 2 3 4 5 into 2", Input{})
	if step.Text != "1 2 3\n4 5" {
		t.Fatalf("into 2 = %q", step.Text)
	}
	step = last(t, "split 1 2 3", Input{})
	if step.Text != "1 2 3" {
		t.Fatalf("default = %q", step.Text)
	}
}

func TestSourcesAndTargets(t *testing.T) {
	in := Input{Docs: [2]string{"1 2 3", "10 20"}, Active: 0}
	outcome := run(t, `sum from f2 \ sum from f1 \ sum from f`, in)
	if outcome.Steps[0].Text != "30" || outcome.Steps[1].Text != "6" {
		t.Fatalf("from 源取值错误: %+v", outcome.Steps)
	}
	// 写回 f1 后，后续命令读到的是新内容。
	outcome = run(t, `sum 1 2 to f1 \ sum from f1`, in)
	if outcome.Docs[0] != "3" {
		t.Fatalf("to f1 未写回: %q", outcome.Docs[0])
	}
	if outcome.Steps[1].Text != "3" {
		t.Fatalf("后续命令应读到新 f1: %q", outcome.Steps[1].Text)
	}
	// 链式 ans
	outcome = run(t, `sum 1 2 3 \ sum ans 10`, in)
	if outcome.Ans != "16" {
		t.Fatalf("ans = %q", outcome.Ans)
	}
	// from output
	outcome = run(t, `sum 4 5 \ count from output`, in)
	if outcome.Steps[1].Text != "1" {
		t.Fatalf("from output = %q", outcome.Steps[1].Text)
	}
}

func TestErrorsArePerCommand(t *testing.T) {
	outcome := run(t, `sumx 1 2 \ sum 1 2`, Input{})
	if outcome.Steps[0].OK || !strings.Contains(outcome.Steps[0].Error, "无法识别的操作") {
		t.Fatalf("第一条应报错: %+v", outcome.Steps[0])
	}
	if !outcome.Steps[1].OK {
		t.Fatalf("第二条应成功: %+v", outcome.Steps[1])
	}

	if step := last(t, "sum 1 abc", Input{}); step.OK || !strings.Contains(step.Error, "不是数字") {
		t.Fatalf("非法数字应报错: %+v", step)
	}
	if step := last(t, "sum from f9", Input{}); step.OK {
		t.Fatalf("未知来源应报错: %+v", step)
	}
	if step := last(t, "sum 1 2 by 2", Input{}); step.OK {
		t.Fatalf("by 只能用于 split: %+v", step)
	}
	if step := last(t, "sum", Input{}); step.OK {
		t.Fatalf("缺少数据应报错: %+v", step)
	}
	if step := last(t, "sum 1 2 >x", Input{}); step.OK {
		t.Fatalf("条件不是数字应报错: %+v", step)
	}
}

func TestConstantsAndAns(t *testing.T) {
	step := last(t, "round pi", Input{})
	if step.Text != "3" {
		t.Fatalf("pi = %q", step.Text)
	}
	step = last(t, "round ee", Input{})
	if step.Text != "3" {
		t.Fatalf("ee = %q", step.Text)
	}
	if step := last(t, "sum ans", Input{Ans: ""}); step.OK {
		t.Fatal("空 ans 应报错")
	}
	step = last(t, "sum ans 1", Input{Ans: "2 3"})
	if step.Text != "6" {
		t.Fatalf("ans 展开 = %q", step.Text)
	}
}

func TestSeparatorAffectsOutput(t *testing.T) {
	step := last(t, "sort 3 1 2", Input{Separator: ","})
	if step.Text != "1,2,3" {
		t.Fatalf("分隔符未生效: %q", step.Text)
	}
}
