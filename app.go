package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"frost/internal/compute"
	"frost/internal/dataset"
	"frost/internal/ledger"
	"frost/internal/model"
	"frost/internal/num"
	"frost/internal/order"
	"frost/internal/paths"
	"frost/internal/settings"
	"frost/internal/solstice"
	"frost/internal/workspace"
)

// App 是 Wails 绑定的根对象。约定：前端只发意图，校验与落盘都在 Go 侧。
type App struct {
	ctx context.Context

	cfg      *settings.Manager
	ord      *order.Store
	led      *ledger.Store
	bootWarn string

	ledMu sync.Mutex

	saveMu  sync.Mutex
	dirty   atomic.Bool
	closing atomic.Bool
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg, err := settings.Load()
	if err != nil {
		a.bootWarn = "设置文件不可用：" + err.Error()
	}
	a.cfg = cfg
	if cfg != nil && cfg.Warning() != "" {
		a.bootWarn = joinWarnings(a.bootWarn, cfg.Warning())
	}
	ord, err := order.Load()
	if err != nil {
		a.bootWarn = joinWarnings(a.bootWarn, "文件顺序不可用："+err.Error())
	}
	a.ord = ord
	if led, err := ledger.Load(); err != nil {
		a.bootWarn = joinWarnings(a.bootWarn, "分账数据不可用："+err.Error())
	} else {
		a.led = led
		if led.Warning() != "" {
			a.bootWarn = joinWarnings(a.bootWarn, led.Warning())
		}
	}
}

func (a *App) domReady(ctx context.Context) {
	a.ctx = ctx
	// 显示前先把原生标题栏与窗口底色定下来，暗黑用户看不到白色边框。
	if a.cfg != nil {
		applyNativeTheme(ctx, a.cfg.Get().Theme)
	}
	// 先显示再最大化：窗口隐藏时调最大化会被随后的 Show 覆盖回普通尺寸。
	wailsruntime.WindowShow(ctx)
	wailsruntime.WindowMaximise(ctx)
}

func (a *App) shutdown(_ context.Context) {}

// SetWindowTheme 让原生标题栏与窗口底色跟着界面主题走：
// 暗黑模式下整扇窗口（含标题栏、缩放时露出的边框）都是深色。
func (a *App) SetWindowTheme(theme string) {
	if a.ctx == nil {
		return
	}
	applyNativeTheme(a.ctx, theme)
}

func applyNativeTheme(ctx context.Context, theme string) {
	if theme == settings.ThemeDark {
		wailsruntime.WindowSetDarkTheme(ctx)
		wailsruntime.WindowSetBackgroundColour(ctx, 0x14, 0x15, 0x1a, 255)
		return
	}
	wailsruntime.WindowSetLightTheme(ctx)
	wailsruntime.WindowSetBackgroundColour(ctx, 0xfa, 0xfa, 0xfd, 255)
}

// GetBootstrap 一次性返回启动上下文：版本、设置、字体、当前目录文件。
func (a *App) GetBootstrap() model.Bootstrap {
	cfg := a.settings()
	files, err := workspace.List(cfg.FolderPath)
	warning := a.bootWarn
	if err != nil {
		warning = joinWarnings(warning, err.Error())
	}
	folders, folderErr := workspace.ListFolders(cfg.FolderPath)
	if folderErr != nil {
		warning = joinWarnings(warning, folderErr.Error())
	}
	return model.Bootstrap{
		Version:     productVersion(),
		Settings:    cfg,
		Fonts:       fontChoices(),
		Files:       files,
		Folders:     folders,
		Order:       a.fileOrder(),
		Warning:     warning,
		FolderReady: workspace.FolderReady(cfg.FolderPath),
	}
}

// fileOrder 返回文件栏的手工顺序快照。
func (a *App) fileOrder() map[string][]string {
	if a.ord == nil {
		return map[string][]string{}
	}
	return a.ord.Snapshot()
}

