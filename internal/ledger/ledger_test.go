package ledger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"frost/internal/model"
	"frost/internal/num"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func seedGroups(t *testing.T, store *Store) {
	t.Helper()
	_, err := store.SaveGroups([]model.LedgerGroup{
		{Name: "家", Members: []string{"张三", "李四", "王五"}},
		{Name: "同事", Members: []string{"赵六", "钱七"}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSaveGroupsRejectsBlanksAndDuplicates(t *testing.T) {
	store := openTemp(t)
	cases := [][]model.LedgerGroup{
		{{Name: "  ", Members: []string{"张三"}}},
		{{Name: "家", Members: []string{"张三"}}, {Name: " 家 ", Members: []string{"李四"}}},
		{{Name: "家", Members: []string{"张三", " 张三 "}}},
	}
	for i, groups := range cases {
		if _, err := store.SaveGroups(groups); err == nil {
			t.Fatalf("第 %d 组非法群组没有报错", i+1)
		}
	}

	data, err := store.SaveGroups([]model.LedgerGroup{
		{Name: " 家 ", Members: []string{" 张三 ", "", "李四"}},
		{Name: "空群组"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Groups) != 2 || data.Groups[0].Name != "家" || len(data.Groups[0].Members) != 2 {
		t.Fatalf("群组 = %+v", data.Groups)
	}
	if data.Groups[1].Members == nil {
		t.Fatal("空群组的成员应为空数组而不是 null")
	}

	reloaded, err := Open(store.path)
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.Data().Groups
	if len(got) != 2 || got[1].Name != "空群组" || len(got[0].Members) != 2 {
		t.Fatalf("落盘后群组 = %+v", got)
	}
}

func TestSettleUsesSelectedGroup(t *testing.T) {
	store := openTemp(t)
	seedGroups(t, store)

	lines := []model.LedgerLine{{Name: "咖啡", Price: "30", Count: 1, Shares: []int{0, 1}}}
	settlement, err := store.Settle(model.LedgerOrder{Group: "同事", Payer: 1, Lines: lines})
	if err != nil {
		t.Fatal(err)
	}
	if settlement.Group != "同事" || settlement.Payer != "钱七" || settlement.Total != "30.00" {
		t.Fatalf("结算 = %+v", settlement)
	}
	if len(settlement.Rows) != 2 {
		t.Fatalf("行数 = %d，应按群组人数", len(settlement.Rows))
	}
	for _, row := range settlement.Rows {
		if row.Member != "赵六" && row.Member != "钱七" {
			t.Fatalf("结算混进了别的群组成员: %+v", row)
		}
	}

	// 只有一个群组时允许不写名称，多个群组时必须选。
	if _, err := store.Settle(model.LedgerOrder{Payer: 0, Lines: lines}); err == nil {
		t.Fatal("多群组未指定群组应报错")
	}
	if _, err := store.Settle(model.LedgerOrder{Group: "不存在", Payer: 0, Lines: lines}); err == nil {
		t.Fatal("不存在的群组应报错")
	}
}

func TestSettleSplitsAndBalances(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四", "王五"}}}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{
			{Name: "火锅", Price: "100", Count: 1, Shares: []int{0, 1, 2}},
			{Name: "打车", Price: "60", Count: 1, Shares: []int{0, 1}},
		},
	}
	settlement, err := store.Settle(order)
	if err != nil {
		t.Fatal(err)
	}
	if settlement.Total != "160.00" || settlement.Payer != "张三" {
		t.Fatalf("总额/支付者 = %s %s", settlement.Total, settlement.Payer)
	}
	want := map[string]string{"李四": "63.33", "王五": "33.33", "张三": "63.34"}
	if len(settlement.Rows) != 3 {
		t.Fatalf("行数 = %d", len(settlement.Rows))
	}
	for _, row := range settlement.Rows {
		if want[row.Member] != row.Amount {
			t.Fatalf("%s 应付 = %s, 期望 %s", row.Member, row.Amount, want[row.Member])
		}
		if row.Payer != (row.Member == "张三") {
			t.Fatalf("支付者标记错误: %+v", row)
		}
	}
	if settlement.Text == "" {
		t.Fatal("结算文本为空")
	}
}

func TestSettleValidation(t *testing.T) {
	store := openTemp(t)
	line := []model.LedgerLine{{Price: "1", Count: 1, Shares: []int{0}}}
	if _, err := store.Settle(model.LedgerOrder{Payer: 0, Lines: line}); err == nil {
		t.Fatal("没有群组应报错")
	}
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "空群组"}, {Name: "家", Members: []string{"张三", "李四"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Settle(model.LedgerOrder{Group: "空群组", Payer: 0, Lines: line}); err == nil {
		t.Fatal("空群组应报错")
	}
	cases := []model.LedgerOrder{
		{Group: "家", Payer: -1, Lines: line},
		{Group: "家", Payer: 0},
		{Group: "家", Payer: 0, Lines: []model.LedgerLine{{Price: "abc", Count: 1, Shares: []int{0}}}},
		{Group: "家", Payer: 0, Lines: []model.LedgerLine{{Price: "10", Count: 1}}},
		{Group: "家", Payer: 0, Lines: []model.LedgerLine{{Price: "10", Count: -1, Shares: []int{0}}}},
	}
	for i, order := range cases {
		if _, err := store.Settle(order); err == nil {
			t.Fatalf("第 %d 种非法订单没有报错", i+1)
		}
	}
}

func TestSaveSettlementAppendsHistoryAndStats(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四"}}}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "100", Count: 1, Shares: []int{0, 1}}},
	}
	settlement, err := store.SaveSettlement(order, "")
	if err != nil {
		t.Fatal(err)
	}
	if settlement.Saved != 2 {
		t.Fatalf("保存条数 = %d", settlement.Saved)
	}
	if got := store.Data().Entries; got != 2 {
		t.Fatalf("历史条数 = %d", got)
	}

	// 换一个年份塞几条历史，验证年份列表、月度/日汇总与明细顺序。
	store.mu.Lock()
	store.history = append(store.history,
		historyEntry{User: "李四", Date: "2024-03-08", Price: "50"},
		historyEntry{User: "李四", Date: "2024-03-20", Price: "25"},
		historyEntry{User: "李四", Date: "2024-04-01", Price: "10"},
		historyEntry{User: "张三", Date: "2024-03-20", Price: "99"},
	)
	if err := store.flushLocked(); err != nil {
		t.Fatal(err)
	}
	store.mu.Unlock()

	stats := store.Statistics("李四", "家", 2024, 0)
	if stats.Empty || stats.Total != "85.00" || stats.Months[2] != "75.00" || stats.Months[3] != "10.00" {
		t.Fatalf("全年统计 = %+v", stats)
	}
	if stats.Month != 0 || len(stats.Records) != 3 {
		t.Fatalf("全年明细 = %+v", stats.Records)
	}
	if stats.Records[0].Date != "2024-04-01" || stats.Records[2].Date != "2024-03-08" {
		t.Fatalf("明细应按日期倒序: %+v", stats.Records)
	}
	if len(stats.Years) != 2 || stats.Years[0] != time.Now().Year() {
		t.Fatalf("年份 = %+v", stats.Years)
	}

	// year = 0 是「全部年份」：跨年按月汇总，明细含所有年份。
	all := store.Statistics("李四", "家", 0, 0)
	if all.Year != 0 || all.Empty || len(all.Records) != 4 || all.Total != "135.00" {
		t.Fatalf("全部年份统计 = %+v", all)
	}
	if all.Months[2] == "0.00" || all.Months[3] != "10.00" {
		t.Fatalf("全部年份的按月汇总 = %+v", all.Months)
	}
	if all.Records[0].Date != time.Now().Format("2006-01-02") {
		t.Fatalf("全部年份明细应按日期倒序: %+v", all.Records)
	}
	if len(all.Yearly) != 2 || all.Yearly[0].Year != 2024 || all.Yearly[0].Amount != "85.00" {
		t.Fatalf("年度序列 = %+v", all.Yearly)
	}
	if all.Yearly[1].Year != time.Now().Year() || all.Yearly[1].Amount != "50.00" {
		t.Fatalf("年度序列（今年）= %+v", all.Yearly)
	}
	if got := store.Statistics("李四", "家", 2024, 0); len(got.Yearly) != 0 {
		t.Fatalf("指定年份不应给 Yearly: %+v", got.Yearly)
	}

	march := store.Statistics("李四", "家", 2024, 3)
	if march.Total != "75.00" || len(march.Records) != 2 {
		t.Fatalf("三月统计 = %+v", march)
	}
	if march.Days[7] != "50.00" || march.Days[19] != "25.00" || march.Days[0] != "0.00" {
		t.Fatalf("按日汇总 = %+v", march.Days)
	}

	// 月份越界按全年处理；没有记录的月份判空。
	if got := store.Statistics("李四", "家", 2024, 99); got.Month != 0 || got.Total != "85.00" {
		t.Fatalf("越界月份 = %+v", got)
	}
	if got := store.Statistics("李四", "家", 2024, 6); !got.Empty || got.Total != "0.00" {
		t.Fatalf("空月份 = %+v", got)
	}

	reloaded, err := Open(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Statistics("李四", "家", 2024, 0); got.Total != "85.00" {
		t.Fatalf("重载后统计 = %s", got.Total)
	}
	if got := reloaded.Data().Groups; len(got) != 1 || len(got[0].Members) != 2 {
		t.Fatalf("重载后群组 = %+v", got)
	}
}

// 统计按群组看：成员下拉只列当前群组的人，换群组就换成它的人。
func TestStatisticsMembersFollowGroup(t *testing.T) {
	store := openTemp(t)
	seedGroups(t, store)

	home := store.Statistics("", "", 0, 0)
	want := []string{"张三", "李四", "王五"}
	if home.Group != "家" || len(home.Members) != len(want) {
		t.Fatalf("默认群组成员 = %+v", home.Members)
	}
	for i, name := range want {
		if home.Members[i] != name {
			t.Fatalf("默认群组成员 = %+v", home.Members)
		}
	}

	office := store.Statistics("", "同事", 0, 0)
	if len(office.Members) != 2 || office.Members[0] != "赵六" || office.Members[1] != "钱七" {
		t.Fatalf("同事群组成员 = %+v", office.Members)
	}
	// 成员不属于该群组时回落到它的首位成员。
	if got := store.Statistics("张三", "同事", 0, 0); got.Member != "赵六" {
		t.Fatalf("群外成员应回落: %s", got.Member)
	}
}

// 订单与柱状图的明细只算当前群组：别的群组的订单不会混进来。
func TestStatisticsFiltersRecordsByGroup(t *testing.T) {
	store := openTemp(t)
	seedGroups(t, store)
	// 张三在两个群组里都有订单，明细必须按群组分清。
	home := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "60", Count: 1, Shares: []int{0, 1}}},
	}
	if _, err := store.SaveSettlement(home, "2024-03-02"); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.groups[1].Members = append(store.groups[1].Members, "张三")
	store.mu.Unlock()
	office := model.LedgerOrder{
		Group: "同事",
		Payer: 2,
		Lines: []model.LedgerLine{{Name: "咖啡", Price: "40", Count: 1, Shares: []int{0, 2}}},
	}
	if _, err := store.SaveSettlement(office, "2024-03-05"); err != nil {
		t.Fatal(err)
	}

	got := store.Statistics("张三", "家", 0, 0)
	if got.Total != "30.00" || len(got.Records) != 1 || got.Records[0].Date != "2024-03-02" {
		t.Fatalf("家的明细 = %+v", got)
	}
	if got.Yearly[0].Amount != "30.00" {
		t.Fatalf("家的年度 = %+v", got.Yearly)
	}

	got = store.Statistics("张三", "同事", 0, 0)
	if got.Total != "20.00" || len(got.Records) != 1 || got.Records[0].Date != "2024-03-05" {
		t.Fatalf("同事的明细 = %+v", got)
	}
	if got.Yearly[0].Amount != "20.00" {
		t.Fatalf("同事的年度 = %+v", got.Yearly)
	}
}

// 统计的群组切片：只算该群组成员，口径与年份/月份一致。
func TestStatisticsGroupSlices(t *testing.T) {
	store := openTemp(t)
	seedGroups(t, store)
	store.mu.Lock()
	store.history = []historyEntry{
		{User: "张三", Date: "2024-03-01", Price: "30"},
		{User: "李四", Date: "2024-03-02", Price: "10"},
		{User: "赵六", Date: "2024-03-03", Price: "60"},
		{User: "张三", Date: "2024-04-01", Price: "5"},
	}
	store.mu.Unlock()

	stats := store.Statistics("张三", "家", 2024, 3)
	if stats.Group != "家" || stats.SliceTotal != "40.00" || len(stats.Slices) != 3 {
		t.Fatalf("三月群组分布 = %+v", stats)
	}
	want := map[string]string{"张三": "30.00", "李四": "10.00", "王五": "0.00"}
	for _, item := range stats.Slices {
		if want[item.Member] != item.Amount {
			t.Fatalf("切片 %s = %s，期望 %s", item.Member, item.Amount, want[item.Member])
		}
	}

	// 换群组：只保留该组成员，赵六属于「同事」。
	office := store.Statistics("赵六", "同事", 2024, 3)
	if office.SliceTotal != "60.00" || len(office.Slices) != 2 {
		t.Fatalf("同事群组分布 = %+v", office)
	}
	// 群组名留空 / 不存在时回落到第一个群组。
	if got := store.Statistics("张三", "", 2024, 3); got.Group != "家" {
		t.Fatalf("空群组应回落到第一个: %s", got.Group)
	}
	if got := store.Statistics("张三", "没有这个组", 2024, 3); got.Group != "家" {
		t.Fatalf("未知群组应回落到第一个: %s", got.Group)
	}
}

// 极小金额时取整可能把支付者算成负数，结算必须钳到 0 且仍然加得平。
func TestSettleKeepsPayerNonNegative(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四", "王五", "赵六"}}}); err != nil {
		t.Fatal(err)
	}
	settlement, err := store.Settle(model.LedgerOrder{
		Group: "家",
		Payer: 3,
		Lines: []model.LedgerLine{{Name: "糖", Price: "0.02", Count: 1, Shares: []int{0, 1, 2}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := decimal.Zero
	for _, row := range settlement.Rows {
		amount, err := num.Parse(row.Amount)
		if err != nil {
			t.Fatal(err)
		}
		if amount.IsNegative() {
			t.Fatalf("%s 出现负数应付: %s", row.Member, row.Amount)
		}
		sum = sum.Add(amount)
	}
	if !sum.Equal(decimal.RequireFromString(settlement.Total)) {
		t.Fatalf("各行相加 %s != 总额 %s", sum, settlement.Total)
	}
}

func TestLegacyMembersMigrateToGroup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	legacy := `{"members":["张三","李四"],"history":[{"user":"李四","date":"2024-05-01","price":"12.50"}]}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	data := store.Data()
	if len(data.Groups) != 1 || data.Groups[0].Name != legacyGroupName || len(data.Groups[0].Members) != 2 {
		t.Fatalf("迁移后群组 = %+v", data.Groups)
	}
	if data.Entries != 1 {
		t.Fatalf("历史条数 = %d", data.Entries)
	}
	// 再存一次就只剩 groups，旧字段不再出现。
	if _, err := store.SaveGroups(data.Groups); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"members"`) && !strings.Contains(string(raw), `"groups"`) {
		t.Fatalf("旧字段没有迁走: %s", raw)
	}
}

func TestCorruptFileFallsBackToEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if store.Warning() == "" {
		t.Fatal("损坏文件应给出 warning")
	}
	if len(store.Data().Groups) != 0 {
		t.Fatal("损坏文件应按空库处理")
	}
}

func TestSaveSettlementUsesGivenDate(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四"}}}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "100", Count: 1, Shares: []int{0, 1}}},
	}
	if _, err := store.SaveSettlement(order, "2023-05-06"); err != nil {
		t.Fatal(err)
	}
	if years := store.Data().Years; len(years) != 1 || years[0] != 2023 {
		t.Fatalf("按指定日期落库，年份 = %+v", years)
	}
	may := store.Statistics("张三", "家", 2023, 5)
	if may.Total != "50.00" || len(may.Records) != 1 || may.Records[0].Date != "2023-05-06" {
		t.Fatalf("指定日期的明细 = %+v", may.Records)
	}

	// 空串与坏格式都回落到今天。
	if _, err := store.SaveSettlement(order, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveSettlement(order, "2023/13/40"); err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format("2006-01-02")
	count := 0
	for _, entry := range store.history {
		if entry.Date == today {
			count++
		}
	}
	if count != 4 {
		t.Fatalf("回落今天的记录 = %d", count)
	}
}

func TestSaveSettlementKeepsOrderDetail(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四", "王五"}}}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "90", Count: 1, Shares: []int{0, 1, 2}}},
	}
	if _, err := store.SaveSettlement(order, "2024-03-15"); err != nil {
		t.Fatal(err)
	}
	records := store.Statistics("李四", "家", 2024, 0).Records
	if len(records) != 1 || records[0].Order == "" {
		t.Fatalf("明细应带上订单号: %+v", records)
	}

	detail, err := store.Order(records[0].Order)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Date != "2024-03-15" || detail.Group != "家" || detail.Payer != "张三" || detail.Total != "90.00" {
		t.Fatalf("订单详情 = %+v", detail)
	}
	if len(detail.Lines) != 1 || detail.Lines[0].Name != "火锅" ||
		len(detail.Lines[0].Shares) != 3 || detail.Lines[0].Shares[2] != "王五" {
		t.Fatalf("订单明细行 = %+v", detail.Lines)
	}
	if len(detail.Rows) != 3 || !detail.Rows[2].Payer {
		t.Fatalf("每人应付 = %+v", detail.Rows)
	}

	// 改这张订单：同 id 保存应整批覆盖，历史条数不变、金额换成新的。
	edited := model.LedgerOrder{
		ID:    detail.ID,
		Group: "家",
		Payer: 1,
		Lines: []model.LedgerLine{{Name: "烧烤", Price: "150", Count: 1, Shares: []int{0, 1}}},
	}
	if _, err := store.SaveSettlement(edited, "2024-03-15"); err != nil {
		t.Fatal(err)
	}
	if got := store.Data().Entries; got != 2 {
		t.Fatalf("覆盖后历史条数 = %d", got)
	}
	if got := store.Statistics("张三", "家", 0, 0).Total; got != "75.00" {
		t.Fatalf("覆盖后张三应付 = %s", got)
	}
	again, err := store.Order(detail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Payer != "李四" || again.Total != "150.00" || again.Lines[0].Name != "烧烤" {
		t.Fatalf("覆盖后的详情 = %+v", again)
	}

	// 删除：订单与它的历史一起消失。
	data, err := store.DeleteOrder(detail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if data.Entries != 0 || len(data.Years) != 0 {
		t.Fatalf("删除后的概览 = %+v", data)
	}
	if _, err := store.Order(detail.ID); err == nil {
		t.Fatal("删除后还能查到订单详情")
	}
	if got := store.Statistics("张三", "家", 0, 0); !got.Empty || got.Total != "0.00" {
		t.Fatalf("删除后的统计 = %+v", got)
	}
	if _, err := store.DeleteOrder(detail.ID); err == nil {
		t.Fatal("重复删除应报错")
	}
}

func TestEditUnknownOrderRejected(t *testing.T) {
	store := openTemp(t)
	seedGroups(t, store)
	order := model.LedgerOrder{
		ID:    "o404",
		Group: "家",
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "10", Count: 1, Shares: []int{0}}},
	}
	if _, err := store.SaveSettlement(order, ""); err == nil {
		t.Fatal("编辑不存在的订单应报错")
	}
	if got := store.Data().Entries; got != 0 {
		t.Fatalf("失败时不应写历史: %d", got)
	}
}

func TestLegacyHistoryGetsPlaceholderOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	legacy := `{"groups":[{"name":"家","members":["张三","李四"]}],"history":[{"user":"李四","date":"2023-02-01","price":"12.50"}]}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	records := store.Statistics("李四", "家", 2023, 0).Records
	if len(records) != 1 || records[0].Order == "" {
		t.Fatalf("旧记录应补上订单号: %+v", records)
	}
	detail, err := store.Order(records[0].Order)
	if err != nil {
		t.Fatal(err)
	}
	if !detail.Legacy || detail.Total != "12.50" || detail.Date != "2023-02-01" || detail.Payer != "李四" {
		t.Fatalf("占位订单 = %+v", detail)
	}

	// 落盘后再读，占位订单号不变，明细仍然可查。
	if _, err := store.SaveGroups([]model.LedgerGroup{{Name: "家", Members: []string{"张三", "李四"}}}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reloaded.Order(records[0].Order); err != nil {
		t.Fatalf("重载后占位订单丢了: %v", err)
	}
	if got := reloaded.Statistics("李四", "家", 2023, 0).Total; got != "12.50" {
		t.Fatalf("重载后统计 = %s", got)
	}
}
