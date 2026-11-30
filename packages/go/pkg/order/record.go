package order

import (
	"encoding/json"
	"fmt"

	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/money"
	"github.com/quanttide/quanttide-pay-toolkit/packages/go/pkg/status"
)

// Order 是订单记录契约（无存储绑定）：支付系统的一张单。
//
// JSON 形状（契约唯一权威为根 tests/fixtures/order.json）：
//
//	{
//	  "order_id": "PAY202612010900001234567890", // 商户订单号，幂等键，必填
//	  "account_id": "acc_3f2a91c0",              // 付款账户，必填
//	  "product_id": "course-ai-programming",     // 订单单位：一个服务或一个组合，必填
//	  "amount": {"amount": 9900, "currency": "CNY"}, // 整数分，money 契约
//	  "status": "created",                       // 订单状态（status.OrderStatus）
//	  "payment_status": "created",               // 支付状态回写（status.PaymentStatus），可空
//	  "channel": "wechat",                       // 支付渠道：wechat / alipay，下单时指定，可空
//	  "channel_txn_id": "420000..."              // 渠道交易号，支付回调回写；未支付为空
//	}
//
// 支付系统只管「谁、买什么、多少钱、什么状态、哪个渠道」：业务侧载荷（班次、姓名、
// 入群等）不入契约，由各业务自行持有、以 account_id 关联订单。
// 支付事实以渠道为准：不设人工收款凭证字段，已支付订单必须带渠道与渠道交易号。
// 状态取值不自造：待付/已付复用 pkg/status 的 OrderStatus（created/settled），
// 退款走支付状态回写（payment_status = refunded），不新增订单侧状态值。
// 未知状态/渠道一律报错，不用兜底（与 D3 同一原则）。
type Order struct {
	OrderID       string               `json:"order_id"`
	AccountID     string               `json:"account_id"`
	ProductID     string               `json:"product_id"`
	Amount        money.Money          `json:"amount"`
	Status        status.OrderStatus   `json:"status"`
	PaymentStatus status.PaymentStatus `json:"payment_status,omitempty"`
	Channel       string               `json:"channel,omitempty"`
	ChannelTxnID  string               `json:"channel_txn_id,omitempty"`
}

// 支付渠道取值（与应用壳 provider 的渠道实现一一对应）。
const (
	ChannelWechat = "wechat" // 微信支付
	ChannelAlipay = "alipay" // 支付宝
)

// Validate 校验记录必填项与取值合法性。金额边界（整数分、币种）由 money 契约在反序列化时拒绝。
func (o Order) Validate() error {
	if o.OrderID == "" {
		return fmt.Errorf("order: order_id 必填（幂等键）")
	}
	if o.AccountID == "" {
		return fmt.Errorf("order: account_id 必填（谁付钱）")
	}
	if o.ProductID == "" {
		return fmt.Errorf("order: product_id 必填（订单单位是服务或组合）")
	}
	if !status.IsValidOrderStatus(o.Status) {
		return fmt.Errorf("order: 未知订单状态 %q", o.Status)
	}
	if o.PaymentStatus != "" && !status.IsValidPaymentStatus(o.PaymentStatus) {
		return fmt.Errorf("order: 未知支付状态 %q", o.PaymentStatus)
	}
	if o.Channel != "" && o.Channel != ChannelWechat && o.Channel != ChannelAlipay {
		return fmt.Errorf("order: 未知支付渠道 %q", o.Channel)
	}
	if o.PaymentStatus == status.PaymentStatusSucceeded || o.PaymentStatus == status.PaymentStatusRefunded {
		if o.Channel == "" {
			return fmt.Errorf("order: 已支付订单必须指定支付渠道")
		}
		if o.ChannelTxnID == "" {
			return fmt.Errorf("order: 已支付订单必须有渠道交易号")
		}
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
