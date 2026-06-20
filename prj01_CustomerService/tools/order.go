package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type Order struct {
	OrderID    string `json:"order_id"`
	Status     string `json:"status"`
	Product    string `json:"product"`
	Amount     string `json:"amount"`
	Logistics  string `json:"logistics"`
	OrderTime  string `json:"order_time"`
	CustomerID string `json:"customer_id"`
}

type OrderQueryTool struct {
	orders []Order
}

func NewOrderQueryTool() *OrderQueryTool {
	return &OrderQueryTool{
		orders: []Order{
			{
				OrderID:    "ORD20240615001",
				Status:     "已发货",
				Product:    "iPhone 15 Pro Max 256GB 原色钛金属",
				Amount:     "¥9,999.00",
				Logistics:  "顺丰速运 SF1234567890 — 预计2024-06-18送达",
				OrderTime:  "2024-06-15 14:30:00",
				CustomerID: "VIP10086",
			},
			{
				OrderID:    "ORD20240610002",
				Status:     "已签收",
				Product:    "Sony WH-1000XM5 无线降噪耳机 黑色",
				Amount:     "¥2,299.00",
				Logistics:  "京东物流 JD9876543210 — 已签收(2024-06-13)",
				OrderTime:  "2024-06-10 09:15:00",
				CustomerID: "VIP10086",
			},
			{
				OrderID:    "ORD20240618003",
				Status:     "待发货",
				Product:    "MacBook Pro 14英寸 M3 Pro 18GB/512GB",
				Amount:     "¥16,999.00",
				Logistics:  "仓库备货中，预计2024-06-19发货",
				OrderTime:  "2024-06-18 21:00:00",
				CustomerID: "VIP10086",
			},
			{
				OrderID:    "ORD20240605004",
				Status:     "退款中",
				Product:    "Nike Air Max 270 运动鞋 白色 42码",
				Amount:     "¥899.00",
				Logistics:  "已退回仓库，退款处理中",
				OrderTime:  "2024-06-05 11:20:00",
				CustomerID: "VIP10086",
			},
		},
	}
}

type orderQueryParams struct {
	OrderID string `json:"order_id"`
}

func (t *OrderQueryTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "query_order",
		Desc: "根据订单号查询订单详情，包括订单状态、商品信息、金额、物流进度",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"order_id": {
				Type:     "string",
				Desc:     "订单号，例如：ORD20240615001",
				Required: true,
			},
		}),
	}, nil
}

func (t *OrderQueryTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params orderQueryParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("解析订单查询参数失败: %w", err)
	}

	for _, order := range t.orders {
		if order.OrderID == params.OrderID {
			resultJSON, err := json.Marshal(order)
			if err != nil {
				return "", fmt.Errorf("序列化订单数据失败: %w", err)
			}
			return string(resultJSON), nil
		}
	}

	result := map[string]string{
		"error":   "订单未找到",
		"message": fmt.Sprintf("未找到订单号 %s 的订单记录，请检查订单号是否正确", params.OrderID),
	}
	resultJSON, _ := json.Marshal(result)
	return string(resultJSON), nil
}
