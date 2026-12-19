package engine

import (
	"fmt"
	"strings"

	"ruleforge/condition"
	"ruleforge/rule"
)

func (e *Engine) Validate(tokens []rule.Token) error {
	_, err := e.parse(tokens)
	return err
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
