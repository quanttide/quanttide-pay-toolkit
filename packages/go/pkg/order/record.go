package order

import (
	"encoding/json"
	"fmt"

	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/money"
	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/status"
)

// Order 是订单记录契约（无存储绑定）：一人一单的报名/购买凭证。
//
// JSON 形状（契约唯一权威为根 tests/fixtures/order.json）：
//
//	{
//	  "order_id": "PAY202612010900001234567890", // 商户订单号，幂等键，必填
//	  "cohort": "ai-programming-1",              // 班次，必填（一人一单以班次为界）
//	  "name": "张三",                             // 姓名，必填
//	  "amount": {"amount": 9900, "currency": "CNY"}, // 整数分，遵循 money 契约
//	  "status": "created",                       // 订单状态（status.OrderStatus）
//	  "payment_status": "created",               // 支付状态回写（status.PaymentStatus），可空
//	  "proof": "金数据-8821",                     // 凭证，信息性
//	  "invite": "none"                           // 入群状态，信息性
//	}
//
// 状态取值不自造：待付/已付复用 pkg/status 的 OrderStatus（created/settled），
// 退款走支付状态回写（payment_status = refunded），不新增订单侧状态值。
// 未知状态一律报错，不用兜底（与 D3 同一原则）。
type Order struct {
	OrderID       string               `json:"order_id"`
	Cohort        string               `json:"cohort"`
	Name          string               `json:"name"`
	Amount        money.Money          `json:"amount"`
	Status        status.OrderStatus   `json:"status"`
	PaymentStatus status.PaymentStatus `json:"payment_status,omitempty"`
	Proof         string               `json:"proof,omitempty"`
	Invite        string               `json:"invite,omitempty"`
}

// Validate 校验记录必填项与状态合法性。金额边界（整数分、币种）由 money 契约在反序列化时拒绝。
func (o Order) Validate() error {
	if o.OrderID == "" {
		return fmt.Errorf("order: order_id 必填（幂等键）")
	}
	if o.Cohort == "" {
		return fmt.Errorf("order: cohort 必填（一人一单以班次为界）")
	}
	if o.Name == "" {
		return fmt.Errorf("order: name 必填")
	}
	if !status.IsValidOrderStatus(o.Status) {
		return fmt.Errorf("order: 未知订单状态 %q", o.Status)
	}
	if o.PaymentStatus != "" && !status.IsValidPaymentStatus(o.PaymentStatus) {
		return fmt.Errorf("order: 未知支付状态 %q", o.PaymentStatus)
	}
	return nil
}

// ParseOrder 解析并校验订单记录 JSON：金额边界在 money 反序列化时拒绝，其余在 Validate 拒绝。
func ParseOrder(data []byte) (Order, error) {
	var o Order
	if err := json.Unmarshal(data, &o); err != nil {
		return Order{}, err
	}
	if err := o.Validate(); err != nil {
		return Order{}, err
	}
	return o, nil
}

// CanCreate 判定一人一单：同学同班已有占用名额的订单时拒绝，否则放行。
// 已有单与新单形状同源（均为 Order 契约），由调用方给出存量名单。
func CanCreate(existing []Order, o Order) error {
	for _, e := range existing {
		if e.Cohort == o.Cohort && e.Name == o.Name && e.occupied() {
			return fmt.Errorf("order: 一人一单：班次 %s 学员 %s 已有订单 %s", o.Cohort, o.Name, e.OrderID)
		}
	}
	return nil
}

// occupied 报告该单是否占用一人一名额：支付失败、关闭与退款均释放名额，学员可重新下单；
// 其余状态（含未支付）占用。
func (o Order) occupied() bool {
	switch o.PaymentStatus {
	case status.PaymentStatusFailed, status.PaymentStatusClosed, status.PaymentStatusRefunded:
		return false
	}
	return true
}
