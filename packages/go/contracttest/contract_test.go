// Package contracttest 契约测试 Go runner。
//
// 读取工具库根 tests/fixtures/ 下的共享测试向量，断言 Go 实现与契约一致：
// 同一输入 → 同一输出 / 同一拒绝行为。其他语言实现（如 packages/dart、packages/rust）消费
// 同一 fixtures，即完成多端对齐——fixtures 是契约的唯一权威。
package contracttest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/ledger"
	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/money"
	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/order"
	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/status"
)

// fixture 读取共享测试向量。fixtures 位于工具库根 tests/fixtures
// （本包位于 packages/go/contracttest，相对路径上溯三级）。
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", name))
	if err != nil {
		t.Fatalf("读取 fixture %s: %v", name, err)
	}
	return b
}

func TestMoneyContract(t *testing.T) {
	var fx struct {
		Valid []struct {
			JSON        string `json:"json"`
			ExpectCents int64  `json:"expect_cents"`
		} `json:"valid"`
		Invalid []struct {
			JSON   string `json:"json"`
			Reason string `json:"reason"`
		} `json:"invalid"`
	}
	if err := json.Unmarshal(fixture(t, "money.json"), &fx); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.Valid {
		var m money.Money
		if err := json.Unmarshal([]byte(c.JSON), &m); err != nil {
			t.Errorf("契约应接受 %s: %v", c.JSON, err)
			continue
		}
		if got := m.Amount(); got != c.ExpectCents {
			t.Errorf("%s = %d 分, 契约期望 %d", c.JSON, got, c.ExpectCents)
		}
	}
	for _, c := range fx.Invalid {
		var m money.Money
		if err := json.Unmarshal([]byte(c.JSON), &m); err == nil {
			t.Errorf("契约应拒绝 %s（%s）", c.JSON, c.Reason)
		}
	}
}

func TestStatusContract(t *testing.T) {
	var fx struct {
		WechatTradeState   map[string]string `json:"wechat_trade_state"`
		AlipayTradeStatus  map[string]string `json:"alipay_trade_status"`
		WechatRefundStatus map[string]string `json:"wechat_refund_status"`
		UnknownCodes       []string          `json:"unknown_codes"`
	}
	if err := json.Unmarshal(fixture(t, "status.json"), &fx); err != nil {
		t.Fatal(err)
	}
	for code, want := range fx.WechatTradeState {
		got, err := status.ParseWechatTradeState(code)
		if err != nil {
			t.Errorf("ParseWechatTradeState(%q) 错误: %v", code, err)
			continue
		}
		if string(got) != want {
			t.Errorf("ParseWechatTradeState(%q) = %q, 契约期望 %q", code, got, want)
		}
	}
	for code, want := range fx.AlipayTradeStatus {
		got, err := status.ParseAlipayTradeStatus(code)
		if err != nil {
			t.Errorf("ParseAlipayTradeStatus(%q) 错误: %v", code, err)
			continue
		}
		if string(got) != want {
			t.Errorf("ParseAlipayTradeStatus(%q) = %q, 契约期望 %q", code, got, want)
		}
	}
	for code, want := range fx.WechatRefundStatus {
		got, err := status.ParseWechatRefundStatus(code)
		if err != nil {
			t.Errorf("ParseWechatRefundStatus(%q) 错误: %v", code, err)
			continue
		}
		if string(got) != want {
			t.Errorf("ParseWechatRefundStatus(%q) = %q, 契约期望 %q", code, got, want)
		}
	}
	for _, code := range fx.UnknownCodes {
		if _, err := status.ParseWechatTradeState(code); err == nil {
			t.Errorf("未知渠道码 %q 微信解析应报错（契约：不静默降级）", code)
		}
		if _, err := status.ParseAlipayTradeStatus(code); err == nil {
			t.Errorf("未知渠道码 %q 支付宝解析应报错（契约：不静默降级）", code)
		}
		if _, err := status.ParseWechatRefundStatus(code); err == nil {
			t.Errorf("未知渠道码 %q 微信退款解析应报错（契约：不静默降级）", code)
		}
	}
}

