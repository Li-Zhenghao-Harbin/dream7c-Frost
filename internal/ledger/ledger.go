// Package ledger 是「分账」的数据层：群组名单、结算与历史统计。
//
// 数值一律走 decimal；展示金额固定两位小数，支付者那一份用总额减其他人之和，
// 保证四舍五入之后仍然加得平。
//
// 一个群组就是一份独立的成员名单：订单先选群组，再在群组内选支付者与共享者。
// 历史只记「谁、哪天、付了多少」，不绑定群组，统计按人去重汇总。
package ledger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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
	// MaxMembers 是单个群组的成员上限，挡住误粘贴整列数据。
	MaxMembers = 200
	// MaxGroups 是群组数量上限。
	MaxGroups = 30
	// MaxLines 是单张订单的行数上限。
	MaxLines = 500
	// legacyGroupName 是旧版单群组数据迁移后的群组名。
	legacyGroupName = "群组 1"
)

type historyEntry struct {
	User  string `json:"user"`
	Date  string `json:"date"`
	Price string `json:"price"`
}

// readShape 兼容旧版：旧文件只有 members，没有 groups。
type readShape struct {
	Groups  []model.LedgerGroup `json:"groups"`
	Members []string            `json:"members"`
	History []historyEntry      `json:"history"`
}

type writeShape struct {
	Groups  []model.LedgerGroup `json:"groups"`
	History []historyEntry      `json:"history"`
}

