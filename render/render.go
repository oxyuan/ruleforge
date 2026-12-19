package render

import (
	"strings"

	"ruleforge/condition"
	"ruleforge/engine"
	"ruleforge/rule"
)

type AnnotatedToken struct {
	rule.Token
	Label string `json:"label"`
}

func Describe(eng *engine.Engine, tokens []rule.Token) string {
	if len(tokens) == 0 {
		return ""
	}
	var description strings.Builder
	for i, token := range tokens {
		switch token.Kind {
		case rule.KindCondition:
			code, ok := token.ConditionCode()
			if !ok {
				continue
			}
			cond, err := eng.Registry().Lookup(code)
			if err != nil {
				continue
			}
			description.WriteString(cond.Label())
		case rule.KindOperator:
			op, ok := token.Operator()
			if !ok {
				continue
			}
			switch op {
			case rule.OpAnd:
				description.WriteString(" && ")
			case rule.OpOr:
				description.WriteString(" || ")
			case rule.OpLeftParen:
				description.WriteString("(")
			case rule.OpRightParen:
				description.WriteString(")")
			default:
				description.WriteString(" ")
				description.WriteString(op.Symbol())
				description.WriteString(" ")
			}
		case rule.KindValue:
			if i >= 2 && tokens[i-2].Kind == rule.KindCondition {
				code, ok := tokens[i-2].ConditionCode()
				if !ok {
					continue
				}
				cond, err := eng.Registry().Lookup(code)
				if err != nil {
					continue
				}
				containment := false
				if op, ok := tokens[i-1].Operator(); ok {
					containment = op.IsContainment()
				}
				description.WriteString(formatValue(cond, token.Value, containment))
			}
		}
	}
	return description.String()
}

func formatValue(cond condition.Condition, value string, containment bool) string {
	options := cond.Domain().Options()
	if len(options) > 0 {
		values := strings.Split(value, ",")
		var description strings.Builder
		if containment {
			description.WriteString("(")
		}
		for i, raw := range values {
			label := raw
			for _, option := range options {
				if option.Value == raw {
					label = option.Label
					break
				}
			}
			description.WriteString("'")
			description.WriteString(label)
			description.WriteString("'")
			if i < len(values)-1 {
				description.WriteString("、")
			}
		}
		if containment {
			description.WriteString(")")
		}
		return description.String()
	}
	if containment {
		return "('" + value + "')"
	}
	return "'" + value + "'"
}

func Annotate(eng *engine.Engine, tokens []rule.Token) []AnnotatedToken {
	result := make([]AnnotatedToken, 0, len(tokens))
	for i, token := range tokens {
		result = append(result, AnnotatedToken{Token: token, Label: labelOf(eng, tokens, token, i)})
	}
	return result
}

func labelOf(eng *engine.Engine, tokens []rule.Token, token rule.Token, index int) string {
	if strings.TrimSpace(token.Value) == "" {
		return ""
	}
	switch token.Kind {
	case rule.KindCondition:
		code, ok := token.ConditionCode()
		if !ok {
			return ""
		}
		cond, err := eng.Registry().Lookup(code)
		if err != nil {
			return ""
		}
		return cond.Label()
	case rule.KindOperator:
		op, ok := token.Operator()
		if !ok {
			return ""
		}
		return op.Label()
	case rule.KindValue:
		if index >= 2 && tokens[index-2].Kind == rule.KindCondition {
			code, ok := tokens[index-2].ConditionCode()
			if !ok {
				return ""
			}
			cond, err := eng.Registry().Lookup(code)
			if err != nil {
				return ""
			}
			options := cond.Domain().Options()
			if len(options) > 0 {
				values := strings.Split(token.Value, ",")
				labels := make([]string, len(values))
				for j, raw := range values {
					label := raw
					for _, option := range options {
						if option.Value == raw {
							label = option.Label
							break
						}
					}
					labels[j] = label
				}
				return strings.Join(labels, "、")
			}
			return token.Value
		}
	}
	return ""
}

