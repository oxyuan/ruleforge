package engine

import (
	"strings"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

func (e *Engine) Compile(tokens []rule.Token) (*rule.Node, error) {
	if len(tokens) == 0 {
		return nil, newValidationError(-1, "规则 Token 列表为空")
	}
	return e.parse(tokens)
}

type tokenParser struct {
	engine *Engine
	tokens []rule.Token
	pos    int
}

func (e *Engine) parse(tokens []rule.Token) (*rule.Node, error) {
	if len(tokens) == 0 {
		return nil, newValidationError(-1, "规则 Token 列表为空")
	}
	parser := &tokenParser{engine: e, tokens: tokens}
	node, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}
	if parser.pos < len(parser.tokens) {
		return nil, parser.trailingError(parser.tokens[parser.pos])
	}
	return node, nil
}

func (p *tokenParser) parseExpression() (*rule.Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.tokens) {
		token := p.tokens[p.pos]
		if token.Kind != rule.KindOperator {
			break
		}
		op, ok := token.Operator()
		if !ok || !op.IsLogical() {
			break
		}
		logicalIndex := p.pos
		p.pos++
		if p.pos >= len(p.tokens) {
			return nil, newValidationError(logicalIndex, "逻辑操作符后不能为空")
		}
		if err := p.requireTermStart("逻辑操作符后必须为条件或左括号"); err != nil {
			return nil, err
		}
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &rule.Node{Kind: rule.KindOperator, Operator: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *tokenParser) parseTerm() (*rule.Node, error) {
	token := p.tokens[p.pos]
	switch token.Kind {
	case rule.KindCondition:
		return p.parseComparison()
	case rule.KindOperator:
		op, ok := token.Operator()
		if !ok {
			return nil, newValidationError(p.pos, "无效的操作符码: %s", token.Value)
		}
		if op == rule.OpLeftParen {
			return p.parseGroup()
		}
		if op == rule.OpRightParen {
			return nil, newValidationError(p.pos, "括号不匹配: 右括号多余")
		}
		if op.IsLogical() {
			return nil, newValidationError(p.pos, "逻辑操作符前缺少条件")
		}
		return nil, newValidationError(p.pos, "比较操作符前缺少条件")
	case rule.KindValue:
		return nil, newValidationError(p.pos, "第 %d 个 Token 类型非法: 值缺少前置比较", p.pos+1)
	default:
		return nil, newValidationError(p.pos, "第 %d 个 Token 类型非法: %s", p.pos+1, token.Kind)
	}
}

func (p *tokenParser) parseGroup() (*rule.Node, error) {
	openIndex := p.pos
	p.pos++
	if p.pos >= len(p.tokens) {
		return nil, newValidationError(openIndex, "括号不匹配: 左括号未闭合")
	}
	if err := p.requireTermStart("左括号后必须为条件或左括号"); err != nil {
		return nil, err
	}
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.pos >= len(p.tokens) {
		return nil, newValidationError(openIndex, "括号不匹配: 左括号未闭合")
	}
	closeToken := p.tokens[p.pos]
	closeOp, ok := closeToken.Operator()
	if closeToken.Kind != rule.KindOperator || !ok || closeOp != rule.OpRightParen {
		return nil, newValidationError(p.pos, "括号不匹配: 缺少右括号")
	}
	p.pos++
	return node, nil
}

func (p *tokenParser) parseComparison() (*rule.Node, error) {
	conditionIndex := p.pos
	conditionToken := p.tokens[p.pos]
	code, ok := conditionToken.ConditionCode()
	if !ok {
		return nil, newValidationError(conditionIndex, "无效的条件码: %s", conditionToken.Value)
	}
	cond, err := p.engine.registry.Lookup(code)
	if err != nil {
		return nil, newValidationError(conditionIndex, "无效的条件码: %s", conditionToken.Value)
	}
	p.pos++
	if p.pos >= len(p.tokens) || p.tokens[p.pos].Kind != rule.KindOperator {
		index := conditionIndex
		if p.pos < len(p.tokens) {
			index = p.pos
		}
		return nil, newValidationError(index, "条件后必须跟随操作符")
	}
	operatorIndex := p.pos
	operatorToken := p.tokens[p.pos]
	op, ok := operatorToken.Operator()
	if !ok {
		return nil, newValidationError(operatorIndex, "无效的操作符码: %s", operatorToken.Value)
	}
	if !op.IsComparison() {
		return nil, newValidationError(operatorIndex, "条件后必须跟随比较操作符")
	}
	if !operatorAllowed(cond, op) {
		return nil, newValidationError(operatorIndex, "条件“%s”不支持操作符: %s", cond.Label(), op.Label())
	}
	p.pos++
	if p.pos >= len(p.tokens) || p.tokens[p.pos].Kind != rule.KindValue {
		index := operatorIndex
		if p.pos < len(p.tokens) {
			index = p.pos
		}
		return nil, newValidationError(index, "比较操作符后必须跟随值")
	}
	valueIndex := p.pos
	valueToken := p.tokens[p.pos]
	if err := ValidateValue(cond, valueToken.Value); err != nil {
		return nil, newValidationError(valueIndex, "%s", err.Error())
	}
	if op.IsScalarComparison() && strings.Contains(valueToken.Value, ",") {
		return nil, newValidationError(valueIndex, "单值比较操作符后不允许配置多个值")
	}
	p.pos++
	return &rule.Node{
		Kind:     rule.KindOperator,
		Operator: op,
		Left:     &rule.Node{Kind: rule.KindCondition, Code: code},
		Right:    &rule.Node{Kind: rule.KindValue, Value: valueToken.Value},
	}, nil
}

func (p *tokenParser) requireTermStart(message string) error {
	token := p.tokens[p.pos]
	switch token.Kind {
	case rule.KindCondition:
		return nil
	case rule.KindOperator:
		op, ok := token.Operator()
		if !ok {
			return newValidationError(p.pos, "无效的操作符码: %s", token.Value)
		}
		if op == rule.OpLeftParen {
			return nil
		}
	}
	return newValidationError(p.pos, "%s", message)
}

func (p *tokenParser) trailingError(token rule.Token) error {
	if token.Kind == rule.KindOperator {
		op, ok := token.Operator()
		if !ok {
			return newValidationError(p.pos, "无效的操作符码: %s", token.Value)
		}
		if op == rule.OpRightParen {
			return newValidationError(p.pos, "括号不匹配: 右括号多余")
		}
	}
	if p.pos > 0 {
		previous := p.tokens[p.pos-1]
		if previous.Kind == rule.KindOperator {
			if prevOp, ok := previous.Operator(); ok && prevOp == rule.OpRightParen {
				return newValidationError(p.pos, "右括号后只能跟随逻辑操作符或右括号")
			}
		}
	}
	return newValidationError(p.pos, "第 %d 个 Token 缺少逻辑操作符", p.pos+1)
}

func operatorAllowed(cond condition.Condition, op rule.Operator) bool {
	for _, candidate := range cond.Operators() {
		if candidate == op {
			return true
		}
	}
	return false
}

func (e *Engine) Tokens(node *rule.Node) []rule.Token {
	if node == nil {
		return []rule.Token{}
	}
	tokens := make([]rule.Token, 0)
	nodeToTokens(node, &tokens, false)
	return tokens
}

func nodeToTokens(node *rule.Node, tokens *[]rule.Token, parentIsAnd bool) {
	if node == nil {
		return
	}
	if node.Kind == rule.KindOperator && (node.Operator == rule.OpAnd || node.Operator == rule.OpOr) {
		isAnd := node.Operator == rule.OpAnd
		needParenthesis := parentIsAnd && !isAnd
		if needParenthesis {
			*tokens = append(*tokens, rule.NewOperatorToken(rule.OpLeftParen))
		}
		if node.Left != nil {
			nodeToTokens(node.Left, tokens, isAnd)
		}
		*tokens = append(*tokens, rule.NewOperatorToken(node.Operator))
		if node.Right != nil {
			nodeToTokens(node.Right, tokens, isAnd)
		}
		if needParenthesis {
			*tokens = append(*tokens, rule.NewOperatorToken(rule.OpRightParen))
		}
		return
	}
	if node.Kind == rule.KindOperator && node.Left != nil && node.Left.Kind == rule.KindCondition &&
		node.Right != nil && node.Right.Kind == rule.KindValue {
		*tokens = append(*tokens,
			rule.NewConditionToken(node.Left.Code),
			rule.NewOperatorToken(node.Operator),
			rule.NewValueToken(node.Right.Value))
		return
	}
	if node.Kind == rule.KindCondition {
		*tokens = append(*tokens, rule.NewConditionToken(node.Code))
		if node.Left != nil {
			nodeToTokens(node.Left, tokens, false)
		}
		if node.Right != nil {
			nodeToTokens(node.Right, tokens, false)
		}
		return
	}
	if node.Kind == rule.KindValue {
		*tokens = append(*tokens, rule.NewValueToken(node.Value))
		return
	}
	if node.Kind == rule.KindOperator {
		*tokens = append(*tokens, rule.NewOperatorToken(node.Operator))
		if node.Left != nil {
			nodeToTokens(node.Left, tokens, false)
		}
		if node.Right != nil {
			nodeToTokens(node.Right, tokens, false)
		}
	}
}
