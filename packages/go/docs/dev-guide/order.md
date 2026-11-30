# Order 设计决策记录

`pkg/order` 的设计决策与演进记录（按时间序）。本文件即该包的正式决策记录。

## D1 订单记录契约（2026-11-30）

**背景**：`pkg/order` 此前只有订单号生成（`Generate`），订单记录模型散落在应用壳 provider（`internal/order` 的 gorm 模型），没有跨端契约。量潮课堂标准课开班在即，付费报名要从「收款二维码 + 人工对账」改为下单付款，需要一张页面、回调、账本能共用的订单。

**决策**：`pkg/order` 新增 `Order` 记录契约（无 gorm）与 `ParseOrder` / `Validate` / `CanCreate`。契约唯一权威是标准库根 `tests/fixtures/order.json`，由 `contracttest` 断言：

- 字段：`order_id`（幂等键，必填）、`cohort`（班次，必填）、`name`（姓名，必填）、`amount`（money 形状，整数分）、`status`、`payment_status`（支付回写，可空）、`proof`（凭证）、`invite`（入群状态）
- 一人一单：`CanCreate(existing, new)` 按 班次 + 姓名 判定，已有占用名额的单则拒绝
- 金额边界沿用 money 契约（整数分、非零必带币种、未知币种拒绝）；未知状态一律报错，不兜底

**理由**：

- 页面、回调、账本读同一形状，数据源换掉时页面不动
- 业务载荷（班次/姓名/凭证/入群状态）随 fixtures 携带，两端不各自加字段——契约演进由 fixtures 驱动
- 订单记录是纯值对象与纯规则，按主干边界入标准库；存储、事务、行锁留在应用壳

**影响**：provider `internal/order` 的 gorm 模型可改为「契约 + 存储约束」引用；Dart/Rust 端消费同一份 fixtures 完成对齐。

## D2 状态复用，退款走支付回写（2026-11-30）

**背景**：报名需求要展示「待付 / 已付 / 退款」三种状态，而 `pkg/status` 的 `OrderStatus` 只有 created / settled（结算生命周期），订单侧是否要新增 `refunded` 是状态契约的边界问题。

**决策**：订单状态取值不新增——待付 = `OrderStatusCreated`（created）、已付 = `OrderStatusSettled`（settled）；退款经 `payment_status` 字段回写 `PaymentStatusRefunded`（refunded），订单状态不动。

**理由**：

- 退款是支付生命周期事件，不是结算生命周期状态，与 D4「状态不散落业务域」一致（`RefundStatus`/`PaymentStatus` 本就不属于 order）
- 名册页的「退款」列由 `payment_status` 派生，不靠订单侧新造状态值
- 未知状态报错不兜底（D3 原则）：新状态出现必须先回答它意味着什么

**影响**：`IsValidOrderStatus` / `IsValidPaymentStatus` 供存库前防御校验；渠道接入后订单状态扩展仍由 fixtures 驱动两端同步，不得各端自行加状态。
