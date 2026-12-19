package engine

import (
	"fmt"
	"sort"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/registry"
	"github.com/oxyuan/ruleforge/rule"
)

// EvaluationMode 定义逻辑表达式的求值策略。
type EvaluationMode int

const (
	// FullEvaluation 求值逻辑节点两侧子树，保留完整过程追踪。
	FullEvaluation EvaluationMode = iota
	// ShortCircuitEvaluation 按逻辑语义短路求值，跳过可确定的右侧子树。
	ShortCircuitEvaluation
)

func (m EvaluationMode) String() string {
	switch m {
	case FullEvaluation:
		return "full"
	case ShortCircuitEvaluation:
		return "short_circuit"
	default:
		return fmt.Sprintf("unknown(%d)", int(m))
	}
}

// ParseEvaluationMode 解析配置字符串，空字符串按 full 处理。
func ParseEvaluationMode(value string) (EvaluationMode, error) {
	switch value {
	case "", "full":
		return FullEvaluation, nil
	case "short_circuit":
		return ShortCircuitEvaluation, nil
	default:
		return 0, fmt.Errorf("不支持的求值模式: %s", value)
	}
}

// Option 配置 Engine 构造参数。
type Option func(*Engine)

// WithEvaluationMode 设置逻辑表达式求值策略，默认 FullEvaluation。
func WithEvaluationMode(mode EvaluationMode) Option {
	return func(engine *Engine) {
		engine.evaluationMode = mode
	}
}

// WithTrace 设置是否记录求值追踪，默认开启。
func WithTrace(enabled bool) Option {
	return func(engine *Engine) {
		engine.traceEnabled = enabled
	}
}

type Engine struct {
	registry       *registry.Registry
	evaluationMode EvaluationMode
	traceEnabled   bool
}

func New(reg *registry.Registry, options ...Option) (*Engine, error) {
	if reg == nil {
		return nil, fmt.Errorf("注册表不能为空")
	}
	eng := &Engine{registry: reg, evaluationMode: FullEvaluation, traceEnabled: true}
	for _, option := range options {
		if option != nil {
			option(eng)
		}
	}
	if eng.evaluationMode != FullEvaluation && eng.evaluationMode != ShortCircuitEvaluation {
		return nil, fmt.Errorf("不支持的求值模式: %d", eng.evaluationMode)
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

func (e *Engine) TraceEnabled() bool {
	return e.traceEnabled
}

type Result struct {
	Matched      bool              `json:"matched"`
	Trace        string            `json:"trace"`
	TraceEntries []rule.TraceEntry `json:"traceEntries,omitempty"`
	Err          error             `json:"-"`
}

func (e *Engine) Match(tokens []rule.Token, ctx *rule.Context) Result {
	if len(tokens) == 0 {
		err := fmt.Errorf("规则 Token 列表为空")
		return e.failureResult(err, "规则校验失败: %s\n", err)
	}
	if ctx == nil {
		err := fmt.Errorf("匹配上下文不能为空")
		return e.failureResult(err, "匹配上下文为空: %s\n", err)
	}
	node, err := e.parse(tokens)
	if err != nil {
		return e.failureResult(err, "规则校验失败: %s\n", err)
	}
	return e.matchNode(node, ctx)
}

func (e *Engine) MatchNode(node *rule.Node, ctx *rule.Context) Result {
	if node == nil {
		err := fmt.Errorf("表达式树不能为空")
		return e.failureResult(err, "表达式树为空\n")
	}
	if ctx == nil {
		err := fmt.Errorf("匹配上下文不能为空")
		return e.failureResult(err, "匹配上下文为空: %s\n", err)
	}
	return e.matchNode(node, ctx)
}

func (e *Engine) matchNode(node *rule.Node, ctx *rule.Context) Result {
	if !e.traceEnabled {
		return Result{Matched: e.Evaluate(node, ctx, nil)}
	}
	trace := rule.NewTrace()
	matched := e.Evaluate(node, ctx, trace)
	return Result{
		Matched:      matched,
		Trace:        trace.String(),
		TraceEntries: trace.Entries(),
	}
}

func (e *Engine) failureResult(err error, traceFormat string, args ...any) Result {
	if !e.traceEnabled {
		return Result{Err: err}
	}
	return Result{Trace: fmt.Sprintf(traceFormat, args...), Err: err}
}

func (e *Engine) RequiredSources(tokens []rule.Token) (condition.SourceSet, error) {
	if _, err := e.parse(tokens); err != nil {
		return nil, err
	}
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
