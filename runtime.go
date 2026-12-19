package ruleforge

import (
	"fmt"
	"strings"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/meta"
	"github.com/oxyuan/ruleforge/registry"
	"github.com/oxyuan/ruleforge/render"
	"github.com/oxyuan/ruleforge/rule"
)

type (
	EvaluationMode = engine.EvaluationMode
	Token          = rule.Token
	Document       = rule.Document
	Context        = rule.Context
	Result         = engine.Result
	Condition      = condition.Condition
	Definition     = condition.Definition
	Scope          = condition.Scope
	Source         = condition.Source
	Clause         = engine.Clause
	Group          = engine.Group
)

const (
	FullEvaluation         = engine.FullEvaluation
	ShortCircuitEvaluation = engine.ShortCircuitEvaluation
)

func ParseEvaluationMode(value string) (EvaluationMode, error) {
	return engine.ParseEvaluationMode(value)
}

func NewDocument(scope string, tokens []Token) Document {
	return rule.NewDocument(scope, tokens)
}

type Option func(*settings)

type settings struct {
	evaluationMode engine.EvaluationMode
	traceEnabled   bool
}

func WithEvaluationMode(mode engine.EvaluationMode) Option {
	return func(cfg *settings) {
		cfg.evaluationMode = mode
	}
}

func WithShortCircuit() Option {
	return WithEvaluationMode(engine.ShortCircuitEvaluation)
}

func WithTrace(enabled bool) Option {
	return func(cfg *settings) {
		cfg.traceEnabled = enabled
	}
}

type Runtime struct {
	registry *registry.Registry
	engine   *engine.Engine
}

func New(conditions ...condition.Condition) (*Runtime, error) {
	return NewWith(conditions)
}

func NewWith(conditions []condition.Condition, options ...Option) (*Runtime, error) {
	cfg := settings{evaluationMode: engine.FullEvaluation, traceEnabled: true}
	for _, option := range options {
		if option != nil {
			option(&cfg)
		}
	}
	reg, err := registry.New(conditions...)
	if err != nil {
		return nil, err
	}
	eng, err := engine.New(
		reg,
		engine.WithEvaluationMode(cfg.evaluationMode),
		engine.WithTrace(cfg.traceEnabled),
	)
	if err != nil {
		return nil, err
	}
	return &Runtime{registry: reg, engine: eng}, nil
}

func (r *Runtime) ready() error {
	if r == nil || r.registry == nil || r.engine == nil {
		return fmt.Errorf("规则运行时不能为空")
	}
	return nil
}

func (r *Runtime) Registry() *registry.Registry {
	if r == nil {
		return nil
	}
	return r.registry
}

func (r *Runtime) Engine() *engine.Engine {
	if r == nil {
		return nil
	}
	return r.engine
}

func (r *Runtime) EvaluationMode() engine.EvaluationMode {
	if r == nil || r.engine == nil {
		return engine.FullEvaluation
	}
	return r.engine.EvaluationMode()
}

func (r *Runtime) TraceEnabled() bool {
	if r == nil || r.engine == nil {
		return false
	}
	return r.engine.TraceEnabled()
}

func (r *Runtime) Validate(tokens []Token) error {
	if err := r.ready(); err != nil {
		return err
	}
	return r.engine.Validate(tokens)
}

func (r *Runtime) ValidateInScope(tokens []Token, scope condition.Scope) error {
	if err := r.ready(); err != nil {
		return err
	}
	return r.engine.ValidateInScope(tokens, scope)
}

func (r *Runtime) ValidateDocument(doc Document) error {
	if err := r.ready(); err != nil {
		return err
	}
	return r.engine.ValidateDocument(doc)
}

func (r *Runtime) ValidateGroups(groups []Group) error {
	if err := r.ready(); err != nil {
		return err
	}
	return r.engine.ValidateGroups(groups)
}

func (r *Runtime) Compile(tokens []Token) (*Compiled, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	node, err := r.engine.Compile(tokens)
	if err != nil {
		return nil, err
	}
	return r.newCompiled(node)
}

func (r *Runtime) CompileInScope(tokens []Token, scope condition.Scope) (*Compiled, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	node, err := r.engine.CompileInScope(tokens, scope)
	if err != nil {
		return nil, err
	}
	return r.newCompiled(node)
}

func (r *Runtime) CompileDocument(doc Document) (*Compiled, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	node, err := r.engine.CompileDocument(doc)
	if err != nil {
		return nil, err
	}
	return r.newCompiled(node)
}

