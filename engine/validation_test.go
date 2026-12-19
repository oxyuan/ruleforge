package engine_test

import (
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestValidateAcceptsValidRules(t *testing.T) {
	eng := newTestEngine(t)

	if err := eng.Validate(testkit.InnerComplexTokens()); err != nil {
		t.Fatalf("合法复杂规则应通过校验: %v", err)
	}
	if err := eng.Validate(testkit.EdgeParenthesisTokens()); err != nil {
		t.Fatalf("合法括号规则应通过校验: %v", err)
	}

	for _, value := range []string{"2023-01-01", "2023/1/2", "2023.01.02", "20230102", "2023-01-01 08:30:00"} {
		tokens := testkit.ComparisonTokens(testkit.CodeOccurredAt, rule.OpLessThanOrEqual, value)
		if err := eng.Validate(tokens); err != nil {
			t.Fatalf("日期值 %q 应通过校验: %v", value, err)
		}
	}

	if err := eng.Validate(testkit.ComparisonTokens(testkit.CodeScore, rule.OpEqual, "100")); err != nil {
		t.Fatalf("自由输入值应通过校验: %v", err)
	}
	if err := eng.Validate(testkit.ComparisonTokens(testkit.CodeScore, rule.OpEqual, "abc")); err == nil || !strings.Contains(err.Error(), "不是合法整数") {
		t.Fatalf("自由输入非整数值应在校验阶段拦截: %v", err)
	}
	if err := eng.Validate(testkit.ComparisonTokens(testkit.CodePriority, rule.OpEqual, "2,3")); err != nil {
		t.Fatalf("多值操作符后应允许多个枚举值: %v", err)
	}
	if err := eng.Validate(testkit.ComparisonTokens(testkit.CodeTag, rule.OpIn, "1, 8")); err != nil {
		t.Fatalf("枚举值应允许空白: %v", err)
	}
}

func TestValidateRejectsInvalidRules(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name    string
		tokens  []rule.Token
		wantErr string
	}{
		{
			name:    "空规则",
			tokens:  nil,
			wantErr: "规则 Token 列表为空",
		},
		{
			name:    "非法元素类型",
			tokens:  []rule.Token{{Kind: "unknown", Value: "1"}},
			wantErr: "第 1 个 Token 类型非法",
		},
		{
			name:    "右括号过多",
			tokens:  []rule.Token{rule.NewOperatorToken(rule.OpRightParen)},
			wantErr: "括号不匹配: 右括号多余",
		},
		{
			name: "左括号过多",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
			},
			wantErr: "括号不匹配: 左括号未闭合",
		},
		{
			name:    "条件后缺少操作符",
			tokens:  []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewValueToken("1")},
			wantErr: "条件后必须跟随操作符",
		},
		{
			name:    "条件位于末尾",
			tokens:  []rule.Token{rule.NewConditionToken(testkit.CodeTag)},
			wantErr: "条件后必须跟随操作符",
		},
		{
			name:    "未注册条件码",
			tokens:  testkit.ComparisonTokens(999, rule.OpEqual, "1"),
			wantErr: "无效的条件码: 999",
		},
		{
			name: "非数字条件码",
			tokens: []rule.Token{
				{Kind: rule.KindCondition, Value: "abc"},
				rule.NewOperatorToken(rule.OpEqual),
				rule.NewValueToken("1"),
			},
			wantErr: "无效的条件码: abc",
		},
		{
			name: "未知操作符码",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag),
				{Kind: rule.KindOperator, Value: "999"},
				rule.NewValueToken("1"),
			},
			wantErr: "无效的操作符码: 999",
		},
		{
			name:    "比较操作符后缺少值",
			tokens:  []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual)},
			wantErr: "比较操作符后必须跟随值",
		},
		{
			name:    "比较操作符后为条件",
			tokens:  []rule.Token{rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewConditionToken(testkit.CodeStatus)},
			wantErr: "比较操作符后必须跟随值",
		},
		{
			name:    "枚举值无效",
			tokens:  testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "99"),
			wantErr: "值 99 不是条件“标签”的合法枚举值",
		},
		{
			name:    "多值枚举中存在无效值",
			tokens:  testkit.ComparisonTokens(testkit.CodeTag, rule.OpIn, "1,99"),
			wantErr: "值 99 不是条件“标签”的合法枚举值",
		},
		{
			name:    "空值",
			tokens:  testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "  "),
			wantErr: "值不能为空",
		},
		{
			name:    "单值操作符后多个值",
			tokens:  testkit.ComparisonTokens(testkit.CodePriority, rule.OpNotEqual, "2,3"),
			wantErr: "单值比较操作符后不允许配置多个值",
		},
		{
			name:    "日期格式错误",
			tokens:  testkit.ComparisonTokens(testkit.CodeOccurredAt, rule.OpGreaterThan, "not-a-date"),
			wantErr: "日期格式非法: not-a-date",
		},
		{
			name: "左括号后为值",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
			},
			wantErr: "左括号后必须为条件或左括号",
		},
		{
			name: "左括号后为比较操作符",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewOperatorToken(rule.OpEqual),
				rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
			},
			wantErr: "左括号后必须为条件或左括号",
		},
		{
			name: "逻辑操作符位于末尾",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpAnd),
			},
			wantErr: "逻辑操作符后不能为空",
		},
		{
			name: "逻辑操作符后为值",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpAnd), rule.NewValueToken("2"),
			},
			wantErr: "逻辑操作符后必须为条件或左括号",
		},
		{
			name: "逻辑操作符后为非左括号操作符",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpAnd), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "逻辑操作符后必须为条件或左括号",
		},
		{
			name: "右括号后为值",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
				rule.NewValueToken("2"),
			},
			wantErr: "右括号后只能跟随逻辑操作符或右括号",
		},
		{
			name: "右括号后为比较操作符",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
				rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "右括号后只能跟随逻辑操作符或右括号",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := eng.Validate(test.tokens)
			if err == nil {
				t.Fatalf("期望校验失败: %s", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("错误信息应包含 %q, 实际: %v", test.wantErr, err)
			}
		})
	}
}

