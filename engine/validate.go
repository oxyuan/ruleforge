package engine

import (
	"fmt"
	"strings"

	"ruleforge/condition"
	"ruleforge/rule"
)

func (e *Engine) Validate(tokens []rule.Token) error {
	if len(tokens) == 0 {
		return fmt.Errorf("规则 Token 列表为空")
	}

	parenDepth := 0
	for _, token := range tokens {
		if token.Kind != rule.KindOperator {
			continue
		}
		op, ok := token.Operator()
		if !ok {
			continue
		}
		if op == rule.OpLeftParen {
			parenDepth++
		} else if op == rule.OpRightParen {
			parenDepth--
			if parenDepth < 0 {
				return fmt.Errorf("括号不匹配: 右括号多余")
			}
		}
	}
	if parenDepth > 0 {
		return fmt.Errorf("括号不匹配: 左括号未闭合")
	}

	for i, token := range tokens {
		switch token.Kind {
		case rule.KindCondition:
			if i+1 >= len(tokens) || tokens[i+1].Kind != rule.KindOperator {
				return fmt.Errorf("条件后必须跟随操作符")
			}
			code, ok := token.ConditionCode()
			if !ok {
				return fmt.Errorf("无效的条件码: %s", token.Value)
			}
			if _, err := e.registry.Lookup(code); err != nil {
				return fmt.Errorf("无效的条件码: %s", token.Value)
			}

		case rule.KindOperator:
			op, ok := token.Operator()
			if !ok {
				return fmt.Errorf("无效的操作符码: %s", token.Value)
			}
			if op.IsComparison() {
				if i+1 >= len(tokens) || tokens[i+1].Kind != rule.KindValue {
					return fmt.Errorf("比较操作符后必须跟随值")
				}
				if i-1 >= 0 && tokens[i-1].Kind == rule.KindCondition {
					code, ok := tokens[i-1].ConditionCode()
					if !ok {
						continue
					}
					cond, err := e.registry.Lookup(code)
					if err != nil {
						continue
					}
					value := tokens[i+1].Value
					if err := ValidateValue(cond, value); err != nil {
						return err
					}
					if op.IsScalarComparison() && strings.Contains(value, ",") {
						return fmt.Errorf("单值比较操作符后不允许配置多个值")
					}
				}
			} else if op == rule.OpLeftParen {
				if i+1 >= len(tokens) {
					return fmt.Errorf("左括号后不能为空")
				}
				next := tokens[i+1]
				if next.Kind != rule.KindCondition && next.Kind != rule.KindOperator {
					return fmt.Errorf("左括号后必须为条件或左括号")
				}
				if next.Kind == rule.KindOperator {
					nextOp, ok := next.Operator()
					if !ok || nextOp != rule.OpLeftParen {
						return fmt.Errorf("左括号后必须为条件或左括号")
					}
				}
			} else if op.IsLogical() {
				if i+1 >= len(tokens) {
					return fmt.Errorf("逻辑操作符后不能为空")
				}
				next := tokens[i+1]
				if next.Kind != rule.KindCondition && next.Kind != rule.KindOperator {
					return fmt.Errorf("逻辑操作符后必须为条件或左括号")
				}
				if next.Kind == rule.KindOperator {
					nextOp, ok := next.Operator()
					if !ok || nextOp != rule.OpLeftParen {
						return fmt.Errorf("逻辑操作符后必须为条件或左括号")
					}
				}
			} else if op == rule.OpRightParen {
				if i+1 < len(tokens) {
					next := tokens[i+1]
					if next.Kind != rule.KindOperator {
						return fmt.Errorf("右括号后只能跟随逻辑操作符或右括号")
					}
					nextOp, ok := next.Operator()
					if !ok || (!nextOp.IsLogical() && nextOp != rule.OpRightParen) {
						return fmt.Errorf("右括号后只能跟随逻辑操作符或右括号")
					}
				}
			}

		case rule.KindValue:

		default:
			return fmt.Errorf("第 %d 个 Token 类型非法: %s", i+1, token.Kind)
		}
	}
	return nil
}

func ValidateValue(cond condition.Condition, value string) error {
	if cond == nil {
		return fmt.Errorf("条件不能为空")
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("值不能为空")
	}
	if cond.Component() == rule.ComponentDatePicker {
		if _, err := condition.ParseDate(value); err != nil {
			return fmt.Errorf("日期格式非法: %s", value)
		}
		return nil
	}
	options := cond.Domain().Options()
	if len(options) == 0 {
		return nil
	}
	for _, raw := range strings.Split(value, ",") {
		trimmed := strings.TrimSpace(raw)
		found := false
		for _, option := range options {
			if option.Value == trimmed {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("值 %s 不是条件“%s”的合法枚举值", raw, cond.Label())
		}
	}
	return nil
}
