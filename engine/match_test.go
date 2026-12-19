package engine_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestMatchSimpleComplexAndLogging(t *testing.T) {
	eng := newTestEngine(t)

	context := rule.NewContext().Set("tags", []int{1})
	result := eng.Match(testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"), context)
	if !result.Matched {
		t.Fatalf("规则应匹配: %s", result.Trace)
	}
	wantTrace := "✓ 标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)\n"
	if result.Trace != wantTrace {
		t.Fatalf("单条件追踪不符合预期:\ngot:  %q\nwant: %q", result.Trace, wantTrace)
	}

	miss := eng.Match(testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"), context)
	if miss.Matched {
		t.Fatal("实际值与期望值不同时不应匹配")
	}
	if !strings.Contains(miss.Trace, "✗") || !strings.Contains(miss.Trace, "标签") {
		t.Fatalf("失败追踪应包含条件与失败标记: %s", miss.Trace)
	}

	andTokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	andContext := rule.NewContext().Set("tags", []int{1}).Set("statuses", []int{2})
	andResult := eng.Match(andTokens, andContext)
	if !andResult.Matched {
		t.Fatalf("AND 规则应匹配: %s", andResult.Trace)
	}
	wantAndTrace := "✓ AND\n" +
		"├── ✓ 标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)\n" +
		"└── ✓ 状态 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)\n"
	if andResult.Trace != wantAndTrace {
		t.Fatalf("AND 追踪不符合预期:\ngot:\n%s\nwant:\n%s", andResult.Trace, wantAndTrace)
	}

	innerTokens := testkit.InnerComplexTokens()
	innerContext := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})
	innerResult := eng.Match(innerTokens, innerContext)
	if !innerResult.Matched {
		t.Fatalf("复合规则应匹配: %s", innerResult.Trace)
	}
	wantInnerTrace := "✓ AND\n" +
		"├── ✓ 标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)\n" +
		"└── ✓ OR\n" +
		"    ├── ✓ 优先级 不包含 [2,3]: 实际=[8], 期望=[2, 3]\n" +
		"    └── ✓ 状态 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)\n"
	if innerResult.Trace != wantInnerTrace {
		t.Fatalf("复合规则追踪不符合预期:\ngot:\n%s\nwant:\n%s", innerResult.Trace, wantInnerTrace)
	}
}

func TestFullEvaluationDoesNotShortCircuit(t *testing.T) {
	eng := newTestEngine(t)

	orTokens := testkit.JoinTokens(rule.OpOr,
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"),
	)
	orContext := rule.NewContext().Set("statuses", []int{2}).Set("tags", []int{})
	orResult := eng.Match(orTokens, orContext)
	if !orResult.Matched {
		t.Fatalf("左分支为真时 OR 应匹配: %s", orResult.Trace)
	}
	if !strings.Contains(orResult.Trace, "标签") {
		t.Fatalf("OR 不短路，右分支必须留下追踪: %s", orResult.Trace)
	}

	andTokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	andResult := eng.Match(andTokens, rule.NewContext())
	if andResult.Matched {
		t.Fatal("实际值为空时 AND 不应匹配")
	}
	if !strings.Contains(andResult.Trace, "标签") || !strings.Contains(andResult.Trace, "状态") {
		t.Fatalf("AND 不短路，左右分支都必须留下追踪: %s", andResult.Trace)
	}
}

