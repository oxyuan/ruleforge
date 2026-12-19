package engine_test

import (
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func newShortCircuitEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng, err := engine.New(testkit.Registry(), engine.WithEvaluationMode(engine.ShortCircuitEvaluation))
	if err != nil {
		t.Fatalf("构造短路引擎失败: %v", err)
	}
	return eng
}

func TestEvaluationModeTextAndParsing(t *testing.T) {
	if engine.FullEvaluation.String() != "full" || engine.ShortCircuitEvaluation.String() != "short_circuit" {
		t.Fatalf("求值模式文本不正确: %s %s", engine.FullEvaluation, engine.ShortCircuitEvaluation)
	}
	if got := engine.EvaluationMode(99).String(); !strings.Contains(got, "unknown(99)") {
		t.Fatalf("未知求值模式文本不正确: %s", got)
	}
	tests := []struct {
		value   string
		want    engine.EvaluationMode
		wantErr bool
	}{
		{value: "", want: engine.FullEvaluation},
		{value: "full", want: engine.FullEvaluation},
		{value: "short_circuit", want: engine.ShortCircuitEvaluation},
		{value: "short", wantErr: true},
	}
	for _, test := range tests {
		mode, err := engine.ParseEvaluationMode(test.value)
		if test.wantErr {
			if err == nil || !strings.Contains(err.Error(), "不支持的求值模式") {
				t.Fatalf("非法模式 %q 应解析失败: %v", test.value, err)
			}
			continue
		}
		if err != nil || mode != test.want {
			t.Fatalf("模式 %q 解析不正确: mode=%v err=%v", test.value, mode, err)
		}
	}
}

func TestEvaluationModeDefaultsToFull(t *testing.T) {
	eng := newTestEngine(t)
	if eng.EvaluationMode() != engine.FullEvaluation {
		t.Fatalf("默认求值策略应为全量求值: %v", eng.EvaluationMode())
	}
	mustEng := engine.MustNew(testkit.Registry(), engine.WithEvaluationMode(engine.ShortCircuitEvaluation))
	if mustEng.EvaluationMode() != engine.ShortCircuitEvaluation {
		t.Fatalf("MustNew 应应用求值策略选项: %v", mustEng.EvaluationMode())
	}
}

func TestShortCircuitEvaluationSkipsRedundantRightBranch(t *testing.T) {
	eng := newShortCircuitEngine(t)
	if eng.EvaluationMode() != engine.ShortCircuitEvaluation {
		t.Fatalf("求值策略配置未生效: %v", eng.EvaluationMode())
	}

	orTokens := testkit.JoinTokens(rule.OpOr,
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"),
	)
	orResult := eng.Match(orTokens, rule.NewContext().Set("statuses", []int{2}).Set("tags", []int{}))
	if !orResult.Matched {
		t.Fatalf("左分支为真时 OR 应匹配: %s", orResult.Trace)
	}
	wantOrTrace := "✓ OR\n" +
		"├── ✓ 状态 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)\n" +
		"└── 右侧分支短路跳过\n"
	if orResult.Trace != wantOrTrace {
		t.Fatalf("短路 OR 追踪不符合预期:\ngot:\n%s\nwant:\n%s", orResult.Trace, wantOrTrace)
	}

	andTokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	andResult := eng.Match(andTokens, rule.NewContext().Set("tags", []int{}).Set("statuses", []int{2}))
	if andResult.Matched {
		t.Fatalf("左分支为假时 AND 不应匹配: %s", andResult.Trace)
	}
	wantAndTrace := "✗ AND\n" +
		"├── ✗ 标签 等于 [1]: 实际=[], 期望=[1] (实际值为空或数量不匹配)\n" +
		"└── 右侧分支短路跳过\n"
	if andResult.Trace != wantAndTrace {
		t.Fatalf("短路 AND 追踪不符合预期:\ngot:\n%s\nwant:\n%s", andResult.Trace, wantAndTrace)
	}
}

