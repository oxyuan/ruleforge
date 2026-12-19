package ruleforge_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge"
	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestRuntimeOptionsAndAccessors(t *testing.T) {
	rt, err := ruleforge.New(testkit.Conditions()...)
	if err != nil {
		t.Fatalf("构造运行时失败: %v", err)
	}
	if rt.Registry() == nil || rt.Engine() == nil {
		t.Fatal("运行时应持有注册表与引擎")
	}
	if rt.EvaluationMode() != ruleforge.FullEvaluation || !rt.TraceEnabled() {
		t.Fatalf("默认配置不正确: mode=%v trace=%v", rt.EvaluationMode(), rt.TraceEnabled())
	}

	rtShort, err := ruleforge.NewWith(testkit.Conditions(), ruleforge.WithShortCircuit(), ruleforge.WithTrace(false))
	if err != nil {
		t.Fatalf("构造短路无追踪运行时失败: %v", err)
	}
	if rtShort.EvaluationMode() != ruleforge.ShortCircuitEvaluation || rtShort.TraceEnabled() {
		t.Fatalf("运行选项未生效: mode=%v trace=%v", rtShort.EvaluationMode(), rtShort.TraceEnabled())
	}

	mode, err := ruleforge.ParseEvaluationMode("short_circuit")
	if err != nil || mode != ruleforge.ShortCircuitEvaluation {
		t.Fatalf("解析求值模式失败: mode=%v err=%v", mode, err)
	}
	if mode, err := ruleforge.ParseEvaluationMode("bad"); err == nil || mode != 0 {
		t.Fatalf("非法求值模式应解析失败: mode=%v err=%v", mode, err)
	}

	if _, err := ruleforge.NewWith(testkit.Conditions(), ruleforge.WithEvaluationMode(ruleforge.EvaluationMode(99))); err == nil ||
		!strings.Contains(err.Error(), "不支持的求值模式") {
		t.Fatalf("非法求值模式应构造失败: %v", err)
	}
	if _, err := ruleforge.New(nil); err == nil {
		t.Fatal("nil 条件应注册失败")
	}

	var nilRuntime *ruleforge.Runtime
	if nilRuntime.Registry() != nil || nilRuntime.Engine() != nil {
		t.Fatal("nil 运行时访问器应返回 nil")
	}
	if nilRuntime.EvaluationMode() != ruleforge.FullEvaluation || nilRuntime.TraceEnabled() {
		t.Fatal("nil 运行时默认配置不正确")
	}
	if err := nilRuntime.Validate(nil); err == nil || !strings.Contains(err.Error(), "规则运行时不能为空") {
		t.Fatalf("nil 运行时校验应返回错误: %v", err)
	}
	if result := nilRuntime.Match(nil, nil); result.Err == nil {
		t.Fatal("nil 运行时匹配应返回错误")
	}
	if _, err := nilRuntime.Compile(nil); err == nil {
		t.Fatal("nil 运行时编译应返回错误")
	}
	if got := nilRuntime.Describe(nil); got != "" {
		t.Fatalf("nil 运行时描述应为空: %q", got)
	}
	if _, err := nilRuntime.Expand(nil); err == nil {
		t.Fatal("nil 运行时展开应返回错误")
	}
	if _, err := nilRuntime.Page(nil); err == nil {
		t.Fatal("nil 运行时元数据应返回错误")
	}
}