func TestSetSemantics(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name     string
		actual   []int
		op       rule.Operator
		raw      string
		want     bool
		traceHas string
	}{
		{name: "EQUAL 集合完全相等", actual: []int{1, 8}, op: rule.OpEqual, raw: "8,1", want: true},
		{name: "EQUAL 部分匹配", actual: []int{1, 8}, op: rule.OpEqual, raw: "1", want: false},
		{name: "EQUAL 超集不匹配", actual: []int{1, 8}, op: rule.OpEqual, raw: "1,8,2", want: false},
		{name: "EQUAL 实际值去重", actual: []int{1, 1, 8}, op: rule.OpEqual, raw: "1,8", want: true},
		{name: "EQUAL 期望值重复", actual: []int{1, 8}, op: rule.OpEqual, raw: "1,1", want: false},
		{name: "EQUAL 实际值为空", actual: nil, op: rule.OpEqual, raw: "1", want: false, traceHas: "实际值为空或数量不匹配"},
		{name: "NOT_EQUAL 有交集不成立", actual: []int{1, 8}, op: rule.OpNotEqual, raw: "1", want: false, traceHas: "存在交集"},
		{name: "NOT_EQUAL 完全不相交成立", actual: []int{1, 8}, op: rule.OpNotEqual, raw: "2", want: true},
		{name: "NOT_EQUAL 实际值为空成立", actual: nil, op: rule.OpNotEqual, raw: "1", want: true, traceHas: "实际值为空"},
		{name: "IN 有交集成立", actual: []int{1}, op: rule.OpIn, raw: "1,8", want: true},
		{name: "IN 无交集不成立", actual: []int{2}, op: rule.OpIn, raw: "1,8", want: false},
		{name: "IN 实际值为空不成立", actual: nil, op: rule.OpIn, raw: "1", want: false, traceHas: "实际值为空"},
		{name: "NOT_IN 有交集不成立", actual: []int{1}, op: rule.OpNotIn, raw: "1,8", want: false, traceHas: "存在交集"},
		{name: "NOT_IN 无交集成立", actual: []int{2}, op: rule.OpNotIn, raw: "1,8", want: true},
		{name: "NOT_IN 实际值为空成立", actual: nil, op: rule.OpNotIn, raw: "1", want: true, traceHas: "实际值为空"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := rule.NewContext().Set("tags", test.actual)
			result := eng.Match(testkit.ComparisonTokens(testkit.CodeTag, test.op, test.raw), context)
			if result.Matched != test.want {
				t.Fatalf("匹配结果不正确: got %v want %v, trace: %s", result.Matched, test.want, result.Trace)
			}
			if test.traceHas != "" && !strings.Contains(result.Trace, test.traceHas) {
				t.Fatalf("追踪应包含 %q: %s", test.traceHas, result.Trace)
			}
		})
	}
}

func TestIntegerComparisonSemantics(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name     string
		actual   []int
		op       rule.Operator
		raw      string
		want     bool
		traceHas string
	}{
		{name: "5 大于 5 不成立", actual: []int{5}, op: rule.OpGreaterThan, raw: "5", want: false, traceHas: "5 <= 5"},
		{name: "5 大于等于 5 成立", actual: []int{5}, op: rule.OpGreaterThanOrEqual, raw: "5", want: true},
		{name: "5 小于 5 不成立", actual: []int{5}, op: rule.OpLessThan, raw: "5", want: false, traceHas: "5 >= 5"},
		{name: "5 小于等于 5 成立", actual: []int{5}, op: rule.OpLessThanOrEqual, raw: "5", want: true},
		{name: "5 大于 4 成立", actual: []int{5}, op: rule.OpGreaterThan, raw: "4", want: true},
		{name: "5 等于 5 成立", actual: []int{5}, op: rule.OpEqual, raw: "5", want: true},
		{name: "多值全部满足", actual: []int{5, 6}, op: rule.OpGreaterThan, raw: "4", want: true},
		{name: "多值任一不满足", actual: []int{4, 5}, op: rule.OpGreaterThan, raw: "5", want: false, traceHas: "4 <= 5"},
		{name: "实际值为空不成立", actual: nil, op: rule.OpGreaterThan, raw: "4", want: false, traceHas: "实际值为空"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := rule.NewContext().Set("scores", test.actual)
			result := eng.Match(testkit.ComparisonTokens(testkit.CodeScore, test.op, test.raw), context)
			if result.Matched != test.want {
				t.Fatalf("匹配结果不正确: got %v want %v, trace: %s", result.Matched, test.want, result.Trace)
			}
			if test.traceHas != "" && !strings.Contains(result.Trace, test.traceHas) {
				t.Fatalf("追踪应包含 %q: %s", test.traceHas, result.Trace)
			}
		})
	}

	invalid := eng.Match(testkit.ComparisonTokens(testkit.CodeScore, rule.OpGreaterThan, "abc"),
		rule.NewContext().Set("scores", []int{1}))
	if invalid.Matched {
		t.Fatal("期望值不是整数时不应匹配")
	}
	if !strings.Contains(invalid.Trace, "不是合法整数") {
		t.Fatalf("非法整数值应在校验阶段拦截: %s", invalid.Trace)
	}
}