func (r *Runtime) newCompiled(node *rule.Node) (*Compiled, error) {
	tokens := r.engine.Tokens(node)
	sourceSet, err := r.engine.RequiredSources(tokens)
	if err != nil {
		return nil, err
	}
	return &Compiled{
		runtime: r,
		node:    node,
		tokens:  tokens,
		sources: sourceSet.Sorted(),
	}, nil
}

type Compiled struct {
	runtime *Runtime
	node    *rule.Node
	tokens  []rule.Token
	sources []condition.Source
}

func (c *Compiled) Match(ctx *rule.Context) engine.Result {
	if c == nil || c.runtime == nil || c.runtime.engine == nil || c.node == nil {
		return engine.Result{Err: fmt.Errorf("已编译规则不能为空")}
	}
	return c.runtime.engine.MatchNode(c.node, ctx)
}

func (c *Compiled) Node() *rule.Node {
	if c == nil {
		return nil
	}
	return c.node
}

func (c *Compiled) Tokens() []Token {
	if c == nil {
		return []Token{}
	}
	return append([]Token{}, c.tokens...)
}

func (c *Compiled) Sources() []condition.Source {
	if c == nil {
		return []condition.Source{}
	}
	return append([]condition.Source{}, c.sources...)
}

func (c *Compiled) Describe() string {
	if c == nil || c.runtime == nil || c.runtime.engine == nil {
		return ""
	}
	return render.Describe(c.runtime.engine, c.tokens)
}

func (c *Compiled) Annotate() []render.AnnotatedToken {
	if c == nil || c.runtime == nil || c.runtime.engine == nil {
		return []render.AnnotatedToken{}
	}
	return render.Annotate(c.runtime.engine, c.tokens)
}

func (c *Compiled) Expand() ([]string, error) {
	if c == nil || c.runtime == nil || c.runtime.engine == nil {
		return nil, fmt.Errorf("已编译规则不能为空")
	}
	return render.Expand(c.runtime.engine, c.tokens)
}

func (c *Compiled) Tree() (string, error) {
	if c == nil || c.runtime == nil || c.runtime.engine == nil {
		return "", fmt.Errorf("已编译规则不能为空")
	}
	return render.Tree(c.runtime.engine, c.tokens)
}

func (r *Runtime) Match(tokens []Token, ctx *rule.Context) engine.Result {
	if err := r.ready(); err != nil {
		return engine.Result{Err: err}
	}
	return r.engine.Match(tokens, ctx)
}

func (r *Runtime) MatchDocument(doc Document, ctx *rule.Context) engine.Result {
	if err := r.ready(); err != nil {
		return engine.Result{Err: err}
	}
	return r.engine.MatchDocument(doc, ctx)
}

func (r *Runtime) RequiredSources(tokens []Token) ([]condition.Source, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	sourceSet, err := r.engine.RequiredSources(tokens)
	if err != nil {
		return nil, err
	}
	return sourceSet.Sorted(), nil
}

func (r *Runtime) RequiredSourcesForDocument(doc Document) ([]condition.Source, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	sourceSet, err := r.engine.RequiredSourcesForDocument(doc)
	if err != nil {
		return nil, err
	}
	return sourceSet.Sorted(), nil
}

func (r *Runtime) Describe(tokens []Token) string {
	if err := r.ready(); err != nil {
		return ""
	}
	return render.Describe(r.engine, tokens)
}

func (r *Runtime) Annotate(tokens []Token) []render.AnnotatedToken {
	if err := r.ready(); err != nil {
		return []render.AnnotatedToken{}
	}
	return render.Annotate(r.engine, tokens)
}

func (r *Runtime) Expand(tokens []Token) ([]string, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	return render.Expand(r.engine, tokens)
}

func (r *Runtime) Tree(tokens []Token) (string, error) {
	if err := r.ready(); err != nil {
		return "", err
	}
	return render.Tree(r.engine, tokens)
}

func (r *Runtime) GroupsFromTokens(tokens []Token) ([]Group, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	return r.engine.GroupsFromTokens(tokens)
}

func (r *Runtime) Page(codes []int) (meta.Page, error) {
	if err := r.ready(); err != nil {
		return meta.Page{}, err
	}
	return meta.BuildPage(r.registry, codes)
}

func (r *Runtime) PageForScope(scope condition.Scope) (meta.Page, error) {
	if err := r.ready(); err != nil {
		return meta.Page{}, err
	}
	if strings.TrimSpace(string(scope)) == "" {
		return meta.Page{}, fmt.Errorf("作用域不能为空")
	}
	return meta.BuildPage(r.registry, r.registry.CodesInScope(scope))
}