// SetFileOrder 保存某个目录的手工顺序；前端已按新顺序排好，这里只负责落盘。
func (a *App) SetFileOrder(dir string, names []string) error {
	if a.ord == nil {
		return nil
	}
	return a.ord.Set(dir, names)
}

func (a *App) settings() model.Settings {
	if a.cfg == nil {
		return settings.Defaults()
	}
	return a.cfg.Get()
}

// FolderReady 报告工作目录是否可用：文件栏据此提示重新选择目录。
func (a *App) FolderReady() bool {
	return workspace.FolderReady(a.settings().FolderPath)
}

// ListFiles 重读工作目录。
func (a *App) ListFiles() ([]model.FileEntry, error) {
	return workspace.List(a.settings().FolderPath)
}

// ListFolders 返回工作目录下的全部子目录，供文件栏展示空文件夹。
func (a *App) ListFolders() ([]string, error) {
	return workspace.ListFolders(a.settings().FolderPath)
}

// CreateFolder 在指定目录（默认工作目录）下新建一个子文件夹。
func (a *App) CreateFolder(parent, name string) (string, error) {
	folder, err := workspace.ResolveFolderCreate(a.settings().FolderPath, parent)
	if err != nil {
		return "", err
	}
	return workspace.CreateFolder(folder, name)
}

// RenameFolder 重命名工作目录内的子文件夹，返回新路径。
func (a *App) RenameFolder(path, name string) (string, error) {
	target, err := a.folderTarget(path)
	if err != nil {
		return "", err
	}
	return workspace.RenameFolder(target, name)
}

// DuplicateFolder 递归复制一个子文件夹，返回副本路径。
func (a *App) DuplicateFolder(path string) (string, error) {
	target, err := a.folderTarget(path)
	if err != nil {
		return "", err
	}
	return workspace.DuplicateFolder(target)
}

// DeleteFolder 递归删除子文件夹；前端负责二次确认。
func (a *App) DeleteFolder(path string) error {
	target, err := a.folderTarget(path)
	if err != nil {
		return err
	}
	return workspace.DeleteFolder(target)
}

// folderTarget 把路径收敛到工作目录内的子文件夹：根目录与目录外路径一律拒绝。
func (a *App) folderTarget(path string) (string, error) {
	root := filepath.Clean(a.settings().FolderPath)
	target := filepath.Clean(strings.TrimSpace(path))
	if target == "" {
		return "", errors.New("没有指定文件夹")
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == "." || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("只能操作工作目录内的子文件夹")
	}
	info, statErr := os.Stat(target)
	if statErr != nil || !info.IsDir() {
		return "", fmt.Errorf("文件夹不存在: %s", filepath.Base(target))
	}
	return target, nil
}

// CreateTextFile 在指定目录（默认工作目录）直接建一个空 .txt，重名自动编号。
// 目标子目录被删掉时直接建出来，不因目录缺失把文件丢到其它地方。
func (a *App) CreateTextFile(dir string) (model.Document, error) {
	folder, err := workspace.ResolveFolderCreate(a.settings().FolderPath, dir)
	if err != nil {
		return model.Document{}, err
	}
	return workspace.CreateNumbered(folder, "新建文件", "")
}

// SaveDocument 保存一份还没有路径的文档（临时文件、Solstice 生成的结果）：
// 直接写进工作目录或当前子目录，目录不存在就建出来，重名自动编号。
// 只有显式的「另存为」才会弹系统对话框。
func (a *App) SaveDocument(dir, name, content, encoding string) (model.Document, error) {
	folder, err := workspace.ResolveFolderCreate(a.settings().FolderPath, dir)
	if err != nil {
		return model.Document{}, err
	}
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	return workspace.SaveNew(folder, name, content, encoding)
}

// ReadFile 读取文件内容；二进制文件由 workspace 统一拒绝。
func (a *App) ReadFile(path string) (model.Document, error) {
	return workspace.Read(path)
}

