package engine

import (
	"fmt"
	"strings"

	"github.com/oxyuan/ruleforge/rule"
)

type Clause struct {
	Code     int
	Operator rule.Operator
	Value    string
}

type Group struct {
	Clauses []Clause
}

func TokensFromGroups(groups []Group) []rule.Token {
	if len(groups) == 0 {
		return []rule.Token{}
	}
	tokens := make([]rule.Token, 0)
	for i, group := range groups {
		if i > 0 {
			tokens = append(tokens, rule.NewOperatorToken(rule.OpOr))
		}
		if len(groups) > 1 {
			tokens = append(tokens, rule.NewOperatorToken(rule.OpLeftParen))
		}
		for j, clause := range group.Clauses {
			if j > 0 {
				tokens = append(tokens, rule.NewOperatorToken(rule.OpAnd))
			}
			tokens = append(tokens,
				rule.NewConditionToken(clause.Code),
				rule.NewOperatorToken(clause.Operator),
				rule.NewValueToken(clause.Value))
		}
		if len(groups) > 1 {
			tokens = append(tokens, rule.NewOperatorToken(rule.OpRightParen))
		}
	}
	return tokens
}

func (e *Engine) ValidateGroups(groups []Group) error {
	if len(groups) == 0 {
		return fmt.Errorf("规则组列表不能为空")
	}
	for i, group := range groups {
		if len(group.Clauses) == 0 {
			return fmt.Errorf("第 %d 个规则组缺少条件", i+1)
		}
		for j, clause := range group.Clauses {
			cond, err := e.registry.Lookup(clause.Code)
			if err != nil {
				return fmt.Errorf("第 %d 个规则组的第 %d 个条件无效: %d", i+1, j+1, clause.Code)
			}
			if !clause.Operator.IsComparison() {
				return fmt.Errorf("第 %d 个规则组的第 %d 个操作符无效: %d", i+1, j+1, clause.Operator.Code())
			}
			if !operatorAllowed(cond, clause.Operator) {
				return fmt.Errorf("第 %d 个规则组的第 %d 个操作符无效: 条件“%s”不支持 %s", i+1, j+1, cond.Label(), clause.Operator.Label())
			}
			if err := ValidateValue(cond, clause.Value); err != nil {
				return fmt.Errorf("第 %d 个规则组的第 %d 个条件校验失败: %s", i+1, j+1, err.Error())
			}
			if clause.Operator.IsScalarComparison() && strings.Contains(clause.Value, ",") {
				return fmt.Errorf("单值比较操作符后不允许配置多个值")
			}
		}
	}
	return nil
}
