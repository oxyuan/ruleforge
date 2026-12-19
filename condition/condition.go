package condition

import (
	"sort"
	"sync"
	"time"

	"github.com/oxyuan/ruleforge/rule"
)

type Source string

type SourceSet map[Source]struct{}

func NewSourceSet(sources ...Source) SourceSet {
	set := make(SourceSet, len(sources))
	for _, source := range sources {
		if source == "" {
			continue
		}
		set[source] = struct{}{}
	}
	return set
}

func (s SourceSet) Has(source Source) bool {
	_, ok := s[source]
	return ok
}

func (s SourceSet) Sorted() []Source {
	sources := make([]Source, 0, len(s))
	for source := range s {
		sources = append(sources, source)
	}
	sort.Slice(sources, func(i, j int) bool {
		return sources[i] < sources[j]
	})
	return sources
}

type Scope string

type ScopeSet []Scope

func NewScopeSet(scopes ...Scope) ScopeSet {
	seen := make(map[Scope]struct{}, len(scopes))
	result := make(ScopeSet, 0, len(scopes))
	for _, scope := range scopes {
		if _, ok := seen[scope]; ok {
			continue
		}
		seen[scope] = struct{}{}
		result = append(result, scope)
	}
	return result
}

func (s ScopeSet) Contains(scope Scope) bool {
	for _, item := range s {
		if item == scope {
			return true
		}
	}
	return false
}

type Descriptor interface {
	Code() int
	Label() string
	Component() rule.Component
	Operators() []rule.Operator
	Scopes() ScopeSet
	Domain() Domain
}

type Condition interface {
	Descriptor
	Match(op rule.Operator, rawValue string, ctx *rule.Context, trace *rule.Trace) bool
	RequiredSources() []Source
}

type Definition struct {
	Code      int
	Label     string
	Component rule.Component
	Operators []rule.Operator
	Scopes    ScopeSet
	Sources   []Source
}

// BaseCondition 封装条件描述、值域懒加载与默认比较流程。
// 需要特殊语义的条件可嵌入 *BaseCondition[T] 并实现自定义的 Match。
type BaseCondition[T comparable] struct {
	definition  Definition
	buildDomain func() *ValueDomain[T]
	actual      func(ctx *rule.Context) []T
	once        sync.Once
	domain      *ValueDomain[T]
}

// NewBaseCondition 构造基础条件。actual 返回实际存在的值，
// 缺失值不应放入切片（例如 time.Time 零值需要省略）。
func NewBaseCondition[T comparable](definition Definition, buildDomain func() *ValueDomain[T], actual func(ctx *rule.Context) []T) *BaseCondition[T] {
	if buildDomain == nil {
		panic("ruleforge: 值域构造函数不能为空")
	}
	if actual == nil {
		panic("ruleforge: 实际值函数不能为空")
	}
	copied := Definition{
		Code:      definition.Code,
		Label:     definition.Label,
		Component: definition.Component,
		Operators: append([]rule.Operator(nil), definition.Operators...),
		Scopes:    append(ScopeSet(nil), definition.Scopes...),
		Sources:   append([]Source(nil), definition.Sources...),
	}
	return &BaseCondition[T]{
		definition:  copied,
		buildDomain: buildDomain,
		actual:      actual,
	}
}

func NewEnumCondition(definition Definition, options []Option, contextKey string) *BaseCondition[int] {
	copiedOptions := append([]Option(nil), options...)
	return NewBaseCondition[int](
		definition,
		func() *ValueDomain[int] { return EnumDomain(copiedOptions) },
		func(ctx *rule.Context) []int { return ctx.Ints(contextKey) },
	)
}

func NewCodeCondition(definition Definition, unit, contextKey string) *BaseCondition[int] {
	return NewBaseCondition[int](
		definition,
		func() *ValueDomain[int] { return CodeDomain(nil, unit) },
		func(ctx *rule.Context) []int { return ctx.Ints(contextKey) },
	)
}

func NewDateCondition(definition Definition, unit, contextKey string) *BaseCondition[time.Time] {
	return NewBaseCondition[time.Time](
		definition,
		func() *ValueDomain[time.Time] { return DateDomain(unit) },
		func(ctx *rule.Context) []time.Time {
			if date, ok := ctx.Date(contextKey); ok && !date.IsZero() {
				return []time.Time{date}
			}
			dates := ctx.Dates(contextKey)
			result := make([]time.Time, 0, len(dates))
			for _, date := range dates {
				if !date.IsZero() {
					result = append(result, date)
				}
			}
			return result
		},
	)
}

func (c *BaseCondition[T]) Code() int {
	return c.definition.Code
}

func (c *BaseCondition[T]) Label() string {
	return c.definition.Label
}

func (c *BaseCondition[T]) Component() rule.Component {
	return c.definition.Component
}

func (c *BaseCondition[T]) Operators() []rule.Operator {
	return append([]rule.Operator(nil), c.definition.Operators...)
}

func (c *BaseCondition[T]) Scopes() ScopeSet {
	return append(ScopeSet(nil), c.definition.Scopes...)
}

func (c *BaseCondition[T]) RequiredSources() []Source {
	return append([]Source(nil), c.definition.Sources...)
}

func (c *BaseCondition[T]) Domain() Domain {
	return c.typedDomain()
}

func (c *BaseCondition[T]) typedDomain() *ValueDomain[T] {
	c.once.Do(func() {
		domain := c.buildDomain()
		if domain == nil {
			panic("ruleforge: 值域构造函数返回空值")
		}
		c.domain = domain
	})
	return c.domain
}

func (c *BaseCondition[T]) Match(op rule.Operator, rawValue string, ctx *rule.Context, trace *rule.Trace) bool {
	var values []T
	if ctx != nil {
		values = c.actual(ctx)
	}
	return c.typedDomain().Comparator().Compare(Normalize(values), op, rawValue, c.Label(), trace)
}
