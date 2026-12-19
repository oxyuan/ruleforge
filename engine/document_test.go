package engine_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestScopeValidationAndCompilation(t *testing.T) {
	eng := newTestEngine(t)
	sharedTokens := testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1")
	if err := eng.ValidateInScope(sharedTokens, testkit.ScopeSingle); err != nil {
		t.Fatalf("作用域内条件应通过校验: %v", err)
	}
	if _, err := eng.CompileInScope(sharedTokens, testkit.ScopeShared); err != nil {
		t.Fatalf("作用域内条件应可编译: %v", err)
	}

	outOfScope := testkit.ComparisonTokens(testkit.CodeScore, rule.OpEqual, "100")
	if err := eng.ValidateInScope(outOfScope, testkit.ScopeSingle); err == nil || !strings.Contains(err.Error(), "不支持作用域") {
		t.Fatalf("跨作用域条件应校验失败: %v", err)
	}
	if _, err := eng.CompileInScope(outOfScope, testkit.ScopeSingle); err == nil || !strings.Contains(err.Error(), "不支持作用域") {
		t.Fatalf("跨作用域条件应编译失败: %v", err)
	}

	if err := eng.ValidateInScope(sharedTokens, condition.Scope(" ")); err == nil || !strings.Contains(err.Error(), "作用域不能为空") {
		t.Fatalf("空作用域应校验失败: %v", err)
	}
	if _, err := eng.CompileInScope(sharedTokens, condition.Scope("")); err == nil || !strings.Contains(err.Error(), "作用域不能为空") {
		t.Fatalf("空作用域应编译失败: %v", err)
	}
	if err := eng.ValidateInScope([]rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}, testkit.ScopeSingle); err == nil {
		t.Fatalf("非法规则应先返回语法错误: %v", err)
	}
	if _, err := eng.CompileInScope([]rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}, testkit.ScopeSingle); err == nil {
		t.Fatalf("非法规则应先返回语法错误: %v", err)
	}
}

func TestDocumentValidationCompilationAndMatch(t *testing.T) {
	eng := newTestEngine(t)
	tokens := testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1")
	doc := rule.NewDocument(string(testkit.ScopeSingle), tokens)
	if err := eng.ValidateDocument(doc); err != nil {
		t.Fatalf("作用域内规则文档应通过校验: %v", err)
	}
	if _, err := eng.CompileDocument(doc); err != nil {
		t.Fatalf("作用域内规则文档应可编译: %v", err)
	}

	encoded, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("序列化规则文档失败: %v", err)
	}
	if !strings.Contains(string(encoded), `"version":1`) || !strings.Contains(string(encoded), `"scope":"single"`) {
		t.Fatalf("规则文档 JSON 缺少版本或作用域: %s", encoded)
	}
	var decoded rule.Document
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("反序列化规则文档失败: %v", err)
	}

	result := eng.MatchDocument(doc, rule.NewContext().Set("tags", []int{1}))
	if result.Err != nil || !result.Matched {
		t.Fatalf("作用域内规则文档应匹配: %+v", result)
	}

	unscoped := rule.NewDocument("", tokens)
	result = eng.MatchDocument(unscoped, rule.NewContext().Set("tags", []int{1}))
	if result.Err != nil || !result.Matched {
		t.Fatalf("无作用域规则文档应匹配: %+v", result)
	}

	wrongScope := rule.NewDocument(string(testkit.ScopeSingle), testkit.ComparisonTokens(testkit.CodeScore, rule.OpEqual, "100"))
	result = eng.MatchDocument(wrongScope, rule.NewContext().Set("scores", []int{100}))
	if result.Matched || result.Err == nil || !strings.Contains(result.Trace, "不支持作用域") {
		t.Fatalf("跨作用域规则文档应返回错误: %+v", result)
	}

	unsupportedVersion := doc
	unsupportedVersion.Version = rule.SchemaVersion + 1
	if err := eng.ValidateDocument(unsupportedVersion); err == nil || !strings.Contains(err.Error(), "不支持的规则文档版本") {
		t.Fatalf("未知版本文档应校验失败: %v", err)
	}
	if _, err := eng.CompileDocument(unsupportedVersion); err == nil || !strings.Contains(err.Error(), "不支持的规则文档版本") {
		t.Fatalf("未知版本文档应编译失败: %v", err)
	}
	result = eng.MatchDocument(unsupportedVersion, rule.NewContext().Set("tags", []int{1}))
	if result.Matched || result.Err == nil || !strings.Contains(result.Trace, "不支持的规则文档版本") {
		t.Fatalf("未知版本文档应返回错误: %+v", result)
	}

	invalidDoc := rule.NewDocument(string(testkit.ScopeSingle), []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")})
	if err := eng.ValidateDocument(invalidDoc); err == nil {
		t.Fatal("非法规则文档应校验失败")
	}
	if _, err := eng.CompileDocument(invalidDoc); err == nil {
		t.Fatal("非法规则文档应编译失败")
	}
	result = eng.MatchDocument(invalidDoc, rule.NewContext().Set("tags", []int{1}))
	if result.Matched || result.Err == nil || !strings.Contains(result.Trace, "规则校验失败") {
		t.Fatalf("非法规则文档应返回错误: %+v", result)
	}

	result = eng.MatchDocument(doc, nil)
	if result.Matched || result.Err == nil || !strings.Contains(result.Trace, "匹配上下文不能为空") {
		t.Fatalf("空上下文应返回错误: %+v", result)
	}
}

func TestRequiredSourcesForDocument(t *testing.T) {
	eng := newTestEngine(t)
	tokens := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeActivity, rule.OpIn, "1"),
		testkit.ComparisonTokens(testkit.CodeAvailability, rule.OpEqual, "2"),
	)
	doc := rule.NewDocument(string(testkit.ScopeSet), tokens)
	sources, err := eng.RequiredSourcesForDocument(doc)
	if err != nil {
		t.Fatalf("汇总文档数据源失败: %v", err)
	}
	want := []condition.Source{testkit.SourceActivity, testkit.SourceAvailability}
	if got := sources.Sorted(); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("文档所需数据源不正确: %v", got)
	}

	wrongScope := rule.NewDocument(string(testkit.ScopeSingle), tokens)
	if _, err := eng.RequiredSourcesForDocument(wrongScope); err == nil || !strings.Contains(err.Error(), "不支持作用域") {
		t.Fatalf("跨作用域文档应汇总失败: %v", err)
	}

	unsupportedVersion := doc
	unsupportedVersion.Version = rule.SchemaVersion + 1
	if _, err := eng.RequiredSourcesForDocument(unsupportedVersion); !errors.Is(err, rule.ErrUnsupportedVersion) {
		t.Fatalf("未知版本文档应返回版本哨兵错误: %v", err)
	}

	invalid := rule.NewDocument(string(testkit.ScopeSet), []rule.Token{rule.NewConditionToken(testkit.CodeActivity), rule.NewValueToken("1")})
	if _, err := eng.RequiredSourcesForDocument(invalid); err == nil || !strings.Contains(err.Error(), "条件后必须跟随操作符") {
		t.Fatalf("非法文档应汇总失败: %v", err)
	}
}
