package ledger

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"frost/internal/model"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSaveMembersRejectsDuplicatesAndBlanks(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveMembers([]string{"张三", " 张三 "}); err == nil {
		t.Fatal("重名应被拒绝")
	}
	data, err := store.SaveMembers([]string{" 张三 ", "", "李四", "王五"})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Members) != 3 || data.Members[0] != "张三" {
		t.Fatalf("成员 = %+v", data.Members)
	}
	reloaded, err := Open(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Data().Members; len(got) != 3 || got[2] != "王五" {
		t.Fatalf("落盘后成员 = %+v", got)
	}
}

func TestSettleSplitsAndBalances(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveMembers([]string{"张三", "李四", "王五"}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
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
	if _, err := store.Settle(model.LedgerOrder{Payer: 0, Lines: []model.LedgerLine{{Price: "1", Count: 1, Shares: []int{0}}}}); err == nil {
		t.Fatal("群组为空应报错")
	}
	if _, err := store.SaveMembers([]string{"张三", "李四"}); err != nil {
		t.Fatal(err)
	}
	cases := []model.LedgerOrder{
		{Payer: -1, Lines: []model.LedgerLine{{Price: "1", Count: 1, Shares: []int{0}}}},
		{Payer: 0},
		{Payer: 0, Lines: []model.LedgerLine{{Price: "abc", Count: 1, Shares: []int{0}}}},
		{Payer: 0, Lines: []model.LedgerLine{{Price: "10", Count: 1}}},
		{Payer: 0, Lines: []model.LedgerLine{{Price: "10", Count: -1, Shares: []int{0}}}},
	}
	for i, order := range cases {
		if _, err := store.Settle(order); err == nil {
			t.Fatalf("第 %d 种非法订单没有报错", i+1)
		}
	}
}

func TestSaveSettlementAppendsHistoryAndStats(t *testing.T) {
	store := openTemp(t)
	if _, err := store.SaveMembers([]string{"张三", "李四"}); err != nil {
		t.Fatal(err)
	}
	order := model.LedgerOrder{
		Payer: 0,
		Lines: []model.LedgerLine{{Name: "火锅", Price: "100", Count: 1, Shares: []int{0, 1}}},
	}
	settlement, err := store.SaveSettlement(order)
	if err != nil {
		t.Fatal(err)
	}
	if settlement.Saved != 2 {
		t.Fatalf("保存条数 = %d", settlement.Saved)
	}
	if got := store.Data().Entries; got != 2 {
		t.Fatalf("历史条数 = %d", got)
	}

	// 换一个年份塞两条历史，验证年份列表与月度汇总。
	store.mu.Lock()
	store.history = append(store.history,
		historyEntry{User: "李四", Date: "2024-03-08", Price: "50"},
		historyEntry{User: "李四", Date: "2024-03-20", Price: "25"},
		historyEntry{User: "张三", Date: "2024-03-20", Price: "99"},
	)
	if err := store.flushLocked(); err != nil {
		t.Fatal(err)
	}
	store.mu.Unlock()

	stats := store.Statistics("李四", 2024)
	if stats.Empty || stats.Total != "75.00" || stats.Months[2] != "75.00" || stats.Months[0] != "0.00" {
		t.Fatalf("统计 = %+v", stats)
	}
	if len(stats.Years) != 2 || stats.Years[0] != time.Now().Year() {
		t.Fatalf("年份 = %+v", stats.Years)
	}

	reloaded, err := Open(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Statistics("李四", 2024); got.Total != "75.00" {
		t.Fatalf("重载后统计 = %s", got.Total)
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
	if len(store.Data().Members) != 0 {
		t.Fatal("损坏文件应按空库处理")
	}
}