func TestDateComparisonSemantics(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name     string
		actual   time.Time
		op       rule.Operator
		raw      string
		want     bool
		traceHas string
	}{
		{name: "晚于较早日期", actual: testkit.MustTime("2023-06-01"), op: rule.OpGreaterThan, raw: "2023-01-01", want: true},
		{name: "等于边界", actual: testkit.MustTime("2023-06-01"), op: rule.OpGreaterThanOrEqual, raw: "2023-06-01", want: true},
		{name: "早于较晚日期", actual: testkit.MustTime("2023-06-01"), op: rule.OpLessThan, raw: "2023-06-02", want: true},
		{name: "小于等于边界", actual: testkit.MustTime("2023-06-01"), op: rule.OpLessThanOrEqual, raw: "2023-06-01", want: true},
		{name: "晚于较晚日期不成立", actual: testkit.MustTime("2023-06-01"), op: rule.OpGreaterThan, raw: "2023-06-02", want: false},
		{name: "早于较早日期不成立", actual: testkit.MustTime("2023-06-01"), op: rule.OpLessThan, raw: "2023-01-01", want: false},
		{name: "实际日期为零值", actual: time.Time{}, op: rule.OpGreaterThan, raw: "2023-01-01", want: false, traceHas: "实际日期为空"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := rule.NewContext().Set("occurredAt", test.actual)
			result := eng.Match(testkit.ComparisonTokens(testkit.CodeOccurredAt, test.op, test.raw), context)
			if result.Matched != test.want {
				t.Fatalf("匹配结果不正确: got %v want %v, trace: %s", result.Matched, test.want, result.Trace)
			}
			if test.traceHas != "" && !strings.Contains(result.Trace, test.traceHas) {
				t.Fatalf("追踪应包含 %q: %s", test.traceHas, result.Trace)
			}
		})
	}

	missing := eng.Match(testkit.ComparisonTokens(testkit.CodeOccurredAt, rule.OpGreaterThan, "2023-01-01"), rule.NewContext())
	if missing.Matched || !strings.Contains(missing.Trace, "实际日期为空") {
		t.Fatalf("上下文缺失日期时应不匹配并留下追踪: %+v", missing)
	}

	invalid := eng.Match(testkit.ComparisonTokens(testkit.CodeOccurredAt, rule.OpGreaterThan, "bad-date"),
		rule.NewContext().Set("occurredAt", testkit.MustTime("2023-06-01")))
	if invalid.Matched || !strings.Contains(invalid.Trace, "日期格式非法") {
		t.Fatalf("非法日期应在校验阶段拦截: %+v", invalid)
	}
}

func TestSpecialConditionSemantics(t *testing.T) {
	eng := newTestEngine(t)

	newContext := func(asOf string, dates map[int]time.Time) *rule.Context {
		return rule.NewContext().
			Set("asOfDate", testkit.MustTime(asOf)).
			Set("referenceDates", dates)
	}
	dates := map[int]time.Time{
		1: testkit.MustTime("2023-01-01"),
		2: testkit.MustTime("2023-12-31"),
	}

	tests := []struct {
		name     string
		context  *rule.Context
		op       rule.Operator
		raw      string
		want     bool
		traceHas string
	}{
		{
			name:    "基准日期早于结束时间",
			context: newContext("2023-06-01", dates),
			op:      rule.OpLessThanOrEqual,
			raw:     "2",
			want:    true,
		},
		{
			name:    "基准日期晚于结束时间",
			context: newContext("2023-06-01", dates),
			op:      rule.OpGreaterThan,
			raw:     "2",
			want:    false,
		},
		{
			name:    "基准日期晚于开始时间",
			context: newContext("2023-06-01", dates),
			op:      rule.OpGreaterThan,
			raw:     "1",
			want:    true,
		},
		{
			name:    "终止时间缺失视为不限制上限",
			context: newContext("2023-06-01", dates),
			op:      rule.OpLessThanOrEqual,
			raw:     "3",
			want:    true,
		},
		{
			name:    "终止时间为历史占位值视为不限制上限",
			context: newContext("2023-06-01", map[int]time.Time{3: testkit.MustTime("1970-01-01")}),
			op:      rule.OpLessThanOrEqual,
			raw:     "3",
			want:    true,
		},
		{
			name:    "终止时间为实际日期",
			context: newContext("2023-06-01", map[int]time.Time{3: testkit.MustTime("2023-03-01")}),
			op:      rule.OpLessThanOrEqual,
			raw:     "3",
			want:    false,
		},
		{
			name:     "非终止时间类型缺失日期",
			context:  newContext("2023-06-01", map[int]time.Time{}),
			op:       rule.OpLessThanOrEqual,
			raw:      "2",
			want:     false,
			traceHas: "未找到对应日期",
		},
		{
			name:     "基准日期缺失",
			context:  rule.NewContext().Set("referenceDates", dates),
			op:       rule.OpLessThanOrEqual,
			raw:      "2",
			want:     false,
			traceHas: "基准日期为空",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := eng.Match(testkit.ComparisonTokens(testkit.CodeReferenceDate, test.op, test.raw), test.context)
			if result.Matched != test.want {
				t.Fatalf("匹配结果不正确: got %v want %v, trace: %s", result.Matched, test.want, result.Trace)
			}
			if test.traceHas != "" && !strings.Contains(result.Trace, test.traceHas) {
				t.Fatalf("追踪应包含 %q: %s", test.traceHas, result.Trace)
			}
		})
	}
}

