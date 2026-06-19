package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// WeatherTool 天气查询工具（模拟数据）。
// 演示手动实现 tool.BaseTool 接口的第二种风格。
// 实际使用时替换为真实天气 API 调用。
type WeatherTool struct {
	data map[string]map[string]string
}

func NewWeatherTool() *WeatherTool {
	return &WeatherTool{
		data: map[string]map[string]string{
			"北京": {"temperature": "25°C", "condition": "晴天", "humidity": "45%", "wind": "北风3级"},
			"上海": {"temperature": "28°C", "condition": "多云", "humidity": "65%", "wind": "东南风2级"},
			"深圳": {"temperature": "30°C", "condition": "阴天", "humidity": "75%", "wind": "南风4级"},
			"杭州": {"temperature": "26°C", "condition": "晴天", "humidity": "55%", "wind": "东风2级"},
			"成都": {"temperature": "22°C", "condition": "小雨", "humidity": "80%", "wind": "微风"},
		},
	}
}

type WeatherParams struct {
	City string `json:"city"`
}

func (t *WeatherTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "get_weather",
		Desc: "查询指定城市的天气信息，包括温度、天气状况、湿度和风力",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"city": {
				Type:     "string",
				Desc:     "城市名称，例如：北京、上海、深圳",
				Required: true,
			},
		}),
	}, nil
}

func (t *WeatherTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params WeatherParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", err
	}

	weather, exists := t.data[params.City]
	if !exists {
		result := map[string]string{"error": fmt.Sprintf("暂无 %s 的天气数据", params.City)}
		b, _ := json.Marshal(result)
		return string(b), nil
	}

	b, _ := json.Marshal(weather)
	return string(b), nil
}