// WriteFile 保存文档，沿用读入时的编码。
func (a *App) WriteFile(path, content, encoding string) (model.Document, error) {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	return workspace.Write(path, content, encoding)
}

// textFilters 是系统对话框的过滤器：常用文本类型列全一点，也允许选任意文件。
// 能不能打开最终看内容（textio.Read 按 NUL 判定），不看扩展名。
func textFilters() []wailsruntime.FileFilter {
	return []wailsruntime.FileFilter{
		{
			DisplayName: "文本文件",
			Pattern: "*.txt;*.md;*.markdown;*.csv;*.tsv;*.json;*.jsonc;*.xml;*.yaml;*.yml;*.ini;" +
				"*.toml;*.log;*.html;*.htm;*.css;*.js;*.ts;*.go;*.py;*.java;*.c;*.h;*.cpp;*.sql;*.bat;*.sh;*.conf",
		},
		{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
	}
}

// PickOpenFile 选一个外部文件直接打开，原文件留在原地，保存也写回原路径。
func (a *App) PickOpenFile() (model.Document, error) {
	path, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:            "打开文件",
		DefaultDirectory: dialogStartFolder(a.settings().FolderPath),
		Filters:          textFilters(),
	})
	if err != nil || path == "" {
		return model.Document{}, err
	}
	return workspace.Read(path)
}

// RenameFile 改名。
// RenameFile 按完整文件名改名：name 里带上什么后缀就落什么后缀。
func (a *App) RenameFile(path, name string) (model.Document, error) {
	return workspace.Rename(path, name)
}

// DeleteFile 删除；前端负责二次确认。
func (a *App) DeleteFile(path string) error {
	return workspace.Delete(path)
}

// MoveFile 把文件拖进另一个文件夹；目标目录被收敛回工作目录内。
func (a *App) MoveFile(path, dir string) (model.Document, error) {
	target := workspace.ResolveFolder(a.settings().FolderPath, dir)
	return workspace.Move(path, target)
}

// DuplicateFile 复制副本。
func (a *App) DuplicateFile(path string) (model.Document, error) {
	return workspace.Duplicate(path)
}

// ImportFiles 把窗口外拖进来的文件（或文件夹）复制到文件栏落点目录。
// paths 由系统拖放事件给出；dir 收敛回工作目录内的子文件夹。
func (a *App) ImportFiles(dir string, paths []string) ([]model.FileEntry, error) {
	folder := workspace.ResolveFolder(a.settings().FolderPath, dir)
	if !workspace.FolderReady(folder) {
		return nil, errors.New("目标文件夹不存在")
	}
	return workspace.ImportFiles(folder, paths)
}

// ChooseFolder 选工作目录。
func (a *App) ChooseFolder() (string, error) {
	path, err := wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:            "选择工作目录",
		DefaultDirectory: dialogStartFolder(a.settings().FolderPath),
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, nil
}

