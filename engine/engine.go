package engine

import (
	"fmt"
	"sort"

	"ruleforge/condition"
	"ruleforge/registry"
	"ruleforge/rule"
)

// EvaluationMode 定义逻辑表达式的求值策略。
type EvaluationMode int

const (
	// FullEvaluation 求值逻辑节点两侧子树，保留完整过程追踪。
	FullEvaluation EvaluationMode = iota
	// ShortCircuitEvaluation 按逻辑语义短路求值，跳过可确定的右侧子树。
	ShortCircuitEvaluation
)

// Option 配置 Engine 构造参数。
type Option func(*Engine)

// WithEvaluationMode 设置逻辑表达式求值策略，默认 FullEvaluation。
func WithEvaluationMode(mode EvaluationMode) Option {
	return func(engine *Engine) {
		engine.evaluationMode = mode
	}
}

type Engine struct {
	registry       *registry.Registry
	evaluationMode EvaluationMode
}

func New(reg *registry.Registry, options ...Option) (*Engine, error) {
	if reg == nil {
		return nil, fmt.Errorf("注册表不能为空")
	}
	eng := &Engine{registry: reg, evaluationMode: FullEvaluation}
	for _, option := range options {
		if option != nil {
			option(eng)
		}
	}
	return eng, nil
}

func MustNew(reg *registry.Registry, options ...Option) *Engine {
	eng, err := New(reg, options...)
	if err != nil {
		panic(err)
	}
	return eng
}

func (e *Engine) Registry() *registry.Registry {
	return e.registry
}

func (e *Engine) EvaluationMode() EvaluationMode {
	return e.evaluationMode
}

type Result struct {
	Matched bool
	Trace   string
}

func (e *Engine) Match(tokens []rule.Token, ctx *rule.Context) Result {
	if len(tokens) == 0 || ctx == nil {
		return Result{}
	}
	if err := e.Validate(tokens); err != nil {
		return Result{Matched: false, Trace: fmt.Sprintf("规则校验失败: %s\n", err.Error())}
	}
	node := buildTree(tokens)
	if node == nil {
		return Result{Matched: false, Trace: "表达式树构建失败\n"}
	}
	trace := rule.NewTrace()
	matched := e.Evaluate(node, ctx, trace)
	return Result{Matched: matched, Trace: trace.String()}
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
