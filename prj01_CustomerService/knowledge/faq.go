package knowledge

import (
	"context"
	"fmt"
	"math"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
)

type FAQModule struct {
	rag *einoxrag.SimpleRAG
}

func NewFAQModule(ctx context.Context, embedder einoxrag.Embedder) *FAQModule {
	return &FAQModule{
		rag: einoxrag.NewSimpleRAG(embedder, 3),
	}
}

func (m *FAQModule) InitKnowledge(ctx context.Context) error {
	faqEntries := []struct {
		content  string
		category string
	}{
		{
			content:  "退货政策：自签收之日起7天内，商品完好不影响二次销售可申请退货。退货需保持商品原包装完整，赠品一并退回。退款将在收到退货后3-5个工作日原路返回。",
			category: "退换货",
		},
		{
			content:  "换货政策：自签收之日起15天内，商品出现质量问题可申请换货。换货免运费，由平台承担。换货处理周期为收到退货后2-3个工作日发出新商品。",
			category: "退换货",
		},
		{
			content:  "物流时效：全国大部分地区下单后24小时内发货，顺丰/京东快递配送。一线城市1-2天送达，二三线城市2-4天送达，偏远地区5-7天送达。",
			category: "物流配送",
		},
		{
			content:  "运费规则：订单满99元包邮，不满99元收取8元运费。偏远地区（新疆、西藏、青海）满199元包邮，不满199元收取15元运费。",
			category: "物流配送",
		},
		{
			content:  "支付方式：支持微信支付、支付宝、银联云闪付、信用卡分期（3/6/12期）。部分商品支持货到付款。使用优惠券请在提交订单时选择。",
			category: "支付",
		},
		{
			content:  "售后保障：所有商品享受国家三包政策。电子数码产品提供1年质保，服装鞋帽提供30天质保。质保期内非人为损坏免费维修或更换。",
			category: "售后服务",
		},
		{
			content:  "商品信息查询：可在商品详情页查看规格参数、用户评价、库存状态。如对商品有疑问，可联系在线客服或拨打客服热线 400-888-9999（工作日 9:00-18:00）。",
			category: "商品咨询",
		},
		{
			content:  "发票政策：支持开具电子发票和纸质发票。电子发票在确认收货后自动发送至注册邮箱。纸质发票随商品一同寄出。发票抬头支持个人和公司。",
			category: "发票",
		},
	}

	for _, entry := range faqEntries {
		if err := m.rag.AddText(ctx, entry.content, map[string]any{
			"category": entry.category,
		}); err != nil {
			return fmt.Errorf("添加 FAQ 条目到知识库失败: %w", err)
		}
	}

	return nil
}

func (m *FAQModule) Search(ctx context.Context, query string) (string, []*einoxrag.Document, error) {
	return m.rag.Query(ctx, query)
}

type MockEmbedder struct {
	Dimension int
}

func NewMockEmbedder(dim int) *MockEmbedder {
	return &MockEmbedder{Dimension: dim}
}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	vectors := make([][]float64, len(texts))
	for i, text := range texts {
		vectors[i] = e.generateVector(text)
	}
	return vectors, nil
}

func (e *MockEmbedder) generateVector(text string) []float64 {
	vec := make([]float64, e.Dimension)
	for i := 0; i < e.Dimension && i < len(text); i++ {
		vec[i] = float64(text[i]) / 255.0
	}
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}