func Expand(eng *engine.Engine, tokens []rule.Token) []string {
	if len(tokens) == 0 {
		return []string{}
	}
	if err := eng.Validate(tokens); err != nil {
		return []string{}
	}
	node, err := eng.Compile(tokens)
	if err != nil {
		return []string{}
	}
	paths := orBranches(node)
	expressions := make([]string, 0, len(paths))
	for _, path := range paths {
		description := Describe(eng, path)
		if description != "" {
			expressions = append(expressions, description)
		}
	}
	return expressions
}

func orBranches(node *rule.Node) [][]rule.Token {
	if node == nil {
		return [][]rule.Token{{}}
	}
	if node.Kind == rule.KindOperator && node.Operator == rule.OpOr {
		paths := orBranches(node.Left)
		paths = append(paths, orBranches(node.Right)...)
		return paths
	}
	if node.Kind == rule.KindOperator && node.Operator == rule.OpAnd {
		leftPaths := orBranches(node.Left)
		rightPaths := orBranches(node.Right)
		paths := make([][]rule.Token, 0, len(leftPaths)*len(rightPaths))
		for _, left := range leftPaths {
			for _, right := range rightPaths {
				combined := make([]rule.Token, 0, len(left)+len(right)+1)
				combined = append(combined, left...)
				if len(left) > 0 && len(right) > 0 {
					combined = append(combined, rule.NewOperatorToken(rule.OpAnd))
				}
				combined = append(combined, right...)
				paths = append(paths, combined)
			}
		}
		return paths
	}
	if node.Kind == rule.KindOperator && node.Left != nil && node.Left.Kind == rule.KindCondition &&
		node.Right != nil && node.Right.Kind == rule.KindValue {
		return [][]rule.Token{{
			rule.NewConditionToken(node.Left.Code),
			rule.NewOperatorToken(node.Operator),
			rule.NewValueToken(node.Right.Value),
		}}
	}
	return [][]rule.Token{{}}
}

func Tree(eng *engine.Engine, tokens []rule.Token) string {
	if len(tokens) == 0 {
		return ""
	}
	if err := eng.Validate(tokens); err != nil {
		return ""
	}
	node, err := eng.Compile(tokens)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	writeTree(node, eng, &builder, "", true, true)
	return builder.String()
}

func writeTree(node *rule.Node, eng *engine.Engine, builder *strings.Builder, prefix string, isLastChild, isRoot bool) {
	if node == nil {
		return
	}
	if !isRoot {
		builder.WriteString(prefix)
		if isLastChild {
			builder.WriteString("└── ")
		} else {
			builder.WriteString("├── ")
		}
	}
	builder.WriteString(describeNode(node, eng))
	builder.WriteString("\n")

	if node.Kind == rule.KindOperator && (node.Operator == rule.OpAnd || node.Operator == rule.OpOr) {
		childPrefix := ""
		if !isRoot {
			if isLastChild {
				childPrefix = prefix + "    "
			} else {
				childPrefix = prefix + "│   "
			}
		}
		if node.Left != nil {
			writeTree(node.Left, eng, builder, childPrefix, node.Right == nil, false)
		}
		if node.Right != nil {
			writeTree(node.Right, eng, builder, childPrefix, true, false)
		}
	}
}

func describeNode(node *rule.Node, eng *engine.Engine) string {
	if node == nil {
		return ""
	}
	if node.Kind == rule.KindOperator {
		if node.Operator == rule.OpAnd {
			return "AND"
		}
		if node.Operator == rule.OpOr {
			return "OR"
		}
	}
	if node.Kind == rule.KindOperator && node.Left != nil && node.Left.Kind == rule.KindCondition &&
		node.Right != nil && node.Right.Kind == rule.KindValue {
		cond, err := eng.Registry().Lookup(node.Left.Code)
		if err != nil {
			return ""
		}
		var description strings.Builder
		description.WriteString(cond.Label())
		if node.Operator.IsValid() {
			description.WriteString(" ")
			description.WriteString(node.Operator.Symbol())
			description.WriteString(" ")
			description.WriteString(formatValue(cond, node.Right.Value, node.Operator.IsContainment()))
		}
		return description.String()
	}
	return ""
}
