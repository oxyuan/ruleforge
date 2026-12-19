package engine_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestGroupsToTokensAndMatch(t *testing.T) {
	eng := newTestEngine(t)

	single := []engine.Group{{
		Clauses: []engine.Clause{{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"}},
	}}
	singleTokens := engine.TokensFromGroups(single)
	wantSingle := testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1")
	if !reflect.DeepEqual(singleTokens, wantSingle) {
		t.Fatalf("单组单条件 Token 不正确: %v", singleTokens)
	}
	if err := eng.ValidateGroups(single); err != nil {
		t.Fatalf("单组单条件应通过校验: %v", err)
	}
	if result := eng.Match(singleTokens, rule.NewContext().Set("tags", []int{1})); !result.Matched {
		t.Fatalf("单组单条件应匹配: %s", result.Trace)
	}

	multiClause := []engine.Group{{
		Clauses: []engine.Clause{
			{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"},
			{Code: testkit.CodeStatus, Operator: rule.OpEqual, Value: "2"},
		},
	}}
	multiTokens := engine.TokensFromGroups(multiClause)
	wantMulti := testkit.JoinTokens(rule.OpAnd,
		testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "1"),
		testkit.ComparisonTokens(testkit.CodeStatus, rule.OpEqual, "2"),
	)
	if !reflect.DeepEqual(multiTokens, wantMulti) {
		t.Fatalf("单组多条件 Token 不正确: %v", multiTokens)
	}
	if err := eng.ValidateGroups(multiClause); err != nil {
		t.Fatalf("单组多条件应通过校验: %v", err)
	}

	multipleGroups := []engine.Group{
		{Clauses: []engine.Clause{
			{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"},
			{Code: testkit.CodeStatus, Operator: rule.OpEqual, Value: "1"},
		}},
		{Clauses: []engine.Clause{
			{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "8"},
			{Code: testkit.CodeStatus, Operator: rule.OpEqual, Value: "2"},
		}},
	}
	groupTokens := engine.TokensFromGroups(multipleGroups)
	if err := eng.ValidateGroups(multipleGroups); err != nil {
		t.Fatalf("多规则组应通过校验: %v", err)
	}
	if err := eng.Validate(groupTokens); err != nil {
		t.Fatalf("多规则组生成的 Token 应通过校验: %v", err)
	}
	wantGroups := []rule.Token{
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpRightParen),
		rule.NewOperatorToken(rule.OpOr),
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("8"),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
		rule.NewOperatorToken(rule.OpRightParen),
	}
	if !reflect.DeepEqual(groupTokens, wantGroups) {
		t.Fatalf("多规则组 Token 不正确:\ngot:  %v\nwant: %v", groupTokens, wantGroups)
	}

	hitSecond := rule.NewContext().Set("tags", []int{8}).Set("statuses", []int{2})
	if result := eng.Match(groupTokens, hitSecond); !result.Matched {
		t.Fatalf("命中第二组时规则应匹配: %s", result.Trace)
	}
	crossGroup := rule.NewContext().Set("tags", []int{1}).Set("statuses", []int{2})
	if result := eng.Match(groupTokens, crossGroup); result.Matched {
		t.Fatalf("跨组条件不应组合匹配: %s", result.Trace)
	}

	if empty := engine.TokensFromGroups(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("空规则组应返回空 Token: %#v", empty)
	}
}

func TestValidateGroupsRejectsInvalidGroups(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name    string
		groups  []engine.Group
		wantErr string
	}{
		{
			name:    "空规则组列表",
			groups:  nil,
			wantErr: "规则组列表不能为空",
		},
		{
			name:    "规则组无子句",
			groups:  []engine.Group{{}},
			wantErr: "第 1 个规则组缺少条件",
		},
		{
			name: "未知条件码",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: 999, Operator: rule.OpEqual, Value: "1"},
			}}},
			wantErr: "第 1 个规则组的第 1 个条件无效",
		},
		{
			name: "非比较操作符",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodeTag, Operator: rule.OpAnd, Value: "1"},
			}}},
			wantErr: "第 1 个规则组的第 1 个操作符无效",
		},
		{
			name: "未知操作符",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodeTag, Operator: 0, Value: "1"},
			}}},
			wantErr: "操作符无效",
		},
		{
			name: "条件不支持的操作符",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodeScore, Operator: rule.OpNotEqual, Value: "1"},
			}}},
			wantErr: "操作符无效",
		},
		{
			name: "无效枚举值",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "99"},
			}}},
			wantErr: "不是条件“标签”的合法枚举值",
		},
		{
			name: "单值操作符多个值",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodePriority, Operator: rule.OpNotEqual, Value: "2,3"},
			}}},
			wantErr: "单值比较操作符后不允许配置多个值",
		},
		{
			name: "日期格式错误",
			groups: []engine.Group{{Clauses: []engine.Clause{
				{Code: testkit.CodeOccurredAt, Operator: rule.OpGreaterThan, Value: "bad-date"},
			}}},
			wantErr: "日期格式非法",
		},
		{
			name: "第二组错误", groups: []engine.Group{
				{Clauses: []engine.Clause{{Code: testkit.CodeTag, Operator: rule.OpEqual, Value: "1"}}},
				{Clauses: []engine.Clause{{Code: testkit.CodeStatus, Operator: rule.OpEqual, Value: "99"}}},
			},
			wantErr: "第 2 个规则组的第 1 个条件",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := eng.ValidateGroups(test.groups)
			if err == nil {
				t.Fatalf("期望校验失败: %s", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("错误信息应包含 %q, 实际: %v", test.wantErr, err)
			}
		})
	}
}