// Store 是 ledger.json 的内存镜像；所有读写都经过 mu。
type Store struct {
	mu      sync.Mutex
	path    string
	groups  []model.LedgerGroup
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
	var shape readShape
	if err := json.Unmarshal(data, &shape); err != nil {
		s.warn = "分账数据损坏，已按空库处理：" + err.Error()
		return s, nil
	}
	groups, err := cleanGroups(shape.Groups)
	if err != nil {
		s.warn = "分账群组数据有问题：" + err.Error()
		groups = nil
	}
	// 旧版只有一个成员名单，迁移成一个同名群组，之后不再写回 members。
	if len(groups) == 0 && len(shape.Members) > 0 {
		if legacy, legacyErr := cleanMembers(shape.Members); legacyErr == nil && len(legacy) > 0 {
			groups = []model.LedgerGroup{{Name: legacyGroupName, Members: legacy}}
		}
	}
	s.groups = groups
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

// Data 是给前端的概览：群组、历史年份、记录条数。
func (s *Store) Data() model.LedgerData {
	s.mu.Lock()
	defer s.mu.Unlock()
	return model.LedgerData{
		Groups:  s.groupsLocked(),
		Years:   s.yearsLocked(),
		Entries: len(s.history),
	}
}

// SaveGroups 校验并覆盖全部群组；返回落盘后的完整数据。
func (s *Store) SaveGroups(groups []model.LedgerGroup) (model.LedgerData, error) {
	clean, err := cleanGroups(groups)
	if err != nil {
		return model.LedgerData{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups = clean
	if err := s.flushLocked(); err != nil {
		return model.LedgerData{}, err
	}
	return model.LedgerData{
		Groups:  s.groupsLocked(),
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

// SaveSettlement 结算后把每条 > 0 的应付记录按 date 追加进历史并落盘。
// date 为空或格式不对时用今天。
func (s *Store) SaveSettlement(order model.LedgerOrder, date string) (model.LedgerSettlement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	settlement, err := s.settleLocked(order)
	if err != nil {
		return model.LedgerSettlement{}, err
	}
	day := settlementDate(date)
	added := 0
	for _, row := range settlement.Rows {
		amount, err := num.Parse(row.Amount)
		if err != nil || !amount.IsPositive() {
			continue
		}
		s.history = append(s.history, historyEntry{User: row.Member, Date: day, Price: row.Amount})
		added++
	}
	if err := s.flushLocked(); err != nil {
		return model.LedgerSettlement{}, err
	}
	settlement.Saved = added
	return settlement, nil
}

// Statistics 汇总某成员某年（或某月）的支出，并给出某群组的成员分布。
// member 为空时回落到首位成员；group 为空或不存在时回落到第一个群组。
// year 为 0 表示全部年份（跨年汇总），year 为负时回落到最新年份，正数为指定年份。
// month 为 0 表示全年，此时按月汇总；month 为 1..12 时按月内每天汇总。
func (s *Store) Statistics(member, group string, year, month int) model.LedgerStats {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := model.LedgerStats{
		Members:    s.memberUnionLocked(),
		Groups:     s.groupNamesLocked(),
		Years:      s.yearsLocked(),
		Months:     make([]string, 12),
		Days:       make([]string, 31),
		Records:    []model.LedgerRecord{},
		Slices:     []model.LedgerSlice{},
		SliceTotal: money(decimal.Zero),
		Total:      money(decimal.Zero),
	}
	for i := range out.Months {
		out.Months[i] = money(decimal.Zero)
	}
	for i := range out.Days {
		out.Days[i] = money(decimal.Zero)
	}
	out.Group = s.pickGroupNameLocked(group)
	if len(out.Members) == 0 {
		out.Empty = true
		return out
	}
	if !contains(out.Members, member) {
		member = out.Members[0]
	}
	if year < 0 && len(out.Years) > 0 {
		year = out.Years[0]
	}
	if month < 0 || month > 12 {
		month = 0
	}
	out.Member = member
	out.Year = year
	out.Month = month
	if year < 0 || len(s.history) == 0 {
		out.Empty = true
		out.Slices = s.slicesLocked(out.Group, year, month)
		out.SliceTotal = slicesTotal(out.Slices)
		return out
	}

	// 群组切片与成员明细同一口径：同一年、同一月，只是人不同。
	groupMembers := s.membersLocked(out.Group)
	perMember := make(map[string]decimal.Decimal, len(groupMembers))
	for _, name := range groupMembers {
		perMember[name] = decimal.Zero
	}

	totals := make([]decimal.Decimal, 12)
	days := make([]decimal.Decimal, 31)
	yearTotals := make(map[int]decimal.Decimal, len(out.Years))
	sum := decimal.Zero
	records := make([]model.LedgerRecord, 0, 8)
	for _, entry := range s.history {
		y, m, d := splitDate(entry.Date)
		if (year > 0 && y != year) || m < 1 || m > 12 {
			continue
		}
		if month > 0 && m != month {
			continue
		}
		amount, err := num.Parse(entry.Price)
		if err != nil {
			continue
		}
		if _, ok := perMember[entry.User]; ok {
			perMember[entry.User] = perMember[entry.User].Add(amount)
		}
		if entry.User != member {
			continue
		}
		totals[m-1] = totals[m-1].Add(amount)
		if d >= 1 && d <= 31 {
			days[d-1] = days[d-1].Add(amount)
		}
		if year == 0 {
			yearTotals[y] = yearTotals[y].Add(amount)
		}
		sum = sum.Add(amount)
		records = append(records, model.LedgerRecord{Date: entry.Date, Member: entry.User, Amount: money(amount)})
	}

	slices := make([]model.LedgerSlice, 0, len(groupMembers))
	sliceSum := decimal.Zero
	for _, name := range groupMembers {
		amount := perMember[name]
		sliceSum = sliceSum.Add(amount)
		slices = append(slices, model.LedgerSlice{Member: name, Amount: money(amount)})
	}
	out.Slices = slices
	out.SliceTotal = money(sliceSum)
	sort.SliceStable(records, func(i, j int) bool { return records[i].Date > records[j].Date })

	for i, value := range totals {
		out.Months[i] = money(value)
	}
	for i, value := range days {
		out.Days[i] = money(value)
	}
	// 全部年份时补齐柱状图的年度序列：按年份升序，空年补 0。
	if year == 0 {
		ascending := append([]int(nil), out.Years...)
		sort.Ints(ascending)
		out.Yearly = make([]model.LedgerYear, 0, len(ascending))
		for _, y := range ascending {
			out.Yearly = append(out.Yearly, model.LedgerYear{Year: y, Amount: money(yearTotals[y])})
		}
	}
	out.Records = records
	out.Total = money(sum)
	out.Empty = len(records) == 0
	return out
}

// ------------------------------------------------------------ 内部实现

func (s *Store) settleLocked(order model.LedgerOrder) (model.LedgerSettlement, error) {
	group, ok := s.pickGroupLocked(order.Group)
	if !ok {
		if len(s.groups) == 0 {
			return model.LedgerSettlement{}, fmt.Errorf("还没有群组，请先在「群组」里新建一个")
		}
		if strings.TrimSpace(order.Group) == "" {
			return model.LedgerSettlement{}, fmt.Errorf("请选择群组")
		}
		return model.LedgerSettlement{}, fmt.Errorf("群组「%s」不存在，请重新选择", order.Group)
	}
	members := group.Members
	if len(members) == 0 {
		return model.LedgerSettlement{}, fmt.Errorf("群组「%s」还没有成员，请先在「群组」里添加", group.Name)
	}
	if order.Payer < 0 || order.Payer >= len(members) {
		return model.LedgerSettlement{}, fmt.Errorf("未选择支付者")
	}
	if len(order.Lines) == 0 {
		return model.LedgerSettlement{}, fmt.Errorf("订单不能为空")
	}
	if len(order.Lines) > MaxLines {
		return model.LedgerSettlement{}, fmt.Errorf("订单最多 %d 行", MaxLines)
	}

	costs := make([]decimal.Decimal, len(members))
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
		shares := validShares(line.Shares, len(members))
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
	payer := members[order.Payer]
	out := model.LedgerSettlement{
		Group: group.Name,
		Payer: payer,
		Total: money(total),
		Rows:  make([]model.LedgerRow, 0, len(members)),
	}
	var lines []string
	lines = append(lines, fmt.Sprintf("群组：%s；支付者：%s；总金额：%s", group.Name, payer, money(total)))

	// 取整误差按惯例由支付者吸收；只有极小金额把支付者算成负数时，
	// 才从份额最大的非支付者身上扣回，避免出现「-0.01」。
	rounded := make([]decimal.Decimal, len(members))
	for i := range costs {
		rounded[i] = costs[i].Round(2)
	}

	others := decimal.Zero
	for i := range members {
		if i == order.Payer {
			continue
		}
		others = others.Add(rounded[i])
	}
	if self := total.Sub(others); self.IsNegative() {
		need := self.Neg()
		for need.IsPositive() {
			target := -1
			max := decimal.Zero
			for i := range rounded {
				if i == order.Payer || !rounded[i].IsPositive() {
					continue
				}
				if rounded[i].GreaterThan(max) {
					max = rounded[i]
					target = i
				}
			}
			if target < 0 {
				break
			}
			take := rounded[target]
			if need.LessThan(take) {
				take = need
			}
			rounded[target] = rounded[target].Sub(take)
			others = others.Sub(take)
			need = need.Sub(take)
		}
	}

	for i, name := range members {
		if i == order.Payer {
			continue
		}
		amount := rounded[i]
		out.Rows = append(out.Rows, model.LedgerRow{Member: name, Amount: money(amount)})
		if amount.IsZero() {
			lines = append(lines, fmt.Sprintf("%s 无需支付", name))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s 向 %s 支付 %s", name, payer, money(amount)))
	}
	self := total.Sub(others)
	if self.IsNegative() {
		self = decimal.Zero
	}
	out.Rows = append(out.Rows, model.LedgerRow{Member: payer, Amount: money(self), Payer: true})
	if self.IsPositive() {
		lines = append(lines, fmt.Sprintf("%s（支付者）承担 %s", payer, money(self)))
	} else {
		lines = append(lines, fmt.Sprintf("%s（支付者）无需承担", payer))
	}
	out.Text = strings.Join(lines, "\n")
	return out, nil
}

// pickGroupLocked 按名称找群组；名称留空且只有一个群组时就用它。
func (s *Store) pickGroupLocked(name string) (model.LedgerGroup, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		if len(s.groups) == 1 {
			return s.groups[0], true
		}
		return model.LedgerGroup{}, false
	}
	for _, group := range s.groups {
		if group.Name == name {
			return group, true
		}
	}
	return model.LedgerGroup{}, false
}

// groupNamesLocked 是全部群组名，统计的群组下拉用它。
func (s *Store) groupNamesLocked() []string {
	out := make([]string, 0, len(s.groups))
	for _, group := range s.groups {
		out = append(out, group.Name)
	}
	return out
}

// pickGroupNameLocked 把空名/失效名收敛成第一个群组；没有群组时返回空串。
func (s *Store) pickGroupNameLocked(name string) string {
	if group, ok := s.pickGroupLocked(name); ok {
		return group.Name
	}
	if len(s.groups) > 0 {
		return s.groups[0].Name
	}
	return ""
}

// membersLocked 返回某群组的成员名单；群组不存在时返回 nil。
func (s *Store) membersLocked(name string) []string {
	if group, ok := s.pickGroupLocked(name); ok {
		return group.Members
	}
	return nil
}

// slicesLocked 给没有历史可算的情况返回一份全 0 的成员切片，保证饼图拿到的成员齐全。
func (s *Store) slicesLocked(name string, year, month int) []model.LedgerSlice {
	members := s.membersLocked(name)
	out := make([]model.LedgerSlice, 0, len(members))
	for _, member := range members {
		out = append(out, model.LedgerSlice{Member: member, Amount: money(decimal.Zero)})
	}
	return out
}

func slicesTotal(slices []model.LedgerSlice) string {
	sum := decimal.Zero
	for _, item := range slices {
		amount, err := num.Parse(item.Amount)
		if err != nil {
			continue
		}
		sum = sum.Add(amount)
	}
	return money(sum)
}

func (s *Store) groupsLocked() []model.LedgerGroup {
	out := make([]model.LedgerGroup, 0, len(s.groups))
	for _, group := range s.groups {
		out = append(out, model.LedgerGroup{
			Name:    group.Name,
			Members: append([]string{}, group.Members...),
		})
	}
	return out
}

// memberUnionLocked 是全部群组成员的并集（按首次出现顺序去重），统计的成员下拉用它。
func (s *Store) memberUnionLocked() []string {
	out := make([]string, 0, 8)
	seen := map[string]bool{}
	for _, group := range s.groups {
		for _, name := range group.Members {
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

func (s *Store) flushLocked() error {
	if s.path == "" {
		return nil
	}
	shape := writeShape{Groups: s.groups, History: s.history}
	if shape.Groups == nil {
		shape.Groups = []model.LedgerGroup{}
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
		year, _, _ := splitDate(entry.Date)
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

func cleanGroups(groups []model.LedgerGroup) ([]model.LedgerGroup, error) {
	if len(groups) > MaxGroups {
		return nil, fmt.Errorf("群组最多 %d 个", MaxGroups)
	}
	out := make([]model.LedgerGroup, 0, len(groups))
	seen := map[string]bool{}
	for _, raw := range groups {
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			return nil, fmt.Errorf("群组名称不能为空")
		}
		if seen[name] {
			return nil, fmt.Errorf("群组「%s」重名", name)
		}
		seen[name] = true
		members, err := cleanMembers(raw.Members)
		if err != nil {
			return nil, fmt.Errorf("群组「%s」：%w", name, err)
		}
		out = append(out, model.LedgerGroup{Name: name, Members: members})
	}
	return out, nil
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

// splitDate 拆出年、月、日；分隔符 / 与 - 都认。
// settlementDate 把前端选的结账日期规整成 YYYY-MM-DD；空值或格式不对时用今天。
func settlementDate(date string) string {
	if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(date)); err == nil {
		return parsed.Format("2006-01-02")
	}
	return time.Now().Format("2006-01-02")
}

func splitDate(date string) (int, int, int) {
	parts := strings.Split(strings.TrimSpace(strings.ReplaceAll(date, "/", "-")), "-")
	if len(parts) < 2 {
		return 0, 0, 0
	}
	year, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0
	}
	month, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0
	}
	day := 0
	if len(parts) > 2 {
		day, _ = strconv.Atoi(parts[2])
	}
	return year, month, day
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
