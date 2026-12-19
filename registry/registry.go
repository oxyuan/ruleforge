package registry

import (
	"fmt"
	"strings"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

// CodeLimit 是条件码上限，数组寻址避免 Map 开销。
const CodeLimit = 128

type Registry struct {
	byCode  [CodeLimit]condition.Condition
	ordered []condition.Condition
}

func New(conditions ...condition.Condition) (*Registry, error) {
	reg := &Registry{ordered: make([]condition.Condition, 0, len(conditions))}
	for _, cond := range conditions {
		if cond == nil {
			return nil, fmt.Errorf("条件不能为空")
		}
		code := cond.Code()
		if code < 0 || code >= CodeLimit {
			return nil, fmt.Errorf("条件码超出范围: %d", code)
		}
		if reg.byCode[code] != nil {
			return nil, fmt.Errorf("条件码重复: %d", code)
		}
		if err := validateCondition(cond); err != nil {
			return nil, err
		}
		reg.byCode[code] = cond
		reg.ordered = append(reg.ordered, cond)
	}
	return reg, nil
}

func MustNew(conditions ...condition.Condition) *Registry {
	reg, err := New(conditions...)
	if err != nil {
		panic(err)
	}
	return reg
}

func validateCondition(cond condition.Condition) error {
	code := cond.Code()
	if strings.TrimSpace(cond.Label()) == "" {
		return fmt.Errorf("条件名称为空 (code=%d)", code)
	}
	if cond.Component() == "" {
		return fmt.Errorf("条件组件为空 (code=%d)", code)
	}
	switch cond.Component() {
	case rule.ComponentSelect, rule.ComponentDatePicker, rule.ComponentInput:
	default:
		return fmt.Errorf("条件组件非法 (code=%d): %s", code, cond.Component())
	}
	operators := cond.Operators()
	if len(operators) == 0 {
		return fmt.Errorf("条件操作符为空 (code=%d)", code)
	}
	scopes := cond.Scopes()
	if len(scopes) == 0 {
		return fmt.Errorf("条件作用域为空 (code=%d)", code)
	}
	for _, scope := range scopes {
		if strings.TrimSpace(string(scope)) == "" {
			return fmt.Errorf("条件作用域包含空值 (code=%d)", code)
		}
	}
	domain := cond.Domain()
	if domain == nil {
		return fmt.Errorf("条件值域为空 (code=%d)", code)
	}
	if err := validateOperators(cond, operators); err != nil {
		return err
	}
	if err := validateSources(cond); err != nil {
		return err
	}
	return validateOptions(cond, domain)
}

func validateSources(cond condition.Condition) error {
	code := cond.Code()
	seen := make(map[condition.Source]struct{})
	for _, source := range cond.RequiredSources() {
		if strings.TrimSpace(string(source)) == "" {
			return fmt.Errorf("条件数据源包含空值 (code=%d)", code)
		}
		if _, ok := seen[source]; ok {
			return fmt.Errorf("条件数据源重复 (code=%d): %s", code, source)
		}
		seen[source] = struct{}{}
	}
	return nil
}

func validateOperators(cond condition.Condition, operators []rule.Operator) error {
	code := cond.Code()
	seen := make(map[rule.Operator]struct{}, len(operators))
	support, hasSupport := any(cond.Domain()).(condition.OperatorSupport)
	for _, op := range operators {
		if !op.IsValid() {
			return fmt.Errorf("条件操作符非法 (code=%d): %d", code, op.Code())
		}
		if !op.IsComparison() {
			return fmt.Errorf("条件操作符必须为比较操作符 (code=%d): %s", code, op.Label())
		}
		if _, ok := seen[op]; ok {
			return fmt.Errorf("条件操作符重复 (code=%d): %s", code, op.Label())
		}
		seen[op] = struct{}{}
		if hasSupport && !support.SupportsOperator(op) {
			return fmt.Errorf("条件操作符不受值域支持 (code=%d): %s", code, op.Label())
		}
	}
	return nil
}

func validateOptions(cond condition.Condition, domain condition.Domain) error {
	code := cond.Code()
	seen := make(map[string]struct{})
	for _, option := range domain.Options() {
		if strings.TrimSpace(option.Value) == "" {
			return fmt.Errorf("值域选项值为空 (code=%d)", code)
		}
		if _, ok := seen[option.Value]; ok {
			return fmt.Errorf("值域选项值重复 (code=%d): %s", code, option.Value)
		}
		seen[option.Value] = struct{}{}
	}
	return nil
}

func (r *Registry) Lookup(code int) (condition.Condition, error) {
	if r == nil {
		return nil, fmt.Errorf("注册表不能为空")
	}
	if code < 0 || code >= CodeLimit || r.byCode[code] == nil {
		return nil, fmt.Errorf("条件码未注册: %d", code)
	}
	return r.byCode[code], nil
}

func (r *Registry) ValidateCompleteness(declaredCodes []int) error {
	for _, code := range declaredCodes {
		if r == nil || code < 0 || code >= CodeLimit || r.byCode[code] == nil {
			return fmt.Errorf("条件未实现: code=%d", code)
		}
	}
	return nil
}

func (r *Registry) All() []condition.Condition {
	if r == nil {
		return nil
	}
	result := make([]condition.Condition, len(r.ordered))
	copy(result, r.ordered)
	return result
}

func (r *Registry) InScope(scope condition.Scope) []condition.Condition {
	if r == nil {
		return nil
	}
	result := make([]condition.Condition, 0)
	for _, cond := range r.ordered {
		if cond.Scopes().Contains(scope) {
			result = append(result, cond)
		}
	}
	return result
}

func (r *Registry) CodesInScope(scope condition.Scope) []int {
	conditions := r.InScope(scope)
	codes := make([]int, 0, len(conditions))
	for _, cond := range conditions {
		codes = append(codes, cond.Code())
	}
	return codes
}

func (r *Registry) RequiredSources(codes []int) (condition.SourceSet, error) {
	sources := make(condition.SourceSet)
	for _, code := range codes {
		cond, err := r.Lookup(code)
		if err != nil {
			return nil, err
		}
		for _, source := range cond.RequiredSources() {
			if source == "" {
				continue
			}
			sources[source] = struct{}{}
		}
	}
	return sources, nil
}
