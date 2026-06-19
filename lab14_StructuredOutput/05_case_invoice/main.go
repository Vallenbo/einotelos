package main

// 完整案例：非结构化发票文本 → 结构化字段提取。
//
// 综合运用本 lab 前四个例子的技术：
//   1. JSON Mode（01）：用 System Prompt 约束 JSON 格式
//   2. Function Calling（02）：用工具定义精确控制字段结构
//   3. Schema Validation（03）：校验输出，失败则重试
//   4. 流式处理（04）的增量解析思路
//
// 这是一个真实场景——财务系统需要从发票图片的 OCR 文本中提取结构化字段。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("chatModel 初始化失败: %v", err)
	}

	// ---- 定义发票抽取工具 ----
	invoiceTool := &schema.ToolInfo{
		Name: "extract_invoice",
		Desc: "从发票 OCR 文本中提取结构化信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"invoice_number": {Type: "string", Desc: "发票号码", Required: true},
			"invoice_date":   {Type: "string", Desc: "开票日期，格式 YYYY-MM-DD", Required: true},
			"seller_name":    {Type: "string", Desc: "销售方名称", Required: true},
			"buyer_name":     {Type: "string", Desc: "购买方名称", Required: true},
			"total_amount":   {Type: "number", Desc: "含税总金额（元）", Required: true},
			"tax_amount":     {Type: "number", Desc: "税额（元）", Required: true},
			"items": {
				Type:     "array",
				Desc:     "商品/服务明细",
				Required: true,
				SubParams: map[string]*schema.ParameterInfo{
					"name":       {Type: "string", Desc: "商品/服务名称", Required: true},
					"quantity":   {Type: "integer", Desc: "数量", Required: true},
					"unit_price": {Type: "number", Desc: "单价（元）", Required: true},
					"amount":     {Type: "number", Desc: "金额（元）", Required: true},
				},
			},
		}),
	}

	if err := chatModel.BindTools([]*schema.ToolInfo{invoiceTool}); err != nil {
		log.Fatalf("绑定工具失败: %v", err)
	}

	// ---- 模拟 OCR 识别结果 ----
	ocrText := `增值税普通发票
发票代码：3100223344
发票号码：88456712
开票日期：2025年12月18日

购买方：上海明光科技有限公司
纳税人识别号：91310000MA7XXXXXX

销售方：北京云帆软件有限公司
纳税人识别号：91110000MA8YYYYYY

货物或应税劳务名称：
1. Eino 企业版 License（年）  数量: 2  单价: 29900.00  金额: 59800.00
2. 技术实施服务              数量: 1  单价: 15000.00  金额: 15000.00

价税合计（大写）：捌万陆仟捌佰肆拾肆元整
小写：¥86844.00
税额：¥10044.00`

	fmt.Println("===== 发票信息结构化提取 =====")
	fmt.Printf("OCR 文本:\n%s\n\n", truncate(ocrText, 80))

	// ---- 执行抽取（含重试机制）----
	var result InvoiceData
	success := false

	for attempt := 1; attempt <= 3; attempt++ {
		log.Printf("第 %d 次尝试...", attempt)

		resp, err := chatModel.Generate(ctx, []*schema.Message{
			schema.SystemMessage("你是一个发票信息提取助手。从 OCR 文本中提取结构化字段，使用 extract_invoice 工具输出。"),
			schema.UserMessage(fmt.Sprintf("请提取以下发票信息：\n%s", ocrText)),
		})
		if err != nil {
			log.Printf("生成失败: %v", err)
			continue
		}

		if len(resp.ToolCalls) == 0 {
			log.Printf("第 %d 次：模型未返回工具调用", attempt)
			continue
		}

		args := resp.ToolCalls[0].Function.Arguments
		if err := json.Unmarshal([]byte(args), &result); err != nil {
			log.Printf("第 %d 次：JSON 解析失败: %v", attempt, err)
			continue
		}

		// 校验必填字段
		if result.InvoiceNumber == "" || result.TotalAmount == 0 {
			log.Printf("第 %d 次：关键字段为空", attempt)
			continue
		}

		success = true
		break
	}

	if !success {
		log.Fatal("达到最大重试次数，发票提取失败")
	}

	// ---- 输出结果 ----
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("提取结果（已格式化为可读结构）：")
	fmt.Printf("发票号码: %s\n", result.InvoiceNumber)
	fmt.Printf("开票日期: %s\n", result.InvoiceDate)
	fmt.Printf("销售方: %s\n", result.SellerName)
	fmt.Printf("购买方: %s\n", result.BuyerName)
	fmt.Printf("含税金额: %.2f\n", result.TotalAmount)
	fmt.Printf("税额: %.2f\n", result.TaxAmount)
	fmt.Println("商品明细:")
	for i, item := range result.Items {
		fmt.Printf("  %d. %s x %d = %.2f\n", i+1, item.Name, item.Quantity, item.Amount)
	}

	// ---- 结构化输出节省的工时对比 ----
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("结构化收益分析：")
	fmt.Printf("• 原始 OCR 文本长度: %d 字符\n", len(ocrText))
	jsonBytes, _ := json.MarshalIndent(result, "", "  ")
	fmt.Printf("• 结构化 JSON 长度: %d 字符\n", len(jsonBytes))
	fmt.Printf("• 压缩率: %.1f%%\n", float64(len(jsonBytes))/float64(len(ocrText))*100)
	fmt.Println("• 可直接写入数据库 / 导入财务系统 / 归档")
}