// dialogStartFolder 给目录选择框一个真实存在的起点。
//
// Windows 的 IFileDialog 在 SetFolder 收到不存在的路径时会直接失败，
// 对话框根本弹不出来；工作目录被删掉后正好会踩到，于是「选择文件夹」看起来
// 只会反复报错。这里沿父级往上找第一个还在的目录，都没有就落到用户主目录。
func dialogStartFolder(folder string) string {
	for candidate := strings.TrimSpace(folder); candidate != ""; candidate = filepath.Dir(candidate) {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			break
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}

// ChooseSavePath 另存为：只返回目标路径，写盘仍走 SaveAs。
func (a *App) ChooseSavePath(defaultName string) (string, error) {
	defaultName = strings.TrimSpace(defaultName)
	if defaultName == "" {
		defaultName = "未命名" + workspace.Ext
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:                "另存为",
		DefaultDirectory:     dialogStartFolder(a.settings().FolderPath),
		DefaultFilename:      defaultName,
		Filters:              textFilters(),
		CanCreateDirectories: true,
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, nil
}

// SaveAs 写到用户选定的路径。
func (a *App) SaveAs(path, content, encoding string) (model.Document, error) {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	return workspace.SaveAs(path, content, encoding)
}

// SaveSettings 保存整份设置。
func (a *App) SaveSettings(next model.Settings) (model.Settings, error) {
	if a.cfg == nil {
		return next, errors.New("设置不可用")
	}
	return a.cfg.Save(next)
}

// ResetFolder 把工作目录恢复为默认位置。
func (a *App) ResetFolder() (model.Settings, error) {
	folder, err := paths.DefaultWorkspace()
	if err != nil {
		return a.settings(), err
	}
	if a.cfg == nil {
		return a.settings(), errors.New("设置不可用")
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return a.settings(), fmt.Errorf("无法创建工作目录: %w", err)
	}
	return a.cfg.SetFolder(folder)
}

// AnalyzeText 统计字符、行、数据项数。
func (a *App) AnalyzeText(text string) model.TextStats {
	stats := model.TextStats{
		Chars: utf8.RuneCountInString(text),
		Lines: dataset.CountLines(text),
	}
	// 2 MB 以上跳过逐项解析，避免每次按键都卡一次。
	if len(text) > 2<<20 {
		stats.Items = -1
		return stats
	}
	stats.Items = dataset.Count(text)
	_, err := dataset.ParseValues(text)
	stats.Numeric = err == nil
	return stats
}

// FormulaRequest 是公式调用的入参。
type FormulaRequest struct {
	Op string `json:"op"`
	A  string `json:"a"`
	B  string `json:"b"`
}

// ComputeFormula 执行公式/矩阵操作。
func (a *App) ComputeFormula(req FormulaRequest) (model.ComputeResult, error) {
	spec, ok := compute.Lookup(req.Op)
	if !ok {
		return model.ComputeResult{}, fmt.Errorf("未知的操作 %q", req.Op)
	}
	display := a.display()

	var (
		result compute.Result
		err    error
	)
	switch spec.Group {
	case compute.GroupValues:
		values, parseErr := dataset.ParseValues(req.A)
		if parseErr != nil {
			return model.ComputeResult{}, parseErr
		}
		result, err = compute.RunValues(req.Op, values)
	case compute.GroupMatrix:
		matrix, parseErr := dataset.ParseMatrix(req.A)
		if parseErr != nil {
			return model.ComputeResult{}, parseErr
		}
		result, err = compute.RunMatrices(req.Op, matrix, dataset.Matrix{})
	case compute.GroupMatrix2:
		if req.Op == "mscalar" {
			values, parseErr := dataset.ParseValues(req.A)
			if parseErr != nil || len(values) != 1 {
				return model.ComputeResult{}, errors.New("数乘的第一个参数必须是单个数字")
			}
			scalar := dataset.Matrix{Rows: 1, Cols: 1, Data: values[:1]}
			matrix, parseErr := dataset.ParseMatrix(req.B)
			if parseErr != nil {
				return model.ComputeResult{}, parseErr
			}
			result, err = compute.RunMatrices(req.Op, scalar, matrix)
			break
		}
		left, parseErr := dataset.ParseMatrix(req.A)
		if parseErr != nil {
			return model.ComputeResult{}, parseErr
		}
		right, parseErr := dataset.ParseMatrix(req.B)
		if parseErr != nil {
			return model.ComputeResult{}, parseErr
		}
		result, err = compute.RunMatrices(req.Op, left, right)
	}
	if err != nil {
		return model.ComputeResult{OK: false, Label: spec.Label, Detail: err.Error()}, nil
	}
	return formatResult(result, spec.Label, display), nil
}

// GenerateRequest 是「生成数据」的入参。
type GenerateRequest struct {
	Kind   string `json:"kind"`
	Min    string `json:"min"`
	Max    string `json:"max"`
	Count  int    `json:"count"`
	Text   string `json:"text"`
	Init   string `json:"init"`
	Step   string `json:"step"`
	Value  string `json:"value"`
	Rows   int    `json:"rows"`
	Cols   int    `json:"cols"`
	Square bool   `json:"square"`
}

// GenerateData 生成随机数、数列或矩阵。
func (a *App) GenerateData(req GenerateRequest) (model.ComputeResult, error) {
	display := a.display()
	generated, err := compute.Generate(compute.GenerateRequest{
		Kind:   req.Kind,
		Min:    req.Min,
		Max:    req.Max,
		Count:  req.Count,
		Text:   req.Text,
		Init:   req.Init,
		Step:   req.Step,
		Value:  req.Value,
		Rows:   req.Rows,
		Cols:   req.Cols,
		Square: req.Square,
	})
	if err != nil {
		return model.ComputeResult{OK: false, Detail: err.Error()}, nil
	}

	switch generated.Kind {
	case "list":
		return model.ComputeResult{
			OK:     true,
			Label:  "生成数据",
			Kind:   "list",
			Text:   display.Numbers(generated.List),
			Values: formatAll(generated.List, display.Decimals),
		}, nil
	case "letters":
		return model.ComputeResult{
			OK:    true,
			Label: "随机字符",
			Kind:  "list",
			Text:  display.Letters(generated.List),
		}, nil
	case "matrix":
		return model.ComputeResult{
			OK:    true,
			Label: "生成矩阵",
			Kind:  "matrix",
			Text:  display.Matrix(generated.Matrix),
		}, nil
	default:
		return model.ComputeResult{OK: true, Label: "生成数据", Kind: "text", Text: generated.Text}, nil
	}
}

// QuickGenerate 把编辑区里的「起-止」或「起-步长-止」展开成数列，供 Alt+Enter 直接替换。
func (a *App) QuickGenerate(text string) (model.ComputeResult, error) {
	list, err := compute.QuickSequence(text)
	if err != nil {
		return model.ComputeResult{OK: false, Label: "快速生成", Detail: err.Error()}, nil
	}
	display := a.display()
	return model.ComputeResult{
		OK:     true,
		Label:  "快速生成",
		Kind:   "list",
		Text:   display.Numbers(list),
		Values: formatAll(list, display.Decimals),
	}, nil
}

// SampleRequest 是抽样入参。
type SampleRequest struct {
	Text   string `json:"text"`
	Size   int    `json:"size"`
	Repeat bool   `json:"repeat"`
}

// SampleData 随机抽样（按字符串处理，不要求数值）。
func (a *App) SampleData(req SampleRequest) (model.ComputeResult, error) {
	values := dataset.Split(req.Text)
	sampled, err := compute.SampleStrings(values, req.Size, req.Repeat)
	if err != nil {
		return model.ComputeResult{OK: false, Label: "随机抽样", Detail: err.Error()}, nil
	}
	display := a.display()
	return model.ComputeResult{
		OK:    true,
		Label: "随机抽样",
		Kind:  "list",
		Text:  display.Strings(sampled),
	}, nil
}

// TransformRequest 是排序/去重入参。
type TransformRequest struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

// TransformData 排序、逆序、乱序、去重。
func (a *App) TransformData(req TransformRequest) (model.ComputeResult, error) {
	display := a.display()
	switch req.Op {
	case "sortasc", "sortdesc", "distinct":
		values, err := dataset.ParseValues(req.Text)
		if err != nil {
			return model.ComputeResult{OK: false, Detail: err.Error()}, nil
		}
		var result []string
		switch req.Op {
		case "sortasc":
			result = formatAll(compute.SortNumbers(values, false), display.Decimals)
			return model.ComputeResult{OK: true, Label: "升序排序", Kind: "list", Text: display.Strings(result), Values: result}, nil
		case "sortdesc":
			result = formatAll(compute.SortNumbers(values, true), display.Decimals)
			return model.ComputeResult{OK: true, Label: "降序排序", Kind: "list", Text: display.Strings(result), Values: result}, nil
		default:
			result = formatAll(compute.DistinctNumbers(values), display.Decimals)
			return model.ComputeResult{OK: true, Label: "删除重复", Kind: "list", Text: display.Strings(result), Values: result}, nil
		}
	case "reverse":
		values := dataset.Split(req.Text)
		for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
			values[i], values[j] = values[j], values[i]
		}
		return model.ComputeResult{OK: true, Label: "逆序", Kind: "list", Text: display.Strings(values)}, nil
	case "shuffle":
		values := compute.ShuffleStrings(dataset.Split(req.Text))
		return model.ComputeResult{OK: true, Label: "乱序", Kind: "list", Text: display.Strings(values)}, nil
	default:
		return model.ComputeResult{}, fmt.Errorf("未知的数据操作 %q", req.Op)
	}
}

// SolsticeRequest 是脚本执行入参。
type SolsticeRequest struct {
	Source string   `json:"source"`
	Docs   []string `json:"docs"`
	Active int      `json:"active"`
	Output string   `json:"output"`
	Ans    string   `json:"ans"`
}

// SolsticeResultPayload 是脚本结果，文档被改写时一并回传。
type SolsticeResultPayload struct {
	Steps  []model.SolsticeStep `json:"steps"`
	Docs   []string             `json:"docs"`
	Output string               `json:"output"`
	Ans    string               `json:"ans"`
	Error  string               `json:"error"`
}

// RunSolstice 执行 Solstice 脚本。
func (a *App) RunSolstice(req SolsticeRequest) (SolsticeResultPayload, error) {
	if strings.TrimSpace(req.Source) == "" {
		return SolsticeResultPayload{Error: "脚本是空的"}, nil
	}
	var docs [2]string
	for i := 0; i < 2 && i < len(req.Docs); i++ {
		docs[i] = req.Docs[i]
	}
	display := a.display()
	outcome, err := solstice.Run(req.Source, solstice.Input{
		Docs:      docs,
		Active:    req.Active,
		Output:    req.Output,
		Ans:       req.Ans,
		Decimals:  display.Decimals,
		Separator: display.Separator,
	})
	if err != nil {
		return SolsticeResultPayload{Error: err.Error()}, nil
	}

	steps := make([]model.SolsticeStep, len(outcome.Steps))
	for i, step := range outcome.Steps {
		steps[i] = model.SolsticeStep{
			Command: step.Command,
			OK:      step.OK,
			Error:   step.Error,
			Label:   step.Label,
			Target:  step.Target,
			Kind:    step.Kind,
			Text:    step.Text,
			Ans:     step.Ans,
		}
	}
	return SolsticeResultPayload{
		Steps:  steps,
		Docs:   []string{outcome.Docs[0], outcome.Docs[1]},
		Output: outcome.Output,
		Ans:    outcome.Ans,
	}, nil
}

// RevealInExplorer 在资源管理器里选中文件。
func (a *App) RevealInExplorer(path string) error {
	cmd := exec.Command("explorer", "/select,"+path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开资源管理器: %w", err)
	}
	return nil
}

// OpenExternal 只允许 http/https。
func (a *App) OpenExternal(url string) {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		wailsruntime.BrowserOpenURL(a.ctx, url)
	}
}

