package render_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/render"
	"github.com/oxyuan/ruleforge/rule"
)

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		t.Fatalf("构造引擎失败: %v", err)
	}
	return eng
}

func TestDescribeAndRoundTrip(t *testing.T) {
	eng := newTestEngine(t)

	tokens := testkit.InnerComplexTokens()
	if err := eng.Validate(tokens); err != nil {
		t.Fatalf("复杂规则应通过校验: %v", err)
	}
	wantDescription := "标签 = '常规' && (优先级 not in ('中'、'高') || 状态 = '已完成')"
	if got := render.Describe(eng, tokens); got != wantDescription {
		t.Fatalf("中文描述不正确:\ngot:  %s\nwant: %s", got, wantDescription)
	}

	tree, err := eng.Compile(tokens)
	if err != nil {
		t.Fatalf("编译表达式树失败: %v", err)
	}
	if tree == nil {
		t.Fatal("表达式树不应为空")
	}
	if got := eng.Tokens(tree); !reflect.DeepEqual(got, tokens) {
		t.Fatalf("表达式树序列化后应与原 Token 一致:\ngot:  %v\nwant: %v", got, tokens)
	}

	edgeTokens := testkit.EdgeParenthesisTokens()
	if err := eng.Validate(edgeTokens); err != nil {
		t.Fatalf("带括号规则应通过校验: %v", err)
	}
	wantEdgeDescription := "(优先级 = '紧急' && 发生时间 ≤ '2023-01-01')"
	if got := render.Describe(eng, edgeTokens); got != wantEdgeDescription {
		t.Fatalf("带括号规则描述不正确: got %s want %s", got, wantEdgeDescription)
	}
	edgeTree, err := eng.Compile(edgeTokens)
	if err != nil {
		t.Fatalf("编译带括号表达式树失败: %v", err)
	}
	roundTripped := eng.Tokens(edgeTree)
	if len(roundTripped) != len(edgeTokens)-2 {
		t.Fatalf("外层多余括号应在序列化时移除: got %d want %d", len(roundTripped), len(edgeTokens)-2)
	}
	wantRoundTripped := edgeTokens[1 : len(edgeTokens)-1]
	if !reflect.DeepEqual(roundTripped, wantRoundTripped) {
		t.Fatalf("序列化结果不正确:\ngot:  %v\nwant: %v", roundTripped, wantRoundTripped)
	}

	if got := render.Describe(eng, nil); got != "" {
		t.Fatalf("空 Token 描述应为空: %q", got)
	}
	if got := render.Describe(eng, []rule.Token{rule.NewConditionToken(999), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1")}); got != " = " {
		t.Fatalf("未知条件仅保留操作符描述: %q", got)
	}
	if got := render.Describe(eng, []rule.Token{
		rule.NewConditionToken(testkit.CodeTag), {Kind: rule.KindOperator, Value: "999"}, rule.NewValueToken("1"),
	}); got != "标签'常规'" {
		t.Fatalf("未知操作符描述应跳过并保留条件与值: %q", got)
	}
}

func TestAnnotateLabels(t *testing.T) {
	eng := newTestEngine(t)

	tokens := testkit.InnerComplexTokens()
	annotated := render.Annotate(eng, tokens)
	if len(annotated) != len(tokens) {
		t.Fatalf("标注数量应与 Token 一致: got %d want %d", len(annotated), len(tokens))
	}
	wantLabels := []string{
		"标签", "等于", "常规", "且", "（",
		"优先级", "不包含", "中、高", "或",
		"状态", "等于", "已完成", "）",
	}
	gotLabels := make([]string, len(annotated))
	for i, token := range annotated {
		gotLabels[i] = token.Label
		if token.Token != tokens[i] {
			t.Fatalf("第 %d 个标注应保留原 Token: got %+v want %+v", i, token.Token, tokens[i])
		}
	}
	if !reflect.DeepEqual(gotLabels, wantLabels) {
		t.Fatalf("标注标签不正确:\ngot:  %v\nwant: %v", gotLabels, wantLabels)
	}

	dateTokens := testkit.ComparisonTokens(testkit.CodeOccurredAt, rule.OpGreaterThan, "2023-01-01")
	dateAnnotated := render.Annotate(eng, dateTokens)
	dateLabels := []string{dateAnnotated[0].Label, dateAnnotated[1].Label, dateAnnotated[2].Label}
	if !reflect.DeepEqual(dateLabels, []string{"发生时间", "大于", "2023-01-01"}) {
		t.Fatalf("非枚举值标注不正确: %v", dateLabels)
	}

	blankTokens := []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken(" ")}
	blankAnnotated := render.Annotate(eng, blankTokens)
	if blankAnnotated[2].Label != "" {
		t.Fatalf("空值标签应为空: %q", blankAnnotated[2].Label)
	}

	unknownTokens := []rule.Token{
		{Kind: rule.KindCondition, Value: "999"},
		{Kind: rule.KindOperator, Value: "999"},
		rule.NewValueToken("1"),
	}
	unknownAnnotated := render.Annotate(eng, unknownTokens)
	for i, token := range unknownAnnotated {
		if token.Label != "" {
			t.Fatalf("第 %d 个未知元素标签应为空: %q", i, token.Label)
		}
	}

	strayValue := render.Annotate(eng, []rule.Token{rule.NewValueToken("1")})
	if strayValue[0].Label != "" {
		t.Fatalf("无前置条件的值标签应为空: %q", strayValue[0].Label)
	}
}