func TestRuntimeCompileDocumentAndMatch(t *testing.T) {
	rt, err := ruleforge.New(testkit.Conditions()...)
	if err != nil {
		t.Fatalf("构造运行时失败: %v", err)
	}
	tokens := testkit.InnerComplexTokens()
	compiled, err := rt.Compile(tokens)
	if err != nil {
		t.Fatalf("编译规则失败: %v", err)
	}
	if compiled.Node() == nil || len(compiled.Tokens()) == 0 {
		t.Fatal("编译结果应包含表达式树与规范 Token")
	}
	if err := rt.Validate(compiled.Tokens()); err != nil {
		t.Fatalf("规范 Token 应通过校验: %v", err)
	}
	if sourceList := compiled.Sources(); sourceList == nil || len(sourceList) != 0 {
		t.Fatalf("无外部依赖规则应返回非 nil 空数据源列表: %#v", sourceList)
	}

	context := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})
	result := compiled.Match(context)
	if result.Err != nil || !result.Matched || result.Trace == "" || len(result.TraceEntries) == 0 {
		t.Fatalf("已编译规则匹配失败: %+v", result)
	}
	if direct := rt.Match(tokens, context); !direct.Matched || direct.Err != nil {
		t.Fatalf("直接匹配失败: %+v", direct)
	}
	if result := compiled.Match(nil); result.Err == nil || result.Matched {
		t.Fatalf("空上下文应返回错误: %+v", result)
	}

	wantDescription := "标签 = '常规' && (优先级 not in ('中'、'高') || 状态 = '已完成')"
	if got := compiled.Describe(); got != wantDescription {
		t.Fatalf("描述不正确: got %q want %q", got, wantDescription)
	}
	if got := rt.Describe(tokens); got != wantDescription {
		t.Fatalf("运行时描述不正确: %q", got)
	}
	if annotated := compiled.Annotate(); len(annotated) != len(tokens) {
		t.Fatalf("标注数量不正确: %d", len(annotated))
	}
	if annotated := rt.Annotate(tokens); len(annotated) != len(tokens) {
		t.Fatalf("运行时标注数量不正确: %d", len(annotated))
	}
	expanded, err := compiled.Expand()
	if err != nil || len(expanded) != 2 {
		t.Fatalf("展开分支不正确: %v %v", expanded, err)
	}
	if expanded, err := rt.Expand(tokens); err != nil || len(expanded) != 2 {
		t.Fatalf("运行时展开分支不正确: %v %v", expanded, err)
	}
	tree, err := compiled.Tree()
	if err != nil || !strings.Contains(tree, "AND") || !strings.Contains(tree, "OR") {
		t.Fatalf("树形输出不正确: %q %v", tree, err)
	}
	if runtimeTree, err := rt.Tree(tokens); err != nil || runtimeTree != tree {
		t.Fatalf("运行时树形输出与已编译结果不一致: %q %v", runtimeTree, err)
	}

	canonical := compiled.Tokens()
	canonical[0] = rule.NewValueToken("changed")
	if reflect.DeepEqual(canonical, compiled.Tokens()) {
		t.Fatal("Tokens 应返回副本")
	}
	sources := compiled.Sources()
	if len(sources) != 0 {
		t.Fatalf("数据源副本不正确: %v", sources)
	}

	groups, err := rt.GroupsFromTokens(tokens)
	if err != nil || len(groups) != 2 {
		t.Fatalf("转换规则组失败: %v %v", groups, err)
	}
	if err := rt.ValidateGroups(groups); err != nil {
		t.Fatalf("规则组校验失败: %v", err)
	}
	if _, err := rt.GroupsFromTokens([]rule.Token{rule.NewValueToken("1")}); err == nil {
		t.Fatal("非法规则转换规则组应失败")
	}
}

func TestRuntimeSourcesDocumentsAndScope(t *testing.T) {
	rt, err := ruleforge.New(testkit.Conditions()...)
	if err != nil {
		t.Fatalf("构造运行时失败: %v", err)
	}
	tokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeActivity, rule.OpIn, "1"),
		testkit.ComparisonTokens(testkit.CodeAvailability, rule.OpEqual, "2"),
	)
	sources, err := rt.RequiredSources(tokens)
	if err != nil {
		t.Fatalf("汇总数据源失败: %v", err)
	}
	wantSources := []condition.Source{testkit.SourceActivity, testkit.SourceAvailability}
	if !reflect.DeepEqual(sources, wantSources) {
		t.Fatalf("数据源列表不正确: %v", sources)
	}
	if _, err := rt.RequiredSources([]rule.Token{rule.NewValueToken("1")}); err == nil {
		t.Fatal("非法规则汇总数据源应失败")
	}

	doc := ruleforge.NewDocument(string(testkit.ScopeSet), tokens)
	if doc.Version != rule.SchemaVersion || doc.Scope != string(testkit.ScopeSet) {
		t.Fatalf("文档构造不正确: %+v", doc)
	}
	compiled, err := rt.CompileDocument(doc)
	if err != nil {
		t.Fatalf("编译文档失败: %v", err)
	}
	if !reflect.DeepEqual(compiled.Sources(), wantSources) {
		t.Fatalf("文档编译结果数据源不正确: %v", compiled.Sources())
	}
	docSources, err := rt.RequiredSourcesForDocument(doc)
	if err != nil || !reflect.DeepEqual(docSources, wantSources) {
		t.Fatalf("文档数据源汇总不正确: %v %v", docSources, err)
	}
	context := rule.NewContext().Set("activities", []int{1}).Set("available", true)
	if result := compiled.Match(context); result.Err != nil || !result.Matched {
		t.Fatalf("文档规则匹配失败: %+v", result)
	}
	if result := rt.MatchDocument(doc, context); result.Err != nil || !result.Matched {
		t.Fatalf("运行时文档匹配失败: %+v", result)
	}
	if err := rt.ValidateDocument(doc); err != nil {
		t.Fatalf("文档校验失败: %v", err)
	}

	scopedTokens := testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1")
	if err := rt.ValidateInScope(scopedTokens, testkit.ScopeSingle); err != nil {
		t.Fatalf("作用域校验失败: %v", err)
	}
	if compiled, err := rt.CompileInScope(scopedTokens, testkit.ScopeSingle); err != nil || compiled == nil {
		t.Fatalf("作用域编译失败: %v", err)
	}
	outOfScope := testkit.ComparisonTokens(testkit.CodeScore, rule.OpEqual, "100")
	if err := rt.ValidateInScope(outOfScope, testkit.ScopeSingle); err == nil || !strings.Contains(err.Error(), "不支持作用域") {
		t.Fatalf("跨作用域应校验失败: %v", err)
	}
	wrongScopeDoc := ruleforge.NewDocument(string(testkit.ScopeSingle), tokens)
	if _, err := rt.CompileDocument(wrongScopeDoc); err == nil || !strings.Contains(err.Error(), "不支持作用域") {
		t.Fatalf("跨作用域文档应编译失败: %v", err)
	}
	unsupported := doc
	unsupported.Version = rule.SchemaVersion + 1
	if _, err := rt.CompileDocument(unsupported); !errors.Is(err, rule.ErrUnsupportedVersion) {
		t.Fatalf("未知版本文档应返回版本哨兵错误: %v", err)
	}
	if result := rt.MatchDocument(unsupported, context); result.Err == nil || !errors.Is(result.Err, rule.ErrUnsupportedVersion) {
		t.Fatalf("未知版本文档匹配应返回版本错误: %+v", result)
	}

	invalidTokens := []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}
	_, err = rt.Compile(invalidTokens)
	var validationErr *engine.ValidationError
	if !errors.As(err, &validationErr) || validationErr.TokenIndex != 1 {
		t.Fatalf("编译错误应暴露 Token 下标: %T %v", err, err)
	}
	if _, err := rt.Expand(invalidTokens); err == nil {
		t.Fatal("非法规则展开应失败")
	}
	if _, err := rt.Tree(invalidTokens); err == nil {
		t.Fatal("非法规则树形输出应失败")
	}
}

