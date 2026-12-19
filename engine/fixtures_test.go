package engine_test

import (
	"testing"

	"ruleforge/engine"
	"ruleforge/internal/testkit"
)

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		t.Fatalf("构造引擎失败: %v", err)
	}
	return eng
}