func TestExpandOrBranches(t *testing.T) {
	eng := newTestEngine(t)

	simpleOr := testkit.JoinTokens(rule.OpOr,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"),
	)
	got, err := render.Expand(eng, simpleOr)
	if err != nil {
		t.Fatalf("简单 OR 展开失败: %v", err)
	}
	if !reflect.DeepEqual(got, []string{
		"标签 = '常规'",
		"标签 = '归档'",
	}) {
		t.Fatalf("简单 OR 展开不正确: %v", got)
	}

	complex, err := render.Expand(eng, testkit.InnerComplexTokens())
	if err != nil {
		t.Fatalf("复合规则展开失败: %v", err)
	}
	if !reflect.DeepEqual(complex, []string{
		"标签 = '常规' && 优先级 not in ('中'、'高')",
		"标签 = '常规' && 状态 = '已完成'",
	}) {
		t.Fatalf("复合规则展开不正确: %v", complex)
	}

	nested := []rule.Token{
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpOr),
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("8"),
		rule.NewOperatorToken(rule.OpRightParen),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpOr),
		rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
		rule.NewOperatorToken(rule.OpRightParen),
	}
	got, err = render.Expand(eng, nested)
	if err != nil {
		t.Fatalf("嵌套 OR 展开失败: %v", err)
	}
	if !reflect.DeepEqual(got, []string{
		"标签 = '常规' && 状态 = '待处理'",
		"标签 = '常规' && 状态 = '已完成'",
		"标签 = '归档' && 状态 = '待处理'",
		"标签 = '归档' && 状态 = '已完成'",
	}) {
		t.Fatalf("嵌套 OR 展开不正确: %v", got)
	}

	pureAnd, err := render.Expand(eng, testkit.EdgeParenthesisTokens())
	if err != nil {
		t.Fatalf("纯 AND 展开失败: %v", err)
	}
	if !reflect.DeepEqual(pureAnd, []string{"优先级 = '紧急' && 发生时间 ≤ '2023-01-01'"}) {
		t.Fatalf("纯 AND 展开不正确: %v", pureAnd)
	}

	if got, err := render.Expand(eng, nil); err != nil || len(got) != 0 {
		t.Fatalf("空规则展开应为空: %v %v", got, err)
	}
	if got, err := render.Expand(eng, []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}); err == nil || len(got) != 0 {
		t.Fatalf("非法规则展开应返回错误: %v %v", got, err)
	}
}

func TestExpandPreservesOptionNormalization(t *testing.T) {
	eng := newTestEngine(t)
	tokens := testkit.ComparisonTokens(testkit.CodeTag, rule.OpIn, "1, 8")
	want := "标签 in ('常规'、'归档')"
	if got := render.Describe(eng, tokens); got != want {
		t.Fatalf("带空白枚举值描述不正确: got %q want %q", got, want)
	}
	annotated := render.Annotate(eng, tokens)
	if annotated[2].Label != "常规、归档" {
		t.Fatalf("带空白枚举值标注不正确: %q", annotated[2].Label)
	}
	expanded, err := render.Expand(eng, tokens)
	if err != nil || !reflect.DeepEqual(expanded, []string{want}) {
		t.Fatalf("带空白枚举值展开不正确: %v %v", expanded, err)
	}
}

func TestExpandRejectsTooManyBranches(t *testing.T) {
	eng := newTestEngine(t)
	build := func(groups int) []rule.Token {
		tokens := make([]rule.Token, 0)
		for i := 0; i < groups; i++ {
			if i > 0 {
				tokens = append(tokens, rule.NewOperatorToken(rule.OpAnd))
			}
			tokens = append(tokens,
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpOr),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("8"),
				rule.NewOperatorToken(rule.OpRightParen),
			)
		}
		return tokens
	}
	if got, err := render.Expand(eng, build(10)); err != nil || len(got) != render.MaxExpandedBranches {
		t.Fatalf("达到上限的分支数量应允许展开: len=%d err=%v", len(got), err)
	}
	got, err := render.Expand(eng, build(11))
	if !errors.Is(err, render.ErrTooManyBranches) || len(got) != 0 {
		t.Fatalf("超过上限应返回分支上限错误: got=%d err=%v", len(got), err)
	}
	if !strings.Contains(err.Error(), "1024") {
		t.Fatalf("分支上限错误应包含上限值: %v", err)
	}
}

func TestRenderTree(t *testing.T) {
	eng := newTestEngine(t)

	wantSimple := "AND\n" +
		"├── 优先级 = '紧急'\n" +
		"└── 发生时间 ≤ '2023-01-01'\n"
	if got, err := render.Tree(eng, testkit.EdgeParenthesisTokens()); err != nil || got != wantSimple {
		t.Fatalf("简单树输出不正确: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantSimple)
	}

	wantComplex := "AND\n" +
		"├── 标签 = '常规'\n" +
		"└── OR\n" +
		"    ├── 优先级 not in ('中'、'高')\n" +
		"    └── 状态 = '已完成'\n"
	if got, err := render.Tree(eng, testkit.InnerComplexTokens()); err != nil || got != wantComplex {
		t.Fatalf("复合树输出不正确: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantComplex)
	}

	if got, err := render.Tree(eng, nil); err != nil || got != "" {
		t.Fatalf("空规则表达式树输出应为空: %q %v", got, err)
	}
	if got, err := render.Tree(eng, []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}); err == nil || got != "" {
		t.Fatalf("非法规则表达式树应返回错误: %q %v", got, err)
	}
	unknown, err := render.Tree(eng, []rule.Token{
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
	})
	if err != nil || unknown != "标签 = '常规'\n" {
		t.Fatalf("单条件树输出不正确: %q %v", unknown, err)
	}
}