// ClipboardText 读剪贴板。
func (a *App) ClipboardText() string {
	text, _ := wailsruntime.ClipboardGetText(a.ctx)
	return text
}

// SetClipboardText 写剪贴板。
func (a *App) SetClipboardText(text string) {
	wailsruntime.ClipboardSetText(a.ctx, text)
}

// SetDirty 由前端同步「是否有未保存改动」，供关闭守卫判断。
func (a *App) SetDirty(value bool) {
	a.dirty.Store(value)
}

// beforeClose 装到 OnBeforeClose：有未保存改动时先问前端。
func (a *App) beforeClose(_ context.Context) bool {
	if a.closing.Load() || !a.dirty.Load() {
		return false
	}
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "app:close-request")
	}
	return true
}

// ForceClose 由前端在确认放弃改动后调用。
func (a *App) ForceClose() {
	a.closing.Store(true)
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

// Quit 直接退出（无未保存改动时）。
func (a *App) Quit() {
	a.ForceClose()
}

// FolderName 返回目录的显示名，用于底栏。
func (a *App) FolderName(folder string) string {
	return filepath.Base(folder)
}

// ---------------------------------------------------------------- 分账

// ledgerStore 惰性加载：测试与首次调用都不依赖 startup。
func (a *App) ledgerStore() *ledger.Store {
	a.ledMu.Lock()
	defer a.ledMu.Unlock()
	if a.led == nil {
		store, err := ledger.Load()
		if err != nil || store == nil {
			store, _ = ledger.Open("")
		}
		a.led = store
	}
	return a.led
}

// GetLedger 返回成员名单与历史概览。
func (a *App) GetLedger() model.LedgerData {
	return a.ledgerStore().Data()
}

// SaveLedgerGroups 保存全部群组（名称 + 各自成员）。
func (a *App) SaveLedgerGroups(groups []model.LedgerGroup) (model.LedgerData, error) {
	return a.ledgerStore().SaveGroups(groups)
}

// SettleLedgerOrder 只结算不写历史。
func (a *App) SettleLedgerOrder(order model.LedgerOrder) (model.LedgerSettlement, error) {
	return a.ledgerStore().Settle(order)
}

// SaveLedgerSettlement 结算并写历史；订单带 id 时整批覆盖那一张，date 为空或格式不对时用今天。
func (a *App) SaveLedgerSettlement(order model.LedgerOrder, date string) (model.LedgerSettlement, error) {
	return a.ledgerStore().SaveSettlement(order, date)
}

// LedgerOrderDetail 返回统计里点开某条记录时的订单详情。
func (a *App) LedgerOrderDetail(id string) (model.LedgerOrderDetail, error) {
	return a.ledgerStore().Order(id)
}

// DeleteLedgerOrder 删掉一张订单与它的全部历史记录。
func (a *App) DeleteLedgerOrder(id string) (model.LedgerData, error) {
	return a.ledgerStore().DeleteOrder(id)
}

// LedgerStatistics 汇总某成员某年（month 为 0 表示全年）的支出明细，
// 同时给出某群组各成员的分布（饼图用）。
func (a *App) LedgerStatistics(member, group string, year, month int) model.LedgerStats {
	return a.ledgerStore().Statistics(member, group, year, month)
}

func (a *App) display() compute.Display {
	cfg := a.settings()
	return compute.Display{
		Separator: cfg.GenerateSeparator,
		Brackets:  cfg.MatrixWithBrackets,
		Decimals:  num.Clamp(cfg.DecimalPlaces),
	}
}

func formatResult(result compute.Result, label string, display compute.Display) model.ComputeResult {
	switch result.Kind {
	case "number":
		text := num.Format(result.Number, display.Decimals)
		return model.ComputeResult{OK: true, Label: label, Kind: "number", Text: text, Values: []string{text}, Detail: result.Note}
	case "list":
		// 列表结果的补充说明（如众数的出现次数）另起一行，标签保持干净。
		text := display.Numbers(result.List)
		if result.Note != "" {
			text += "\n" + result.Note
		}
		return model.ComputeResult{
			OK:     true,
			Label:  label,
			Kind:   "list",
			Text:   text,
			Values: formatAll(result.List, display.Decimals),
		}
	case "matrix":
		return model.ComputeResult{OK: true, Label: label, Kind: "matrix", Text: display.Matrix(result.Matrix)}
	default:
		return model.ComputeResult{OK: true, Label: label, Kind: "text", Text: result.Note}
	}
}

func formatAll(values []decimal.Decimal, places int) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = num.Format(v, places)
	}
	return out
}

func joinWarnings(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	default:
		return a + "；" + b
	}
}
