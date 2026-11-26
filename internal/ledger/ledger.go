// Package ledger 是「分账」的数据层：成员名单、结算与历史统计。
//
// 数值一律走 decimal；展示金额固定两位小数，支付者那一份用总额减其他人之和，
// 保证四舍五入之后仍然加得平。
package ledger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"frost/internal/model"
	"frost/internal/num"
	"frost/internal/paths"
	"frost/internal/textio"
)

const (
	// MaxMembers 是成员名单上限，挡住误粘贴整列数据。
	MaxMembers = 200
	// MaxLines 是单张订单的行数上限。
	MaxLines = 500
)

type historyEntry struct {
	User  string `json:"user"`
	Date  string `json:"date"`
	Price string `json:"price"`
}

type fileShape struct {
	Members []string       `json:"members"`
	History []historyEntry `json:"history"`
}

// Store 是 ledger.json 的内存镜像；所有写操作都经过 mu。
type Store struct {
	mu      sync.Mutex
	path    string
	members []string
	history []historyEntry
	warn    string
}

// Load 从配置目录读入；文件不存在视为空库。
func Load() (*Store, error) {
	path, err := paths.LedgerFile()
	if err != nil {
		return &Store{}, err
	}
	return Open(path)
}

// Open 读取指定路径，供测试与显式路径使用。
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		s.warn = "分账数据不可用：" + err.Error()
		return s, nil
	}
	var shape fileShape
	if err := json.Unmarshal(data, &shape); err != nil {
		s.warn = "分账数据损坏，已按空库处理：" + err.Error()
		return s, nil
	}
	s.members, _ = cleanMembers(shape.Members)
	s.history = append([]historyEntry(nil), shape.History...)
	return s, nil
}

// Warning 返回读取阶段的问题；空串表示一切正常。
func (s *Store) Warning() string {
	if s == nil {
		return ""
	}
	return s.warn
}

// Data 是给前端的概览：成员、历史年份、记录条数。
func (s *Store) Data() model.LedgerData {
	s.mu.Lock()
	defer s.mu.Unlock()
	return model.LedgerData{
		Members: append([]string(nil), s.members...),
		Years:   s.yearsLocked(),
		Entries: len(s.history),
	}
}

