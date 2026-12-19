package engine

import (
	"errors"
	"fmt"
	"strings"

	"github.com/oxyuan/ruleforge/rule"
)

const MaxRuleGroups = 1024

var ErrTooManyGroups = errors.New("规则组展开数量超出上限")

type Clause struct {
	Code     int           `json:"code"`
	Operator rule.Operator `json:"operator"`
	Value    string        `json:"value"`
}

type Group struct {
	Clauses []Clause `json:"clauses"`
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

func (e *Engine) GroupsFromTokens(tokens []rule.Token) ([]Group, error) {
	node, err := e.parse(tokens)
	if err != nil {
		return nil, err
	}
	return groupsFromNode(node)
}

func groupsFromNode(node *rule.Node) ([]Group, error) {
	if node == nil {
		return nil, fmt.Errorf("表达式树不能为空")
	}
	if node.Kind == rule.KindOperator && node.Operator == rule.OpOr {
		left, err := groupsFromNode(node.Left)
		if err != nil {
			return nil, err
		}
		right, err := groupsFromNode(node.Right)
		if err != nil {
			return nil, err
		}
		if len(left) > MaxRuleGroups-len(right) {
			return nil, tooManyGroupsError()
		}
		groups := make([]Group, 0, len(left)+len(right))
		groups = append(groups, left...)
		groups = append(groups, right...)
		return groups, nil
	}
	if node.Kind == rule.KindOperator && node.Operator == rule.OpAnd {
		left, err := groupsFromNode(node.Left)
		if err != nil {
			return nil, err
		}
		right, err := groupsFromNode(node.Right)
		if err != nil {
			return nil, err
		}
		if len(left) > MaxRuleGroups/len(right) {
			return nil, tooManyGroupsError()
		}
		groups := make([]Group, 0, len(left)*len(right))
		for _, leftGroup := range left {
			for _, rightGroup := range right {
				clauses := make([]Clause, 0, len(leftGroup.Clauses)+len(rightGroup.Clauses))
				clauses = append(clauses, leftGroup.Clauses...)
				clauses = append(clauses, rightGroup.Clauses...)
				groups = append(groups, Group{Clauses: clauses})
			}
		}
		return groups, nil
	}
	if node.Kind == rule.KindOperator && node.Left != nil && node.Left.Kind == rule.KindCondition &&
		node.Right != nil && node.Right.Kind == rule.KindValue {
		return []Group{{Clauses: []Clause{{
			Code:     node.Left.Code,
			Operator: node.Operator,
			Value:    node.Right.Value,
		}}}}, nil
	}
	return nil, fmt.Errorf("规则节点无法转换为规则组")
}

func tooManyGroupsError() error {
	return fmt.Errorf("%w: 上限 %d", ErrTooManyGroups, MaxRuleGroups)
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
