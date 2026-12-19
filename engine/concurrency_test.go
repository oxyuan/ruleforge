package engine_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestConcurrentEngineUsage(t *testing.T) {
	eng := newTestEngine(t)
	tokens := testkit.InnerComplexTokens()
	node, err := eng.Compile(tokens)
	if err != nil {
		t.Fatalf("编译规则失败: %v", err)
	}
	context := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})

	const workers = 16
	const iterations = 50
	start := make(chan struct{})
	failures := make(chan string, workers)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				if result := eng.Match(tokens, context); result.Err != nil || !result.Matched || len(result.TraceEntries) == 0 {
					failures <- fmt.Sprintf("worker %d Match 失败: %+v", worker, result)
					return
				}
				if result := eng.MatchNode(node, context); result.Err != nil || !result.Matched {
					failures <- fmt.Sprintf("worker %d MatchNode 失败: %+v", worker, result)
					return
				}
				if err := eng.Validate(tokens); err != nil {
					failures <- fmt.Sprintf("worker %d Validate 失败: %v", worker, err)
					return
				}
				trace := rule.NewTrace()
				if !eng.Evaluate(node, context, trace) || len(trace.Entries()) == 0 {
					failures <- fmt.Sprintf("worker %d Evaluate 失败: %s", worker, trace.String())
					return
				}
			}
		}(worker)
	}
	close(start)
	wg.Wait()
	close(failures)
	for message := range failures {
		t.Fatal(message)
	}
}
