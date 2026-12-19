package engine_test

import (
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestEvaluateInvalidNodes(t *testing.T) {
	eng := newTestEngine(t)
	context := rule.NewContext().Set("tags", []int{1})

	tests := []struct {
		name      string
		node      *rule.Node
		wantTrace string
	}{
		{
			name:      "比较节点缺少条件或值子树",
			node:      &rule.Node{Kind: rule.KindOperator, Operator: rule.OpEqual},
			wantTrace: "比较节点缺少条件或值子树",
		},
		{
			name: "比较节点子树类型非法",
			node: &rule.Node{
				Kind:     rule.KindOperator,
				Operator: rule.OpEqual,
				Left:     &rule.Node{Kind: rule.KindValue, Value: "1"},
				Right:    &rule.Node{Kind: rule.KindValue, Value: "1"},
			},
			wantTrace: "比较节点子树类型非法",
		},
		{
			name: "比较节点引用未注册条件",
			node: &rule.Node{
				Kind:     rule.KindOperator,
				Operator: rule.OpEqual,
				Left:     &rule.Node{Kind: rule.KindCondition, Code: 999},
				Right:    &rule.Node{Kind: rule.KindValue, Value: "1"},
			},
			wantTrace: "条件码未注册",
		},
		{
			name: "比较节点操作符无效",
			node: &rule.Node{
				Kind:     rule.KindOperator,
				Operator: 999,
				Left:     &rule.Node{Kind: rule.KindCondition, Code: testkit.CodeTag},
				Right:    &rule.Node{Kind: rule.KindValue, Value: "1"},
			},
			wantTrace: "不支持的操作",
		},
		{
			name:      "非操作符节点",
			node:      &rule.Node{Kind: rule.KindValue, Value: "1"},
			wantTrace: "非操作符节点",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			trace := rule.NewTrace()
			if eng.Evaluate(test.node, context, trace) {
				t.Fatal("非法节点求值应返回 false")
			}
			if !strings.Contains(trace.String(), test.wantTrace) {
				t.Fatalf("追踪应包含 %q: %s", test.wantTrace, trace.String())
			}
		})
	}
}

func TestTokensForNonComparisonNodes(t *testing.T) {
	eng := newTestEngine(t)

	if got := eng.Tokens(&rule.Node{Kind: rule.KindCondition, Code: testkit.CodeTag}); len(got) != 1 || got[0] != rule.NewConditionToken(testkit.CodeTag) {
		t.Fatalf("裸条件节点序列化不正确: %v", got)
	}
	if got := eng.Tokens(&rule.Node{Kind: rule.KindValue, Value: "1"}); len(got) != 1 || got[0] != rule.NewValueToken("1") {
		t.Fatalf("值节点序列化不正确: %v", got)
	}
}

func TestCompileErrorsAndEmptyTree(t *testing.T) {
	eng := newTestEngine(t)

	if _, err := eng.Compile(nil); err == nil || !strings.Contains(err.Error(), "规则 Token 列表为空") {
		t.Fatalf("空规则编译应报错: %v", err)
	}
	if _, err := eng.Compile([]rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}); err == nil {
		t.Fatal("非法规则编译应报错")
	}
	if _, err := eng.Compile([]rule.Token{rule.NewValueToken("1")}); err == nil || !strings.Contains(err.Error(), "第 1 个 Token 类型非法") {
		t.Fatalf("孤立值 Token 应报错: %v", err)
	}
	result := eng.Match([]rule.Token{rule.NewValueToken("1")}, rule.NewContext())
	if result.Matched || !strings.Contains(result.Trace, "规则校验失败") {
		t.Fatalf("孤立值 Token 应返回规则校验失败追踪: %+v", result)
	}
}

func TestEngineConstruction(t *testing.T) {
	if _, err := engine.New(nil); err == nil {
		t.Fatal("空注册表应构造失败")
	}
	eng := newTestEngine(t)
	if eng.Registry() == nil {
		t.Fatal("Engine 应持有注册表")
	}
	if !eng.TraceEnabled() {
		t.Fatal("Engine 默认应开启求值追踪")
	}
	if _, err := engine.New(testkit.Registry(), engine.WithEvaluationMode(engine.EvaluationMode(99))); err == nil || !strings.Contains(err.Error(), "不支持的求值模式") {
		t.Fatalf("未知求值模式应构造失败: %v", err)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("非法引擎构造应触发 panic")
		}
	}()
	engine.MustNew(nil)
}
