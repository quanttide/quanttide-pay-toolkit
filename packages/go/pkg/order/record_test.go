package order

import (
	"testing"

	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/status"
)

const validRecord = `{
	"order_id": "PAY202612010900001234567890",
	"account_id": "acc_3f2a91c0",
	"product_id": "course-ai-programming",
	"amount": {"amount": 9900, "currency": "CNY"},
	"status": "created",
	"payment_status": "created",
	"channel": "wechat"
}`

func TestParseOrderValid(t *testing.T) {
	o, err := ParseOrder([]byte(validRecord))
	if err != nil {
		t.Fatalf("ParseOrder() 应接受合法记录: %v", err)
	}
	if o.OrderID != "PAY202612010900001234567890" || o.AccountID != "acc_3f2a91c0" {
		t.Fatalf("字段解析不符: %+v", o)
	}
	if o.ProductID != "course-ai-programming" {
		t.Fatalf("product_id = %q, 期望 course-ai-programming", o.ProductID)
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
		{"小数金额", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":99.99,"currency":"CNY"},"status":"created"}`},
		{"字符串金额", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":"100","currency":"CNY"},"status":"created"}`},
		{"非零无币种", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":9900},"status":"created"}`},
		{"未知订单状态", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"paid"}`},
		{"未知支付状态", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"created","payment_status":"refunded_ok"}`},
		{"未知支付渠道", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"created","channel":"paypal"}`},
		{"缺订单号", `{"order_id":"","account_id":"acc_1","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
		{"缺账户", `{"order_id":"P1","account_id":"","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
		{"缺产品", `{"order_id":"P1","account_id":"acc_1","product_id":"","amount":{"amount":9900,"currency":"CNY"},"status":"created"}`},
		{"已支付无渠道交易号", `{"order_id":"P1","account_id":"acc_1","product_id":"s1","amount":{"amount":9900,"currency":"CNY"},"status":"settled","payment_status":"succeeded","channel":"wechat"}`},
	}
	for _, c := range cases {
		if _, err := ParseOrder([]byte(c.json)); err == nil {
			t.Errorf("%s 应被拒绝", c.name)
		}
	}
}
