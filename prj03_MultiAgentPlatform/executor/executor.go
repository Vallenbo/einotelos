package executor

import (
	"context"
	"fmt"
	"sync"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/registry"
)

type SubTaskResult struct {
	SubTask   string
	AgentName string
	Result    string
}

const maxConcurrency = 3

type ParallelExecutor struct {
	chatModel     *llm.ChatModel
	registry      *registry.AgentRegistry
	maxConcurrent int
}

func NewParallelExecutor(model *llm.ChatModel, reg *registry.AgentRegistry) *ParallelExecutor {
	return &ParallelExecutor{
		chatModel:     model,
		registry:      reg,
		maxConcurrent: maxConcurrency,
	}
}

func (e *ParallelExecutor) ExecuteSubtasks(ctx context.Context, subtasks []string) ([]SubTaskResult, error) {
	results := make([]SubTaskResult, len(subtasks))
	sem := make(chan struct{}, e.maxConcurrent)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for i, subtask := range subtasks {
		wg.Add(1)
		go func(idx int, task string) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			agent, agentName, err := e.registry.SelectBest(ctx, task, e.chatModel)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("子任务 [%s] 选择 Agent 失败: %w", task, err)
				}
				mu.Unlock()
				return
			}

			result, err := agent.Process(ctx, task)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("子任务 [%s] 执行失败: %w", task, err)
				}
				mu.Unlock()
				return
			}

			results[idx] = SubTaskResult{
				SubTask:   task,
				AgentName: agentName,
				Result:    result,
			}
		}(i, subtask)
	}

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return results, nil
}

func (e *ParallelExecutor) ExecuteSequential(ctx context.Context, subtasks []string) ([]SubTaskResult, error) {
	results := make([]SubTaskResult, 0, len(subtasks))

	for _, subtask := range subtasks {
		agent, agentName, err := e.registry.SelectBest(ctx, subtask, e.chatModel)
		if err != nil {
			return nil, fmt.Errorf("子任务 [%s] 选择 Agent 失败: %w", subtask, err)
		}

		result, err := agent.Process(ctx, subtask)
		if err != nil {
			return nil, fmt.Errorf("子任务 [%s] 执行失败: %w", subtask, err)
		}

		results = append(results, SubTaskResult{
			SubTask:   subtask,
			AgentName: agentName,
			Result:    result,
		})
	}

	return results, nil
}
