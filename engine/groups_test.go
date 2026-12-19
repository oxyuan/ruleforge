package engine_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestGroupsFromTokensDNFConversion(t *testing.T) {
	eng := newTestEngine(t)
	tokens := testkit.InnerComplexTokens()
	groups, err := eng.GroupsFromTokens(tokens)
	if err != nil {
		t.Fatalf("规则组转换失败: %v", err)
	}
	want := []engine.Group{
		{Clauses: []engine.Clause{
			{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"},
			{Code: testkit.CodePriority, Operator: rule.OpNotIn, Value: "2,3"},
		}},
		{Clauses: []engine.Clause{
			{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"},
			{Code: testkit.CodeStatus, Operator: rule.OpEqual, Value: "2"},
		}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("规则组转换结果不正确:\ngot:  %+v\nwant: %+v", groups, want)
	}
	if err := eng.ValidateGroups(groups); err != nil {
		t.Fatalf("转换后的规则组应通过校验: %v", err)
	}
	roundTrip := engine.TokensFromGroups(groups)
	if err := eng.Validate(roundTrip); err != nil {
		t.Fatalf("规则组回写 Token 应通过校验: %v", err)
	}

	contexts := []*rule.Context{
		rule.NewContext().Set("tags", []int{1}).Set("priorities", []int{8}).Set("statuses", []int{3}),
		rule.NewContext().Set("tags", []int{1}).Set("priorities", []int{2}).Set("statuses", []int{2}),
		rule.NewContext().Set("tags", []int{1}).Set("priorities", []int{2}).Set("statuses", []int{3}),
		rule.NewContext().Set("tags", []int{8}).Set("priorities", []int{8}).Set("statuses", []int{2}),
	}
	for i, context := range contexts {
		original := eng.Match(tokens, context)
		converted := eng.Match(roundTrip, context)
		if original.Matched != converted.Matched {
			t.Fatalf("第 %d 组上下文匹配结果不一致: original=%v converted=%v", i, original.Matched, converted.Matched)
		}
	}

	edge := testkit.EdgeParenthesisTokens()
	edgeGroups, err := eng.GroupsFromTokens(edge)
	if err != nil {
		t.Fatalf("带括号规则转换失败: %v", err)
	}
	if len(edgeGroups) != 1 || len(edgeGroups[0].Clauses) != 2 {
		t.Fatalf("带括号的 AND 规则应转换为单个组: %+v", edgeGroups)
	}
}

func TestGroupsFromTokensErrorsAndJSON(t *testing.T) {
	eng := newTestEngine(t)

	if _, err := eng.GroupsFromTokens(nil); err == nil || !strings.Contains(err.Error(), "规则 Token 列表为空") {
		t.Fatalf("空规则应转换失败: %v", err)
	}
	if _, err := eng.GroupsFromTokens([]rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")}); err == nil {
		t.Fatalf("非法规则应转换失败: %v", err)
	}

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
	if groups, err := eng.GroupsFromTokens(build(10)); err != nil || len(groups) != engine.MaxRuleGroups {
		t.Fatalf("达到上限的规则组应转换成功: len=%d err=%v", len(groups), err)
	}
	if groups, err := eng.GroupsFromTokens(build(11)); !errors.Is(err, engine.ErrTooManyGroups) || len(groups) != 0 {
		t.Fatalf("超过上限应返回规则组上限错误: len=%d err=%v", len(groups), err)
	}

	encoded, err := json.Marshal([]engine.Group{{Clauses: []engine.Clause{{
		Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1",
	}}}})
	if err != nil {
		t.Fatalf("序列化规则组失败: %v", err)
	}
	wantJSON := `[{"clauses":[{"code":1,"operator":11,"value":"1"}]}]`
	if string(encoded) != wantJSON {
		t.Fatalf("规则组 JSON 不正确: got %s want %s", encoded, wantJSON)
	}
}
