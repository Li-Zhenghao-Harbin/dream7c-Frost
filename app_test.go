package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shopspring/decimal"

	"frost/internal/compute"
	"frost/internal/model"
	"frost/internal/settings"
)

// newTestApp 用临时 APPDATA / USERPROFILE 造一份隔离设置，避免碰到真实配置与文档目录。
func newTestApp(t *testing.T) (*App, string) {
	t.Helper()
	root := t.TempDir()
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "appdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
	t.Setenv("USERPROFILE", root)

	cfg, err := settings.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.SetFolder(work); err != nil {
		t.Fatal(err)
	}
	return &App{cfg: cfg}, work
}

func TestSaveDocumentCreatesMissingFolder(t *testing.T) {
	a, work := newTestApp(t)
	if !a.FolderReady() {
		t.Fatal("工作目录应可用")
	}
	dir := filepath.Join(work, "数据", "2026")
	doc, err := a.SaveDocument(dir, "临时文件", "1 2 3", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "临时文件" || doc.Content != "1 2 3" {
		t.Fatalf("保存结果 %+v", doc)
	}
	if filepath.Dir(doc.Path) != dir {
		t.Fatalf("没有落在指定目录: %q", doc.Path)
	}
	if _, err := os.Stat(doc.Path); err != nil {
		t.Fatalf("文件没有落盘: %v", err)
	}

	second, err := a.SaveDocument(dir, "临时文件", "4 5", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != "临时文件 (2)" {
		t.Fatalf("重名应编号: %q", second.Name)
	}
}

func TestSaveDocumentRejectsMissingRoot(t *testing.T) {
	a, work := newTestApp(t)
	if err := os.RemoveAll(work); err != nil {
		t.Fatal(err)
	}
	if a.FolderReady() {
		t.Fatal("目录已删掉，不该报告可用")
	}
	if _, err := a.SaveDocument("", "临时文件", "1", "UTF-8"); err == nil {
		t.Fatal("目录不存在时应报错，不能写到进程当前目录")
	}
	if _, err := a.CreateTextFile(""); err == nil {
		t.Fatal("新建文件也应先要求重新选择目录")
	}
	boot := a.GetBootstrap()
	if boot.FolderReady {
		t.Fatal("Bootstrap 应带上目录不可用标记")
	}
}

func TestWriteFileRecreatesDeletedFolder(t *testing.T) {
	a, work := newTestApp(t)
	dir := filepath.Join(work, "归档")
	created, err := a.CreateTextFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	updated, err := a.WriteFile(created.Path, "9 8 7", created.Encoding)
	if err != nil {
		t.Fatalf("保存到被删掉的目录应直接建回来: %v", err)
	}
	if updated.Content != "9 8 7" {
		t.Fatalf("内容 = %q", updated.Content)
	}
	if _, err := os.Stat(created.Path); err != nil {
		t.Fatalf("文件没有落盘: %v", err)
	}
}

// 文件栏点开只看内容：json / xml 这类纯文本能读、能改名，后缀跟着新名字走。
func TestOpenAndRenameAnyTextFile(t *testing.T) {
	a, work := newTestApp(t)
	source := filepath.Join(work, "配置.json")
	body := "{\n  \"theme\": \"light\"\n}"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := a.ReadFile(source)
	if err != nil {
		t.Fatalf("json 应能按文本打开: %v", err)
	}
	if doc.Content != body || doc.Ext != ".json" {
		t.Fatalf("读取结果 %+v", doc)
	}

	renamed, err := a.RenameFile(source, "配置.xml")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(renamed.Path) != "配置.xml" || renamed.Ext != ".xml" {
		t.Fatalf("改名结果 %+v", renamed)
	}
	if renamed.Content != body {
		t.Fatalf("改名后内容应原样保留: %q", renamed.Content)
	}

	again, err := a.ReadFile(renamed.Path)
	if err != nil {
		t.Fatalf("改后缀后仍应能按文本打开: %v", err)
	}
	if again.Content != body {
		t.Fatalf("再次读取内容 = %q", again.Content)
	}

	files, err := a.ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "配置.xml" || files[0].Ext != ".xml" {
		t.Fatalf("文件栏应只剩改名后的文件: %+v", files)
	}
}

// 目录选择框的起点必须是真实存在的目录，否则 Windows 侧 SetFolder 会失败、
// 对话框弹不出来，用户点「选择文件夹」只会看到报错。
func TestDialogStartFolderFallsBackToExisting(t *testing.T) {
	a, work := newTestApp(t)
	if got := dialogStartFolder(a.settings().FolderPath); got != work {
		t.Fatalf("工作目录存在时应直接用它，得到 %q", got)
	}

	gone := filepath.Join(work, "已删除", "更深一层")
	if got := dialogStartFolder(gone); got != work {
		t.Fatalf("应回退到最近的已存在父目录 %q，得到 %q", work, got)
	}

	removed := filepath.Join(work, "整目录没了")
	if err := os.MkdirAll(removed, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(removed); err != nil {
		t.Fatal(err)
	}
	got := dialogStartFolder(filepath.Join(removed, "a", "b"))
	if got == "" {
		t.Fatal("找不到任何已存在目录时应回到用户主目录，不能返回空")
	}
	if info, err := os.Stat(got); err != nil || !info.IsDir() {
		t.Fatalf("回退结果必须是已存在的目录: %q", got)
	}
}

// 众数把「出现次数」放在结果下一行，标签本身保持「众数」。
func TestFormatResultModeNoteOnNewLine(t *testing.T) {
	result := compute.Result{
		Kind: "list",
		List: []decimal.Decimal{decimal.NewFromInt(2), decimal.NewFromInt(3)},
		Note: "（出现次数：2）",
	}
	got := formatResult(result, "众数", compute.Display{Separator: " ", Decimals: 15})
	if got.Text != "2 3\n（出现次数：2）" {
		t.Fatalf("Text = %q", got.Text)
	}
	if got.Label != "众数" || got.Detail != "" {
		t.Fatalf("Label = %q Detail = %q", got.Label, got.Detail)
	}
}

// 系统拖放落到文件栏子目录：复制进该目录，原文件保留。
func TestImportFilesIntoSubfolder(t *testing.T) {
	a, work := newTestApp(t)
	outside := t.TempDir()
	src := filepath.Join(outside, "拖入.md")
	if err := os.WriteFile(src, []byte("# 拖入"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(work, "资料")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	entries, err := a.ImportFiles(sub, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "拖入.md" || entries[0].Path != filepath.Join(sub, "拖入.md") {
		t.Fatalf("导入结果 = %+v", entries)
	}
	if data, err := os.ReadFile(src); err != nil || string(data) != "# 拖入" {
		t.Fatalf("原文件应保留: %q %v", data, err)
	}
	copied, err := os.ReadFile(filepath.Join(sub, "拖入.md"))
	if err != nil || string(copied) != "# 拖入" {
		t.Fatalf("副本内容 = %q %v", copied, err)
	}

	// 目录外路径收敛回工作目录根，不会写到别处。
	if _, err := a.ImportFiles(filepath.Join(outside, "不存在"), []string{src}); err != nil {
		t.Fatalf("无效子目录应回落到工作目录根: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "拖入.md")); err != nil {
		t.Fatalf("应复制到工作目录根: %v", err)
	}
}

// 分账绑定：群组落盘、结算、历史与统计都走配置目录，不碰工作目录。
func TestLedgerBindings(t *testing.T) {
	a, _ := newTestApp(t)
	groups := []model.LedgerGroup{
		{Name: "家", Members: []string{"张三", "李四", "王五"}},
		{Name: "同事", Members: []string{"赵六"}},
	}
	if _, err := a.SaveLedgerGroups(groups); err != nil {
		t.Fatal(err)
	}
	if got := a.GetLedger().Groups; len(got) != 2 || got[0].Name != "家" || len(got[0].Members) != 3 {
		t.Fatalf("群组 = %+v", got)
	}
	order := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "100", Count: 1, Shares: []int{0, 1, 2}}},
	}
	settlement, err := a.SettleLedgerOrder(order)
	if err != nil {
		t.Fatal(err)
	}
	if settlement.Total != "100.00" || settlement.Saved != 0 {
		t.Fatalf("只结算不应写历史: %+v", settlement)
	}
	saved, err := a.SaveLedgerSettlement(order, "2024-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Saved != 3 {
		t.Fatalf("保存条数 = %d", saved.Saved)
	}
	if entries := a.GetLedger().Entries; entries != 3 {
		t.Fatalf("历史条数 = %d", entries)
	}
	stats := a.LedgerStatistics("李四", "家", 2024, 0)
	if stats.Empty || stats.Total != "33.33" || len(stats.Records) != 1 {
		t.Fatalf("统计 = %+v", stats)
	}
	// 统计按群组看：成员下拉只列当前群组的人。
	if got := a.LedgerStatistics("李四", "家", 2024, 0).Members; len(got) != 3 || got[2] != "王五" {
		t.Fatalf("群组成员 = %+v", got)
	}
	if got := a.LedgerStatistics("赵六", "同事", 2024, 0).Members; len(got) != 1 || got[0] != "赵六" {
		t.Fatalf("同事成员 = %+v", got)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("APPDATA"), "dream7c Frost", "ledger.json")); err != nil {
		t.Fatalf("ledger.json 没有落盘: %v", err)
	}
}
