package engine

import (
	"fmt"
	"sort"

	"ruleforge/condition"
	"ruleforge/registry"
	"ruleforge/rule"
)

type Engine struct {
	registry *registry.Registry
}

func New(reg *registry.Registry) (*Engine, error) {
	if reg == nil {
		return nil, fmt.Errorf("注册表不能为空")
	}
	return &Engine{registry: reg}, nil
}

func MustNew(reg *registry.Registry) *Engine {
	eng, err := New(reg)
	if err != nil {
		panic(err)
	}
	return eng
}

func (e *Engine) Registry() *registry.Registry {
	return e.registry
}

type Result struct {
	Matched bool
	Log     string
}

func (e *Engine) Match(tokens []rule.Token, ctx *rule.Context) Result {
	if len(tokens) == 0 || ctx == nil {
		return Result{}
	}
	if err := e.Validate(tokens); err != nil {
		return Result{Matched: false, Log: fmt.Sprintf("规则校验失败: %s\n", err.Error())}
	}
	node := buildTree(tokens)
	if node == nil {
		return Result{Matched: false, Log: "表达式树构建失败\n"}
	}
	log := rule.NewMatchLog()
	matched := e.Evaluate(node, ctx, log)
	return Result{Matched: matched, Log: log.String()}
}

func (e *Engine) RequiredSources(tokens []rule.Token) (condition.SourceSet, error) {
	return e.registry.RequiredSources(ReferencedCodes(tokens))
}

func (e *Engine) ContainsCondition(tokens []rule.Token, code int) bool {
	for _, token := range tokens {
		if token.Kind != rule.KindCondition {
			continue
		}
		conditionCode, ok := token.ConditionCode()
		if ok && conditionCode == code {
			return true
		}
	}
	return false
}

func ReferencedCodes(tokens []rule.Token) []int {
	seen := make(map[int]struct{})
	for _, token := range tokens {
		if token.Kind != rule.KindCondition {
			continue
		}
		code, ok := token.ConditionCode()
		if !ok {
			continue
		}
		seen[code] = struct{}{}
	}
	codes := make([]int, 0, len(seen))
	for code := range seen {
		codes = append(codes, code)
	}
	sort.Ints(codes)
	return codes
}
