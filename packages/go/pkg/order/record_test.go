package order

import (
	"testing"

	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/status"
)

const validRecord = `{
	"order_id": "PAY202612010900001234567890",
	"cohort": "ai-programming-1",
	"name": "张三",
	"amount": {"amount": 9900, "currency": "CNY"},
	"status": "created",
	"payment_status": "created",
	"proof": "金数据-8821",
	"invite": "none"
}`

func TestParseOrderValid(t *testing.T) {
	o, err := ParseOrder([]byte(validRecord))
	if err != nil {
		t.Fatalf("ParseOrder() 应接受合法记录: %v", err)
	}
	if o.OrderID != "PAY202612010900001234567890" || o.Cohort != "ai-programming-1" || o.Name != "张三" {
		t.Fatalf("字段解析不符: %+v", o)
	}
	if got := o.Amount.Amount(); got != 9900 {
		t.Fatalf("金额 = %d 分, 期望 9900", got)
	}
	if o.Status != status.OrderStatusCreated {
		t.Fatalf("状态 = %q, 期望 created", o.Status)
	}
}

func TestParseOrderInvalid(t *testing.T) {
	cases := []struct {
		name string
		json string
	}{
		{"小数金额", `{"order_id":"P1","cohort":"c","name":"张三","amount":{"amount":99.99,"currency":"CNY"},"status":"created"}`},
		{"字符串金额", `{"order_id":"P1","cohort":"c","name":"张三","amount":{"amount":"100","currency":"CNY"},"status":"created"}`},
		{"非零无币种", `{"order_id":"P1","cohort":"c","name":"张三","amount":{"amount":9900},"status":"created"}`},
		{"未知订单状态", `{"order_id":"P1","cohort":"c","name":"张三","amount":{"amount":9900,"currency":"CNY"},"status":"paid"}`},
		{"未知支付状态", `{"order_id":"P1","cohort":"c","name":"张三","amount":{"amount":9900,"currency":"CNY"},"status":"created","payment_status":"refunded_ok"}`},
		{"缺订单号", `{"order_id":"","cohort":"c","name":"张三","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
		{"缺班次", `{"order_id":"P1","cohort":"","name":"张三","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
		{"缺姓名", `{"order_id":"P1","cohort":"c","name":"","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
	}
	for _, c := range cases {
		if _, err := ParseOrder([]byte(c.json)); err == nil {
			t.Errorf("%s 应被拒绝", c.name)
		}
	}
}

func TestCanCreate(t *testing.T) {
	parse := func(s string) Order {
		t.Helper()
		o, err := ParseOrder([]byte(s))
		if err != nil {
			t.Fatalf("存量单解析失败: %v", err)
		}
		return o
	}
	existing := []Order{
		parse(`{"order_id":"P1","cohort":"ai-programming-1","name":"张三","amount":{"amount":9900,"currency":"CNY"},"status":"created","payment_status":"created"}`),
		parse(`{"order_id":"P2","cohort":"ai-programming-1","name":"李四","amount":{"amount":9900,"currency":"CNY"},"status":"settled","payment_status":"succeeded"}`),
		parse(`{"order_id":"P3","cohort":"ai-programming-1","name":"王五","amount":{"amount":9900,"currency":"CNY"},"status":"settled","payment_status":"refunded"}`),
		parse(`{"order_id":"P4","cohort":"ai-programming-1","name":"赵六","amount":{"amount":9900,"currency":"CNY"},"status":"created","payment_status":"failed"}`),
	}
	cases := []struct {
		name    string
		cohort  string
		student string
		wantErr bool
	}{
		{"同学同班已有待付单", "ai-programming-1", "张三", true},
		{"同学同班已有已付单", "ai-programming-1", "李四", true},
		{"退款后可再下单", "ai-programming-1", "王五", false},
		{"支付失败后可再下单", "ai-programming-1", "赵六", false},
		{"新学员不受影响", "ai-programming-1", "孙七", false},
		{"不同班次同名", "ai-creative-1", "张三", false},
	}
	for _, c := range cases {
		newOrder := Order{OrderID: "PNEW", Cohort: c.cohort, Name: c.student, Status: status.OrderStatusCreated}
		err := CanCreate(existing, newOrder)
		if c.wantErr && err == nil {
			t.Errorf("%s: 应拒绝一人一单", c.name)
		}
		if !c.wantErr && err != nil {
			t.Errorf("%s: 应放行, 得到 %v", c.name, err)
		}
	}
}