func TestRuntimeSwitchesAndMetadata(t *testing.T) {
	shortRuntime, err := ruleforge.NewWith(testkit.Conditions(), ruleforge.WithShortCircuit())
	if err != nil {
		t.Fatalf("构造短路运行时失败: %v", err)
	}
	orTokens := testkit.JoinTokens(rule.OpOr,
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "8"),
	)
	orContext := rule.NewContext().Set("statuses", []int{2}).Set("tags", []int{})
	shortResult := shortRuntime.Match(orTokens, orContext)
	if shortResult.Err != nil || !shortResult.Matched || !strings.Contains(shortResult.Trace, "右侧分支短路跳过") {
		t.Fatalf("短路运行时追踪不正确: %+v", shortResult)
	}

	quietRuntime, err := ruleforge.NewWith(testkit.Conditions(), ruleforge.WithTrace(false))
	if err != nil {
		t.Fatalf("构造无追踪运行时失败: %v", err)
	}
	quietResult := quietRuntime.Match(orTokens, orContext)
	if quietResult.Err != nil || !quietResult.Matched || quietResult.Trace != "" || len(quietResult.TraceEntries) != 0 {
		t.Fatalf("无追踪运行时结果不正确: %+v", quietResult)
	}

	page, err := ruleforge.New(testkit.Conditions()...)
	if err != nil {
		t.Fatalf("构造元数据运行时失败: %v", err)
	}
	configPage, err := page.Page([]int{testkit.CodeTag})
	if err != nil || len(configPage.Configs) != 1 || len(configPage.Connectors) != 4 {
		t.Fatalf("条件元数据页不正确: %+v %v", configPage, err)
	}
	scopedPage, err := page.PageForScope(testkit.ScopeSingle)
	if err != nil || len(scopedPage.Configs) != 3 {
		t.Fatalf("作用域元数据页不正确: %+v %v", scopedPage, err)
	}
	if _, err := page.PageForScope(condition.Scope(" ")); err == nil || !strings.Contains(err.Error(), "作用域不能为空") {
		t.Fatalf("空作用域元数据页应报错: %v", err)
	}
	if _, err := page.Page([]int{999}); err == nil {
		t.Fatal("未注册条件码元数据页应报错")
	}
}

func TestNilCompiledSafety(t *testing.T) {
	var compiled *ruleforge.Compiled
	if compiled.Match(rule.NewContext()).Err == nil {
		t.Fatal("nil 已编译规则匹配应返回错误")
	}
	if compiled.Node() != nil || len(compiled.Tokens()) != 0 || len(compiled.Sources()) != 0 {
		t.Fatal("nil 已编译规则访问器应返回空值")
	}
	if compiled.Describe() != "" || len(compiled.Annotate()) != 0 {
		t.Fatal("nil 已编译规则描述与标注应为空")
	}
	if _, err := compiled.Expand(); err == nil {
		t.Fatal("nil 已编译规则展开应返回错误")
	}
	if _, err := compiled.Tree(); err == nil {
		t.Fatal("nil 已编译规则树输出应返回错误")
	}
}
