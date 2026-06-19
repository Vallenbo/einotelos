package main

// ExecutionPlan 包含一个有序的执行步骤列表。
type ExecutionPlan struct {
	Steps []ExecutionStep
}

// ExecutionStep 定义单步任务。
type ExecutionStep struct {
	ID          string
	Description string
	AgentName   string
	DependsOn   string
}