// SaveMembers 校验并覆盖成员名单；返回落盘后的完整数据。
func (s *Store) SaveMembers(names []string) (model.LedgerData, error) {
	clean, err := cleanMembers(names)
	if err != nil {
		return model.LedgerData{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members = clean
	if err := s.flushLocked(); err != nil {
		return model.LedgerData{}, err
	}
	return model.LedgerData{
		Members: append([]string(nil), s.members...),
		Years:   s.yearsLocked(),
		Entries: len(s.history),
	}, nil
}

// Settle 只计算不落盘。
func (s *Store) Settle(order model.LedgerOrder) (model.LedgerSettlement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settleLocked(order)
}

// SaveSettlement 结算后把每条 > 0 的应付记录追加进历史并落盘。
func (s *Store) SaveSettlement(order model.LedgerOrder) (model.LedgerSettlement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	settlement, err := s.settleLocked(order)
	if err != nil {
		return model.LedgerSettlement{}, err
	}
	today := time.Now().Format("2006-01-02")
	added := 0
	for _, row := range settlement.Rows {
		amount, err := num.Parse(row.Amount)
		if err != nil || !amount.IsPositive() {
			continue
		}
		s.history = append(s.history, historyEntry{User: row.Member, Date: today, Price: row.Amount})
		added++
	}
	if err := s.flushLocked(); err != nil {
		return model.LedgerSettlement{}, err
	}
	settlement.Saved = added
	return settlement, nil
}

// Statistics 汇总某成员某年的 12 个月支出；member/year 为空时回落到首位成员与最新年份。
func (s *Store) Statistics(member string, year int) model.LedgerStats {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := model.LedgerStats{
		Members: append([]string(nil), s.members...),
		Years:   s.yearsLocked(),
		Months:  make([]string, 12),
		Total:   money(decimal.Zero),
	}
	for i := range out.Months {
		out.Months[i] = money(decimal.Zero)
	}
	if len(s.members) == 0 {
		out.Empty = true
		return out
	}
	if !contains(s.members, member) {
		member = s.members[0]
	}
	if year <= 0 && len(out.Years) > 0 {
		year = out.Years[0]
	}
	out.Member = member
	out.Year = year
	if len(s.history) == 0 || year <= 0 {
		out.Empty = true
		return out
	}

	totals := make([]decimal.Decimal, 12)
	for _, entry := range s.history {
		if entry.User != member {
			continue
		}
		y, m := splitDate(entry.Date)
		if y != year || m < 1 || m > 12 {
			continue
		}
		amount, err := num.Parse(entry.Price)
		if err != nil {
			continue
		}
		totals[m-1] = totals[m-1].Add(amount)
	}
	sum := decimal.Zero
	for i, value := range totals {
		out.Months[i] = money(value)
		sum = sum.Add(value)
	}
	out.Total = money(sum)
	out.Empty = false
	return out
}

// ------------------------------------------------------------ 内部实现

func (s *Store) settleLocked(order model.LedgerOrder) (model.LedgerSettlement, error) {
	if len(s.members) == 0 {
		return model.LedgerSettlement{}, fmt.Errorf("群组不能为空，请先在「群组」里添加成员")
	}
	if order.Payer < 0 || order.Payer >= len(s.members) {
		return model.LedgerSettlement{}, fmt.Errorf("未选择支付者")
	}
	if len(order.Lines) == 0 {
		return model.LedgerSettlement{}, fmt.Errorf("订单不能为空")
	}
	if len(order.Lines) > MaxLines {
		return model.LedgerSettlement{}, fmt.Errorf("订单最多 %d 行", MaxLines)
	}

	costs := make([]decimal.Decimal, len(s.members))
	totalRaw := decimal.Zero
	for i, line := range order.Lines {
		amount, err := num.Parse(line.Price)
		if err != nil {
			return model.LedgerSettlement{}, fmt.Errorf("第 %d 行价格不是数字", i+1)
		}
		if amount.IsNegative() {
			return model.LedgerSettlement{}, fmt.Errorf("第 %d 行价格不能为负", i+1)
		}
		if line.Count < 0 {
			return model.LedgerSettlement{}, fmt.Errorf("第 %d 行数目不能为负", i+1)
		}
		shares := validShares(line.Shares, len(s.members))
		if len(shares) == 0 {
			return model.LedgerSettlement{}, fmt.Errorf("第 %d 行还没有选择共享者", i+1)
		}
		lineTotal := amount.Mul(decimal.NewFromInt(int64(line.Count)))
		totalRaw = totalRaw.Add(lineTotal)
		each := lineTotal.Div(decimal.NewFromInt(int64(len(shares))))
		for _, index := range shares {
			costs[index] = costs[index].Add(each)
		}
	}

	total := totalRaw.Round(2)
	payer := s.members[order.Payer]
	out := model.LedgerSettlement{
		Payer: payer,
		Total: money(total),
		Rows:  make([]model.LedgerRow, 0, len(s.members)),
	}
	var lines []string
	lines = append(lines, fmt.Sprintf("支付者：%s；总金额：%s", payer, money(total)))

	others := decimal.Zero
	for i, name := range s.members {
		if i == order.Payer {
			continue
		}
		amount := costs[i].Round(2)
		others = others.Add(amount)
		out.Rows = append(out.Rows, model.LedgerRow{Member: name, Amount: money(amount)})
		if amount.IsZero() {
			lines = append(lines, fmt.Sprintf("%s 无需支付", name))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s 向 %s 支付 %s", name, payer, money(amount)))
	}
	self := total.Sub(others)
	out.Rows = append(out.Rows, model.LedgerRow{Member: payer, Amount: money(self), Payer: true})
	if self.IsPositive() {
		lines = append(lines, fmt.Sprintf("%s（支付者）承担 %s", payer, money(self)))
	} else {
		lines = append(lines, fmt.Sprintf("%s（支付者）无需承担", payer))
	}
	out.Text = strings.Join(lines, "\n")
	return out, nil
}

func (s *Store) flushLocked() error {
	if s.path == "" {
		return nil
	}
	shape := fileShape{Members: s.members, History: s.history}
	if shape.Members == nil {
		shape.Members = []string{}
	}
	if shape.History == nil {
		shape.History = []historyEntry{}
	}
	data, err := json.MarshalIndent(shape, "", "  ")
	if err != nil {
		return fmt.Errorf("保存分账数据失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("保存分账数据失败: %w", err)
	}
	if err := textio.WriteAtomic(s.path, append(data, '\n')); err != nil {
		return fmt.Errorf("保存分账数据失败: %w", err)
	}
	return nil
}

func (s *Store) yearsLocked() []int {
	seen := map[int]bool{}
	for _, entry := range s.history {
		year, _ := splitDate(entry.Date)
		if year > 0 {
			seen[year] = true
		}
	}
	years := make([]int, 0, len(seen))
	for year := range seen {
		years = append(years, year)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	return years
}

func cleanMembers(names []string) ([]string, error) {
	out := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if seen[name] {
			return nil, fmt.Errorf("成员「%s」重复", name)
		}
		seen[name] = true
		out = append(out, name)
	}
	if len(out) > MaxMembers {
		return nil, fmt.Errorf("成员最多 %d 人", MaxMembers)
	}
	return out, nil
}

func validShares(shares []int, size int) []int {
	out := make([]int, 0, len(shares))
	seen := map[int]bool{}
	for _, index := range shares {
		if index < 0 || index >= size || seen[index] {
			continue
		}
		seen[index] = true
		out = append(out, index)
	}
	return out
}

func splitDate(date string) (int, int) {
	var year, month int
	if _, err := fmt.Sscanf(strings.ReplaceAll(date, "/", "-"), "%d-%d", &year, &month); err != nil {
		return 0, 0
	}
	return year, month
}

func money(value decimal.Decimal) string {
	return value.Round(2).StringFixed(2)
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
