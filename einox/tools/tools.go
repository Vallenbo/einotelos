// Package tools 提供 LLM 可调用的工具（Function Calling）。
// 每个工具实现 Eino 的 tool.BaseTool 接口，包含工具描述（Info）和执行逻辑（InvokableRun）。
// 这里演示了两种实现风格：
// 1. 手动实现接口（CalculatorTool、WeatherTool）—— 适合复杂工具
// 2. 使用 utils.NewTool 快捷方式（TimeTool、SearchTool）—— 适合简单工具
package tools

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// GetAllTools 返回所有可用工具列表。
// 供 server 层注册到 ChatModel 和 ToolsNode 使用。
func GetAllTools() []tool.BaseTool {
	return []tool.BaseTool{
		&CalculatorTool{},
		NewWeatherTool(),
		NewTimeTool(),
		NewSearchTool(),
	}
}

// GetToolInfos 获取所有工具的 ToolInfo 描述。
// ToolInfo 描述了工具的名称、用途和参数，LLM 根据这些信息决定何时调用哪个工具。
func GetToolInfos(ctx context.Context, tools []tool.BaseTool) ([]*schema.ToolInfo, error) {
	infos := make([]*schema.ToolInfo, 0, len(tools))
	for _, t := range tools {
		info, err := t.Info(ctx)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}
