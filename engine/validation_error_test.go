package engine_test

import (
	"errors"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func TestValidationErrorExposesTokenIndex(t *testing.T) {
	eng := newTestEngine(t)

	tests := []struct {
		name       string
		tokens     []rule.Token
		wantIndex  int
		wantErrMsg string
	}{
		{
			name:       "空规则",
			tokens:     nil,
			wantIndex:  -1,
			wantErrMsg: "规则 Token 列表为空",
		},
		{
			name:       "操作符不受条件支持",
			tokens:     testkit.ComparisonTokens(testkit.CodeTag, rule.OpGreaterThan, "1"),
			wantIndex:  1,
			wantErrMsg: "条件“标签”不支持操作符",
		},
		{
			name:       "枚举值非法",
			tokens:     testkit.ComparisonTokens(testkit.CodeTag, rule.OpEqual, "99"),
			wantIndex:  2,
			wantErrMsg: "不是条件“标签”的合法枚举值",
		},
		{
			name: "缺少逻辑操作符",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantIndex:  3,
			wantErrMsg: "缺少逻辑操作符",
		},
		{
			name: "左括号未闭合",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
			},
			wantIndex:  0,
			wantErrMsg: "括号不匹配: 左括号未闭合",
		},
		{
			name: "逻辑操作符后为空",
			tokens: []rule.Token{
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewOperatorToken(rule.OpAnd),
			},
			wantIndex:  3,
			wantErrMsg: "逻辑操作符后不能为空",
		},
		{
			name:       "孤立值",
			tokens:     []rule.Token{rule.NewValueToken("1")},
			wantIndex:  0,
			wantErrMsg: "值缺少前置比较",
		},
		{
			name: "括号内缺少右括号",
			tokens: []rule.Token{
				rule.NewOperatorToken(rule.OpLeftParen),
				rule.NewConditionToken(testkit.CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
				rule.NewConditionToken(testkit.CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
			},
			wantIndex:  4,
			wantErrMsg: "括号不匹配: 缺少右括号",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := eng.Validate(test.tokens)
			if err == nil {
				t.Fatalf("期望校验失败: %s", test.wantErrMsg)
			}
			var validationErr *engine.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("错误应可断言为 *engine.ValidationError: %T %v", err, err)
			}
			if validationErr.TokenIndex != test.wantIndex {
				t.Fatalf("错误 Token 下标不正确: got %d want %d (%v)", validationErr.TokenIndex, test.wantIndex, err)
			}
			if validationErr.Message != err.Error() {
				t.Fatalf("错误信息字段应与 Error() 一致: %q %q", validationErr.Message, err.Error())
			}
		})
	}
}
