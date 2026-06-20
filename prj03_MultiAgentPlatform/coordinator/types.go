package coordinator

import "github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/executor"

type TaskResult struct {
	AgentName  string
	Result     string
	Confidence float64
}

type DecomposedResult struct {
	Task     string
	SubTasks []executor.SubTaskResult
	Summary  string
}

type DebateArgument struct {
	AgentName string
	Position  string
	Argument  string
}

type DebateResult struct {
	Topic     string
	Arguments []DebateArgument
	Summary   string
}