// TestOrderContract 断言订单记录契约（fixtures/order.json）：
// 合法记录可解析且字段符合期望；非法记录必须拒绝；一人一单按期望放行/拒绝。
func TestOrderContract(t *testing.T) {
	var fx struct {
		RecordValid []struct {
			Name   string `json:"name"`
			JSON   string `json:"json"`
			Expect struct {
				Status      string `json:"status"`
				AmountCents int64  `json:"amount_cents"`
			} `json:"expect"`
		} `json:"record_valid"`
		RecordInvalid []struct {
			JSON   string `json:"json"`
			Reason string `json:"reason"`
		} `json:"record_invalid"`
		UniqueCases []struct {
			Name     string   `json:"name"`
			Expect   string   `json:"expect"`
			Reason   string   `json:"reason"`
			Existing []string `json:"existing"`
			New      string   `json:"new"`
		} `json:"unique_cases"`
	}
	if err := json.Unmarshal(fixture(t, "order.json"), &fx); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.RecordValid {
		o, err := order.ParseOrder([]byte(c.JSON))
		if err != nil {
			t.Errorf("契约应接受 %s（%s）: %v", c.Name, c.JSON, err)
			continue
		}
		if string(o.Status) != c.Expect.Status {
			t.Errorf("%s 状态 = %q, 契约期望 %q", c.Name, o.Status, c.Expect.Status)
		}
		if got := o.Amount.Amount(); got != c.Expect.AmountCents {
			t.Errorf("%s 金额 = %d 分, 契约期望 %d", c.Name, got, c.Expect.AmountCents)
		}
	}
	for _, c := range fx.RecordInvalid {
		if _, err := order.ParseOrder([]byte(c.JSON)); err == nil {
			t.Errorf("契约应拒绝 %s（%s）", c.Reason, c.JSON)
		}
	}
	for _, c := range fx.UniqueCases {
		existing := make([]order.Order, 0, len(c.Existing))
		for _, e := range c.Existing {
			o, err := order.ParseOrder([]byte(e))
			if err != nil {
				t.Fatalf("%s 存量单解析失败: %v", c.Name, err)
			}
			existing = append(existing, o)
		}
		newOrder, err := order.ParseOrder([]byte(c.New))
		if err != nil {
			t.Fatalf("%s 新单解析失败: %v", c.Name, err)
		}
		err = order.CanCreate(existing, newOrder)
		if c.Expect == "reject" && err == nil {
			t.Errorf("%s 应拒绝（%s）", c.Name, c.Reason)
		}
		if c.Expect == "allow" && err != nil {
			t.Errorf("%s 应放行（%s）, 得到 %v", c.Name, c.Reason, err)
		}
	}
}

func TestLedgerContract(t *testing.T) {
	var fx struct {
		TypeSemantics map[string]struct {
			AffectsBalance bool  `json:"affects_balance"`
			SignedOf100    int64 `json:"signed_of_100"`
		} `json:"type_semantics"`
		BalanceCases []struct {
			Name         string `json:"name"`
			Transactions []struct {
				Type   string `json:"type"`
				Amount int64  `json:"amount"`
			} `json:"transactions"`
			Balance int64 `json:"balance"`
		} `json:"balance_cases"`
	}
	if err := json.Unmarshal(fixture(t, "ledger.json"), &fx); err != nil {
		t.Fatal(err)
	}
	for typ, want := range fx.TypeSemantics {
		if got := ledger.AffectsBalance(ledger.Type(typ)); got != want.AffectsBalance {
			t.Errorf("AffectsBalance(%q) = %v, 契约期望 %v", typ, got, want.AffectsBalance)
		}
		if got := ledger.SignedAmount(ledger.Type(typ), 100); got != want.SignedOf100 {
			t.Errorf("SignedAmount(%q, 100) = %d, 契约期望 %d", typ, got, want.SignedOf100)
		}
	}
	for _, c := range fx.BalanceCases {
		txs := make([]ledger.Transaction, 0, len(c.Transactions))
		for _, tx := range c.Transactions {
			txs = append(txs, ledger.Transaction{Type: ledger.Type(tx.Type), Amount: tx.Amount})
		}
		if got := ledger.Balance(txs); got != c.Balance {
			t.Errorf("Balance(%s) = %d, 契约期望 %d", c.Name, got, c.Balance)
		}
	}
}