func TestMatchRejectsInvalidRulesAndContexts(t *testing.T) {
	eng := newTestEngine(t)

	emptyRule := eng.Match(nil, rule.NewContext())
	if emptyRule.Matched || emptyRule.Err == nil || !strings.Contains(emptyRule.Trace, "规则 Token 列表为空") {
		t.Fatalf("空规则应返回错误结果: %+v", emptyRule)
	}
	emptyContext := eng.Match(testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"), nil)
	if emptyContext.Matched || emptyContext.Err == nil || !strings.Contains(emptyContext.Trace, "匹配上下文不能为空") {
		t.Fatalf("空上下文应返回错误结果: %+v", emptyContext)
	}

	invalidCondition := eng.Match(testkit.ComparisonTokens(999, rule.OpEqual, "1"), rule.NewContext())
	if invalidCondition.Matched || invalidCondition.Err == nil || !strings.Contains(invalidCondition.Trace, "规则校验失败") ||
		!strings.Contains(invalidCondition.Trace, "无效的条件") {
		t.Fatalf("无效条件码应返回校验失败追踪: %+v", invalidCondition)
	}

	invalidOperator := eng.Match([]rule.Token{
		rule.NewConditionToken(testkit.CodeTag),
		{Kind: rule.KindOperator, Value: "999"},
		rule.NewValueToken("1"),
	}, rule.NewContext())
	if invalidOperator.Matched || !strings.Contains(invalidOperator.Trace, "无效的操作符") {
		t.Fatalf("无效操作符应返回校验失败追踪: %+v", invalidOperator)
	}

	malformed := eng.Match([]rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}, rule.NewContext())
	if malformed.Matched || !strings.Contains(malformed.Trace, "条件后必须跟随操作符") {
		t.Fatalf("结构错误应返回校验失败追踪: %+v", malformed)
	}

	bareConditionTokens := []rule.Token{
		rule.NewConditionToken(testkit.CodeTag),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
	}
	bareResult := eng.Match(bareConditionTokens, rule.NewContext().Set("statuses", []int{2}))
	if bareResult.Matched || !strings.Contains(bareResult.Trace, "条件后必须跟随比较操作符") {
		t.Fatalf("缺少比较的裸条件应校验失败: %+v", bareResult)
	}

	trace := rule.NewTrace()
	if eng.Evaluate(nil, rule.NewContext(), trace) || !strings.Contains(trace.String(), "节点为空") {
		t.Fatalf("空节点求值应失败并写入追踪: %s", trace.String())
	}
	trace.Reset()
	node := &rule.Node{Kind: rule.KindOperator, Operator: rule.OpEqual, Left: &rule.Node{Kind: rule.KindCondition, Code: testkit.CodeTag}, Right: &rule.Node{Kind: rule.KindValue, Value: "1"}}
	if eng.Evaluate(node, nil, trace) || !strings.Contains(trace.String(), "匹配上下文为空") {
		t.Fatalf("空上下文求值应失败并写入追踪: %s", trace.String())
	}
}

