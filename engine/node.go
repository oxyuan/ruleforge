package engine

import (
	"fmt"

	"ruleforge/rule"
)

func (e *Engine) Compile(tokens []rule.Token) (*rule.Node, error) {
	if len(tokens) == 0 {
		return nil, fmt.Errorf("规则 Token 列表为空")
	}
	if err := e.Validate(tokens); err != nil {
		return nil, err
	}
	node := buildTree(tokens)
	if node == nil {
		return nil, fmt.Errorf("表达式树为空")
	}
	return node, nil
}

func buildTree(tokens []rule.Token) *rule.Node {
	if len(tokens) == 0 {
		return nil
	}
	nodeStack := make([]*rule.Node, 0)
	operatorStack := make([]rule.Operator, 0)

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch token.Kind {
		case rule.KindCondition:
			code, ok := token.ConditionCode()
			if !ok {
				continue
			}
			conditionNode := &rule.Node{Kind: rule.KindCondition, Code: code}
			if i+1 < len(tokens) && tokens[i+1].Kind == rule.KindOperator {
				op, ok := tokens[i+1].Operator()
				if ok && op.IsComparison() {
					if i+2 < len(tokens) && tokens[i+2].Kind == rule.KindValue {
						valueNode := &rule.Node{Kind: rule.KindValue, Value: tokens[i+2].Value}
						comparisonNode := &rule.Node{Kind: rule.KindOperator, Operator: op, Left: conditionNode, Right: valueNode}
						nodeStack = append(nodeStack, comparisonNode)
						i += 2
						continue
					}
					continue
				}
				nodeStack = append(nodeStack, conditionNode)
			} else {
				nodeStack = append(nodeStack, conditionNode)
			}

		case rule.KindOperator:
			op, ok := token.Operator()
			if !ok {
				continue
			}
			if op == rule.OpLeftParen {
				operatorStack = append(operatorStack, op)
			} else if op == rule.OpRightParen {
				for len(operatorStack) > 0 && operatorStack[len(operatorStack)-1] != rule.OpLeftParen {
					reduceOperator(popOperator(&operatorStack), &nodeStack)
				}
				if len(operatorStack) > 0 {
					operatorStack = operatorStack[:len(operatorStack)-1]
				}
			} else if op.IsLogical() {
				for len(operatorStack) > 0 && operatorStack[len(operatorStack)-1] != rule.OpLeftParen {
					reduceOperator(popOperator(&operatorStack), &nodeStack)
				}
				operatorStack = append(operatorStack, op)
			}
		}
	}

	for len(operatorStack) > 0 {
		reduceOperator(popOperator(&operatorStack), &nodeStack)
	}

	if len(nodeStack) == 0 {
		return nil
	}
	return nodeStack[len(nodeStack)-1]
}

func reduceOperator(op rule.Operator, nodeStack *[]*rule.Node) {
	if !op.IsLogical() {
		return
	}
	if len(*nodeStack) >= 2 {
		right := (*nodeStack)[len(*nodeStack)-1]
		left := (*nodeStack)[len(*nodeStack)-2]
		*nodeStack = (*nodeStack)[:len(*nodeStack)-2]
		combined := &rule.Node{Kind: rule.KindOperator, Operator: op, Left: left, Right: right}
		*nodeStack = append(*nodeStack, combined)
	}
}

func popOperator(stack *[]rule.Operator) rule.Operator {
	last := len(*stack) - 1
	op := (*stack)[last]
	*stack = (*stack)[:last]
	return op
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
