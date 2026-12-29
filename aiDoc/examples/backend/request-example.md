# Request 示例

## 这个文件负责什么

请求结构体负责承接前端入参、查询条件和分页参数，不负责数据库关联或业务逻辑。

## 什么时候应该这样写

- 新增列表查询参数
- 新增创建 / 更新接口的请求体
- 需要复用分页、排序、过滤字段时

## 推荐写法示例

```go
package request

import common "github.com/flipped-aurora/gin-vue-admin/server/model/common/request"

type CreateOrderReq struct {
	Name      string `json:"name" form:"name" binding:"required" example:"企业版年度授权"` // 订单标题/商品名称（必填）
	Kind      string `json:"kind" form:"kind" binding:"required,oneof=plugin license" example:"license"` // 订单类型：plugin=插件订单，license=授权订单
	AmountFen int64  `json:"amountFen" form:"amountFen" binding:"gte=0" example:"9900"` // 订单实付金额（单位：分）
	Status    int    `json:"status" form:"status" example:"1"` // 订单状态：0=待支付，1=已支付，2=已取消
	Remark    string `json:"remark" form:"remark" example:"线下对公转账"` // 订单备注（可选）
}

type OrderReportFilter struct {
	Start string `json:"start" example:"2026-12-29"` // 下单开始日期，格式 YYYY-MM-DD（含当日），需与 end 成对传递
	End   string `json:"end" example:"2026-12-29"`   // 下单结束日期，格式 YYYY-MM-DD（含当日），需与 start 成对传递
	Kind  string `json:"kind" binding:"omitempty,oneof=plugin license" example:"license"` // 订单类型筛选：plugin=插件订单，license=授权订单，留空表示全部
}

type OrderSearch struct {
	common.PageInfo
	Name     string             `json:"name" form:"name" example:"授权"`          // 按订单名称模糊搜索（可选）
	Status   *int               `json:"status" form:"status" example:"1"`       // 订单状态筛选：0=待支付，1=已支付，2=已取消（不传表示全部）
	Report   *OrderReportFilter `json:"report"`                                 // 经营汇总筛选对象（传该对象开启汇总统计，空对象 {} 亦生效；不要传布尔值）
	OrderKey string             `json:"orderKey" form:"orderKey" example:"id"`  // 排序字段名（如 id / created_at）
	Desc     bool               `json:"desc" form:"desc" example:"true"`        // 是否倒序排列：true=倒序，false=升序
}
```

## 为什么这样写

- `json` 与 `form` 标签一起写，方便 JSON 和表单 / 查询参数共用
- 列表查询统一内嵌 `PageInfo`，避免每个模块重复定义分页字段
- 每个业务字段都写清行尾中文注释（枚举逐值含义、日期格式与区间、金额单位、嵌套对象语义）并补 `example`，Swag 会自动抽取到 Swagger Schema，前端与 Harness AI 都能直接读懂并准确构造参数
- 请求结构和数据库模型分离，能减少耦合和误用

## 常见错误

- 在 request 结构里塞数据库关联字段
- 忘记写 `form` 标签，导致查询参数绑定不完整
- 字段不写注释、枚举只写 `oneof` 不写各值含义、时间不写格式、金额不写单位（分/元）
- 嵌套对象字段缺少说明，导致调用方或 AI 误传布尔值/字符串
- 直接复用数据库 model 作为请求体，导致字段过多或语义混乱

## 真实参考文件

- `server/model/system/request/sys_user.go`
- `server/model/common/request/common.go`
