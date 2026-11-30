# Order 设计决策记录

`pkg/order` 的设计决策与演进记录（按时间序）。本文件即该包的正式决策记录。

## D1 订单记录契约（2026-11-30）

**背景**：`pkg/order` 此前只有订单号生成（`Generate`），订单记录模型散落在应用壳 provider（`internal/order` 的 gorm 模型），没有跨端契约。量潮课堂标准课开班在即，付费报名要从「收款二维码 + 人工对账」改为下单付款，需要一张支付侧的订单契约。

**决策**：`pkg/order` 新增 `Order` 记录契约（无 gorm）与 `ParseOrder` / `Validate`。契约唯一权威是标准库根 `tests/fixtures/order.json`，由 `contracttest` 断言：

- 字段：`order_id`（幂等键，必填）、`account_id`（付款账户，必填）、`product_id`（订单单位，必填）、`amount`（money 形状，整数分）、`status`、`payment_status`（支付回写，可空）、`channel`（`wechat`/`alipay`，下单指定）、`channel_txn_id`（渠道交易号，回调回写）
- 订单单位是一个服务或一个组合：组合本身也是一个产品，一单只买一个 `product_id`
- 金额边界沿用 money 契约（整数分、非零必带币种、未知币种拒绝）；未知状态/渠道一律报错，不兜底

**理由**：

- 支付系统只管「谁、买什么、多少钱、什么状态、哪个渠道」——业务侧载荷（班次、姓名、入群等）不入契约，由各业务自行持有，以 `account_id` 关联订单
- 「一人一单」是课堂侧的业务规则，不入支付契约：支付侧只保证 `order_id` 幂等（重复提交同订单号返回同一张单，不重复扣款）
- 订单记录是纯值对象与纯规则，按主干边界入标准库；存储、事务、行锁留在应用壳

**影响**：provider `internal/order` 的 gorm 模型可改为「契约 + 存储约束」引用；Dart/Rust 端消费同一份 fixtures 完成对齐。

## D2 状态复用，退款走支付回写（2026-11-30）

**背景**：报名需求要展示「待付 / 已付 / 退款」三种状态，而 `pkg/status` 的 `OrderStatus` 只有 created / settled（结算生命周期），订单侧是否要新增 `refunded` 是状态契约的边界问题。

**决策**：订单状态取值不新增——待付 = `OrderStatusCreated`（created）、已付 = `OrderStatusSettled`（settled）；退款经 `payment_status` 字段回写 `PaymentStatusRefunded`（refunded），订单状态不动。

**理由**：

- 退款是支付生命周期事件，不是结算生命周期状态，与 D4「状态不散落业务域」一致（`RefundStatus`/`PaymentStatus` 本就不属于 order）
- 业务侧的「退款」视图由 `payment_status` 派生，不靠订单侧新造状态值
- 未知状态报错不兜底（D3 原则）：新状态出现必须先回答它意味着什么

**影响**：`IsValidOrderStatus` / `IsValidPaymentStatus` 供存库前防御校验；渠道接入后订单状态扩展仍由 fixtures 驱动两端同步，不得各端自行加状态。

## D3 支付事实以渠道为准（2026-11-30）

**背景**：报名期靠人工收款凭证（截图、表单流水号）对账，凭证是渠道接入前的过渡物，不是支付事实。

**决策**：订单不设人工收款凭证字段；已支付（`succeeded` / `refunded`）订单必须带 `channel` 与 `channel_txn_id`，否则拒绝；未知渠道报错不兜底。

**理由**：

- 支付平台接的是支付渠道，不是收款登记——钱是否到账以渠道交易号为唯一凭据
- 人工凭证无法被系统核验，进契约会把「渠道接入」这一步永久推迟
- 与金额、状态同一原则：未知值显式暴露，不静默降级

**影响**：渠道回调落地时只需回写 `payment_status` / `channel_txn_id`，契约形状不变；业务侧名册等页面从订单读渠道交易号列。