func TestMatchNodeAndStructuredTrace(t *testing.T) {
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

	fromTokens := eng.Match(tokens, context)
	fromNode := eng.MatchNode(node, context)
	if fromNode.Err != nil || !fromNode.Matched || fromTokens.Err != nil {
		t.Fatalf("匹配结果不正确: tokens=%+v node=%+v", fromTokens, fromNode)
	}
	if fromNode.Trace != fromTokens.Trace {
		t.Fatalf("已编译节点与 Token 匹配追踪应一致:\ngot:  %s\nwant: %s", fromNode.Trace, fromTokens.Trace)
	}
	if len(fromNode.TraceEntries) == 0 || len(fromNode.TraceEntries) != len(fromTokens.TraceEntries) {
		t.Fatalf("结构化追踪数量不正确: %+v", fromNode.TraceEntries)
	}
	root := fromNode.TraceEntries[0]
	if root.Kind != rule.TraceKindGroup || root.Message != "AND" || root.Passed == nil || !*root.Passed {
		t.Fatalf("根逻辑节点不正确: %+v", root)
	}
	if len(root.Children) != 2 {
		t.Fatalf("根逻辑节点应包含两个子节点: %+v", root.Children)
	}
	tagLeaf := root.Children[0]
	if tagLeaf.Kind != rule.TraceKindCondition || tagLeaf.Passed == nil || !*tagLeaf.Passed ||
		!strings.Contains(tagLeaf.Message, "标签") {
		t.Fatalf("条件叶子节点不正确: %+v", tagLeaf)
	}
	orNode := root.Children[1]
	if orNode.Kind != rule.TraceKindGroup || orNode.Message != "OR" || len(orNode.Children) != 2 {
		t.Fatalf("嵌套逻辑节点不正确: %+v", orNode)
	}

	encoded, err := json.Marshal(fromNode)
	if err != nil {
		t.Fatalf("序列化匹配结果失败: %v", err)
	}
	text := string(encoded)
	if !strings.Contains(text, `"traceEntries"`) || !strings.Contains(text, `"kind":"group"`) ||
		!strings.Contains(text, `"kind":"condition"`) {
		t.Fatalf("匹配结果 JSON 缺少结构化追踪字段: %s", text)
	}
	if strings.Contains(text, `"Err"`) || strings.Contains(text, `"err"`) {
		t.Fatalf("匹配结果 JSON 不应序列化错误接口: %s", text)
	}

	if result := eng.MatchNode(nil, context); result.Matched || result.Err == nil || !strings.Contains(result.Trace, "表达式树为空") {
		t.Fatalf("空节点应返回错误结果: %+v", result)
	}
	if result := eng.MatchNode(node, nil); result.Matched || result.Err == nil || !strings.Contains(result.Trace, "匹配上下文不能为空") {
		t.Fatalf("空上下文应返回错误结果: %+v", result)
	}
}

func TestReferencedCodesSourcesAndContainsCondition(t *testing.T) {
	eng := newTestEngine(t)

	tokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeActivity, rule.OpIn, "1"),
		testkit.ComparisonTokens(testkit.CodeAvailability, rule.OpEqual, "2"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpNotEqual, "8"),
	)
	if got := engine.ReferencedCodes(tokens); !reflect.DeepEqual(got, []int{1, 21, 22}) {
		t.Fatalf("条件码抽取结果不正确: %v", got)
	}
	if got := engine.ReferencedCodes(nil); len(got) != 0 {
		t.Fatalf("空 Token 应返回空条件码: %v", got)
	}
	if got := engine.ReferencedCodes([]rule.Token{{Kind: rule.KindCondition, Value: "abc"}}); len(got) != 0 {
		t.Fatalf("非数字条件码应被忽略: %v", got)
	}

	sources, err := eng.RequiredSources(tokens)
	if err != nil {
		t.Fatalf("汇总所需数据源失败: %v", err)
	}
	if got := sources.Sorted(); len(got) != 2 || got[0] != testkit.SourceActivity || got[1] != testkit.SourceAvailability {
		t.Fatalf("所需数据源不正确: %v", sources.Sorted())
	}

	plainSources, err := eng.RequiredSources(testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"))
	if err != nil || len(plainSources) != 0 {
		t.Fatalf("无外部依赖的条件不应声明数据源: %v %v", plainSources, err)
	}

	if _, err := eng.RequiredSources([]rule.Token{rule.NewConditionToken(999), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1")}); err == nil {
		t.Fatal("未知条件码在汇总数据源时应报错")
	}
	if _, err := eng.RequiredSources(nil); err == nil || !strings.Contains(err.Error(), "规则 Token 列表为空") {
		t.Fatalf("空规则汇总数据源应报错: %v", err)
	}
	if _, err := eng.RequiredSources([]rule.Token{
		rule.NewConditionToken(testkit.CodeActivity), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
	}); err == nil || !strings.Contains(err.Error(), "条件后必须跟随操作符") {
		t.Fatalf("非法规则汇总数据源应报语法错误: %v", err)
	}

	if !eng.ContainsCondition(tokens, testkit.CodeTag) {
		t.Fatal("应检测到引用的条件")
	}
	if eng.ContainsCondition(tokens, testkit.CodeScore) {
		t.Fatal("未引用的条件不应被检测到")
	}
}