func TestShortCircuitEvaluationEvaluatesNecessaryRightBranch(t *testing.T) {
	eng := newShortCircuitEngine(t)

	orTokens := testkit.JoinTokens(rule.OpOr,
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"),
	)
	orResult := eng.Match(orTokens, rule.NewContext().Set("statuses", []int{}).Set("tags", []int{8}))
	if !orResult.Matched {
		t.Fatalf("左分支为假时 OR 应继续求值右分支: %s", orResult.Trace)
	}
	if !strings.Contains(orResult.Trace, "标签") || strings.Contains(orResult.Trace, "短路跳过") {
		t.Fatalf("OR 右分支应被执行: %s", orResult.Trace)
	}

	andTokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	andResult := eng.Match(andTokens, rule.NewContext().Set("tags", []int{1}).Set("statuses", []int{2}))
	if !andResult.Matched {
		t.Fatalf("左分支为真时 AND 应继续求值右分支: %s", andResult.Trace)
	}
	if !strings.Contains(andResult.Trace, "状态") || strings.Contains(andResult.Trace, "短路跳过") {
		t.Fatalf("AND 右分支应被执行: %s", andResult.Trace)
	}
}

func TestShortCircuitEvaluationAppliesToNestedNodes(t *testing.T) {
	eng := newShortCircuitEngine(t)

	innerAnd := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	tokens := testkit.JoinTokens(rule.OpOr,
		innerAnd,
		testkit.ComparisonTokens(testkit.CodePriority, rule.OpEqual, "8"),
	)
	context := rule.NewContext().
		Set("tags", []int{}).
		Set("statuses", []int{}).
		Set("priorities", []int{8})

	result := eng.Match(tokens, context)
	if !result.Matched {
		t.Fatalf("嵌套短路求值结果不正确: %s", result.Trace)
	}
	if strings.Contains(result.Trace, "状态") {
		t.Fatalf("内层 AND 短路后不应求值状态分支: %s", result.Trace)
	}
	if !strings.Contains(result.Trace, "优先级") {
		t.Fatalf("外层 OR 应继续求值右分支: %s", result.Trace)
	}
}

func TestTraceSwitchControlsEvaluationTrace(t *testing.T) {
	eng, err := engine.New(testkit.Registry(), engine.WithTrace(false))
	if err != nil {
		t.Fatalf("构造无追踪引擎失败: %v", err)
	}
	if eng.TraceEnabled() {
		t.Fatal("WithTrace(false) 应关闭求值追踪")
	}
	tokens := testkit.InnerComplexTokens()
	context := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})

	matched := eng.Match(tokens, context)
	if matched.Err != nil || !matched.Matched {
		t.Fatalf("无追踪匹配结果不正确: %+v", matched)
	}
	if matched.Trace != "" || len(matched.TraceEntries) != 0 {
		t.Fatalf("关闭追踪后不应生成追踪内容: %+v", matched)
	}

	miss := eng.Match(tokens, rule.NewContext())
	if miss.Err != nil || miss.Matched {
		t.Fatalf("无追踪未命中结果不正确: %+v", miss)
	}
	if miss.Trace != "" || len(miss.TraceEntries) != 0 {
		t.Fatalf("关闭追踪后未命中不应生成追踪内容: %+v", miss)
	}

	invalid := eng.Match(testkit.ComparisonTokens(999, rule.OpEqual, "1"), context)
	if invalid.Matched || invalid.Err == nil || invalid.Trace != "" || len(invalid.TraceEntries) != 0 {
		t.Fatalf("关闭追踪后校验失败应只返回错误: %+v", invalid)
	}
	emptyContext := eng.Match(tokens, nil)
	if emptyContext.Matched || emptyContext.Err == nil || emptyContext.Trace != "" {
		t.Fatalf("关闭追踪后空上下文应只返回错误: %+v", emptyContext)
	}
	doc := rule.NewDocument("", tokens)
	if result := eng.MatchDocument(doc, nil); result.Err == nil || result.Trace != "" {
		t.Fatalf("关闭追踪后文档匹配失败应只返回错误: %+v", result)
	}

	node, err := eng.Compile(tokens)
	if err != nil {
		t.Fatalf("编译规则失败: %v", err)
	}
	nodeResult := eng.MatchNode(node, context)
	if nodeResult.Err != nil || !nodeResult.Matched || nodeResult.Trace != "" || len(nodeResult.TraceEntries) != 0 {
		t.Fatalf("无追踪 MatchNode 结果不正确: %+v", nodeResult)
	}
	trace := rule.NewTrace()
	if !eng.Evaluate(node, context, trace) || len(trace.Entries()) == 0 {
		t.Fatalf("Evaluate 传入非空 Trace 时应记录追踪: %s", trace.String())
	}
	if !eng.Evaluate(node, context, nil) {
		t.Fatal("Evaluate 传入 nil Trace 时仍应完成求值")
	}
}
