package main

// CalculatorParams 绑定 InvokableRun 入参的 JSON schema，与 Info 中的 ParamsOneOf 保持对应。
type CalculatorParams struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
}

// CalculatorResult 定义了标准化的工具返回格式，包含 result 和 error 两个字段。
// 即使发生除零等错误，也通过 JSON error 字段返回而非直接返回 Go error，
// 这是为了让 LLM 能理解错误原因并做出下一步决策。
type CalculatorResult struct {
	Result float64 `json:"result"`
	Error  string  `json:"error,omitempty"`
}
