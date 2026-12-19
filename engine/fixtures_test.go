package engine_test

import (
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
)

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		t.Fatalf("构造引擎失败: %v", err)
	}
	return eng
}
