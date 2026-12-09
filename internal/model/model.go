// Package model 定义跨层数据结构：前端拿到的形状就写在这里，别处不再另造。
package model

// FileEntry 是工作目录里的一个文件。
// Name 是完整文件名（含扩展名），Ext 是小写扩展名（含点），文件栏直接显示 Name。
type FileEntry struct {
	Name     string `json:"name"`
	Ext      string `json:"ext"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Created  string `json:"created"`
	Modified string `json:"modified"`
}

// Document 是一份已读入内存的文档。
// Name 是主名（不含扩展名），Ext 是原文件的扩展名；标签只显示主名，属性面板显示 Name+Ext。
type Document struct {
	Name     string `json:"name"`
	Ext      string `json:"ext"`
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
	Size     int64  `json:"size"`
	Created  string `json:"created"`
	Modified string `json:"modified"`
}

// Settings 是全部用户可配置项。字段名与 settings.json 一致。
type Settings struct {
	Theme              string `json:"theme"`
	FolderPath         string `json:"folderPath"`
	FontFamily         string `json:"fontFamily"`
	FontSize           int    `json:"fontSize"`
	TextColor          string `json:"textColor"`
	BackgroundColor    string `json:"backgroundColor"`
	WordWrap           bool   `json:"wordWrap"`
	DecimalPlaces      int    `json:"decimalPlaces"`
	GenerateSeparator  string `json:"generateSeparator"`
	MatrixWithBrackets bool   `json:"matrixWithBrackets"`
}

// Bootstrap 是启动时一次性返回的上下文。
// Order 是文件栏里手工拖出来的顺序：小写目录 → 文件名列表。
// Folders 是工作目录下的全部子目录（绝对路径），用来把空文件夹也画进文件树。
type Bootstrap struct {
	Version  string              `json:"version"`
	Settings Settings            `json:"settings"`
	Fonts    []string            `json:"fonts"`
	Files    []FileEntry         `json:"files"`
	Folders  []string            `json:"folders"`
	Order    map[string][]string `json:"order"`
	Warning  string              `json:"warning"`
	// FolderReady 表示工作目录当前存在且可读；false 时文件栏提示重新选择。
	FolderReady bool `json:"folderReady"`
}

// TextStats 是编辑区状态栏用的统计。
type TextStats struct {
	Chars   int  `json:"chars"`
	Lines   int  `json:"lines"`
	Items   int  `json:"items"`
	Numeric bool `json:"numeric"`
}

// ComputeResult 是公式/数据操作统一的结果形状。
// Kind 取 number / list / matrix / text；Text 已是可直接显示的字符串。
type ComputeResult struct {
	OK     bool     `json:"ok"`
	Label  string   `json:"label"`
	Kind   string   `json:"kind"`
	Text   string   `json:"text"`
	Values []string `json:"values"`
	Detail string   `json:"detail"`
}

// SolsticeStep 是一条 Solstice 命令的执行结果。
type SolsticeStep struct {
	Command string `json:"command"`
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Label   string `json:"label"`
	Target  string `json:"target"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Ans     string `json:"ans"`
}

// SolsticeResult 是一整段脚本的执行结果。
type SolsticeResult struct {
	OK    bool           `json:"ok"`
	Steps []SolsticeStep `json:"steps"`
	Ans   string         `json:"ans"`
	Error string         `json:"error"`
}

// ---------------------------------------------------------------- 分账

// LedgerLine 是订单里的一行：名称、单价、数量与共享成员下标。
type LedgerLine struct {
	Name   string `json:"name"`
	Price  string `json:"price"`
	Count  int    `json:"count"`
	Shares []int  `json:"shares"`
}

// LedgerGroup 是一个群组：名称 + 自己的成员名单。
type LedgerGroup struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// LedgerOrder 是一次结算的输入：群组、支付者下标与全部行。
// Payer 是群组成员里的下标，与全局成员无关。
// ID 非空表示这是在改一张已入历史的订单：保存时整批覆盖，而不是再追加一份。
type LedgerOrder struct {
	ID    string       `json:"id"`
	Group string       `json:"group"`
	Payer int          `json:"payer"`
	Lines []LedgerLine `json:"lines"`
}

// LedgerRow 是结算结果里一位成员的应付金额；Payer 为真时表示支付者本人。
type LedgerRow struct {
	Member string `json:"member"`
	Amount string `json:"amount"`
	Payer  bool   `json:"payer"`
}

// LedgerSettlement 是结算结果：总金额、每人应付、可直接复制的文本、落盘条数。
type LedgerSettlement struct {
	Group string      `json:"group"`
	Payer string      `json:"payer"`
	Total string      `json:"total"`
	Rows  []LedgerRow `json:"rows"`
	Text  string      `json:"text"`
	Saved int         `json:"saved"`
}

// LedgerData 是全部群组与历史概览。
type LedgerData struct {
	Groups  []LedgerGroup `json:"groups"`
	Years   []int         `json:"years"`
	Entries int           `json:"entries"`
}

// LedgerRecord 是统计明细里的一条历史记录；Order 指向产生它的订单。
type LedgerRecord struct {
	Date   string `json:"date"`
	Member string `json:"member"`
	Amount string `json:"amount"`
	Order  string `json:"order"`
}

// LedgerOrderLine 是订单详情里的一行；共享者存名字，群组后来改名或删人也能看懂原订单。
type LedgerOrderLine struct {
	Name   string   `json:"name"`
	Price  string   `json:"price"`
	Count  int      `json:"count"`
	Shares []string `json:"shares"`
}

// LedgerOrderDetail 是统计里点开某条记录看到的订单详情。
// Legacy 为真表示这条记录来自旧版本（没有商品明细），只能删除、无法编辑。
type LedgerOrderDetail struct {
	ID     string            `json:"id"`
	Date   string            `json:"date"`
	Group  string            `json:"group"`
	Payer  string            `json:"payer"`
	Total  string            `json:"total"`
	Lines  []LedgerOrderLine `json:"lines"`
	Rows   []LedgerRow       `json:"rows"`
	Legacy bool              `json:"legacy"`
}

// LedgerSlice 是饼图里的一块：某个成员在当前筛选范围内的支出。
type LedgerSlice struct {
	Member string `json:"member"`
	Amount string `json:"amount"`
}

// LedgerYear 是「全部年份」视图里某一年该成员的支出合计，给柱状图用。
type LedgerYear struct {
	Year   int    `json:"year"`
	Amount string `json:"amount"`
}

// LedgerStats 是某群组某成员某段时间的统计：Month 为 0 表示全年，此时 Days 为空。
// Months 固定 12 项；Days 固定 31 项，只在选了月份时填充。
// Group + Slices 是同一筛选口径下该群组各成员的分布，给饼图用。
// Yearly 只在 Year 为 0（全部年份）时填充，按年份升序。
type LedgerStats struct {
	// Members 是当前群组的成员：统计按群组看，成员下拉只列这些人。
	Members    []string       `json:"members"`
	Groups     []string       `json:"groups"`
	Years      []int          `json:"years"`
	Member     string         `json:"member"`
	Group      string         `json:"group"`
	Year       int            `json:"year"`
	Month      int            `json:"month"`
	Months     []string       `json:"months"`
	Days       []string       `json:"days"`
	Yearly     []LedgerYear   `json:"yearly"`
	Records    []LedgerRecord `json:"records"`
	Slices     []LedgerSlice  `json:"slices"`
	SliceTotal string         `json:"sliceTotal"`
	Total      string         `json:"total"`
	Empty      bool           `json:"empty"`
}