func TestValidateRejectsStructuralAmbiguities(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name    string
		tokens  []rule.Token
		wantErr string
	}{
		{
			name: "缺少逻辑操作符的比较",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "缺少逻辑操作符",
		},
		{
			name: "比较后出现多余值",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewValueToken("2"),
			},
			wantErr: "缺少逻辑操作符",
		},
		{
			name: "条件后直接跟随左括号",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag),
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
			},
			wantErr: "条件后必须跟随比较操作符",
		},
		{
			name:    "条件使用未声明操作符",
			tokens:  testkit.ComparisonTokens(testkit.CodeTag, rule.OpGreaterThan, "1"),
			wantErr: "条件“标签”不支持操作符: 大于",
		},
		{
			name: "右括号后多余右括号",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpRightParen),
				rule.NewOperatorToken(rule.OpRightParen),
			},
			wantErr: "括号不匹配: 右括号多余",
		},
		{
			name: "空括号",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewOperatorToken(rule.OpRightParen),
			},
			wantErr: "左括号后必须为条件或左括号",
		},
		{
			name: "缺少左括号内容",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
			},
			wantErr: "括号不匹配: 左括号未闭合",
		},
		{
			name: "左括号内缺少右括号",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "括号不匹配: 缺少右括号",
		},
		{
			name: "逻辑操作符位于开头",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpAnd),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
			},
			wantErr: "逻辑操作符前缺少条件",
		},
		{
			name:    "比较操作符位于开头",
			tokens:  []rule.Token{rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1")},
			wantErr: "比较操作符前缺少条件",
		},
		{
			name: "顶层出现多余比较操作符",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "缺少逻辑操作符",
		},
		{
			name: "逻辑操作符后紧跟比较操作符",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpAnd), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantErr: "逻辑操作符后必须为条件或左括号",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := eng.Validate(test.tokens)
			if err == nil {
				t.Fatalf("期望校验失败: %s", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("错误信息应包含 %q, 实际: %v", test.wantErr, err)
			}
		})
	}
}

func TestValidateValue(t *testing.T) {
	eng := newTestEngine(t)
	tag, _ := eng.Registry().Lookup(testkit.CodeTag)
	score, _ := eng.Registry().Lookup(testkit.CodeScore)
	occurredAt, _ := eng.Registry().Lookup(testkit.CodeOccurredAt)

	if err := engine.ValidateValue(nil, "1"); err == nil || !strings.Contains(err.Error(), "条件不能为空") {
		t.Fatalf("空条件应报错: %v", err)
	}
	if err := engine.ValidateValue(tag, " "); err == nil || !strings.Contains(err.Error(), "值不能为空") {
		t.Fatalf("空值应报错: %v", err)
	}
	if err := engine.ValidateValue(tag, "1,8"); err != nil {
		t.Fatalf("有效枚举值应通过: %v", err)
	}
	if err := engine.ValidateValue(tag, "1, 8"); err != nil {
		t.Fatalf("带空白枚举值应通过: %v", err)
	}
	if err := engine.ValidateValue(tag, "1,9"); err == nil || !strings.Contains(err.Error(), "值 9 不是条件“标签”的合法枚举值") {
		t.Fatalf("无效枚举值应报错: %v", err)
	}
	if err := engine.ValidateValue(score, "100"); err != nil {
		t.Fatalf("自由输入整数值应通过: %v", err)
	}
	if err := engine.ValidateValue(score, "100,200"); err != nil {
		t.Fatalf("自由输入多个整数应通过: %v", err)
	}
	if err := engine.ValidateValue(score, "abc"); err == nil || !strings.Contains(err.Error(), "不是合法整数") {
		t.Fatalf("自由输入非整数应报错: %v", err)
	}
	if err := engine.ValidateValue(occurredAt, "2023-01-01"); err != nil {
		t.Fatalf("有效日期应通过: %v", err)
	}
	if err := engine.ValidateValue(occurredAt, "2023-13-40"); err == nil || !strings.Contains(err.Error(), "日期格式非法") {
		t.Fatalf("无效日期应报错: %v", err)
	}
}
