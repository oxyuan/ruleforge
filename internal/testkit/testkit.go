// Package testkit 为各包集成测试提供通用的示例条件、注册表与 Token 构造辅助。
package testkit

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/registry"
	"github.com/oxyuan/ruleforge/rule"
)

const (
	ScopeSingle condition.Scope = "single"
	ScopeSet    condition.Scope = "set"
	ScopeShared condition.Scope = "shared"
)

const (
	CodeTag           = 1
	CodePriority      = 2
	CodeStatus        = 3
	CodeScore         = 11
	CodeOccurredAt    = 12
	CodeReferenceDate = 13
	CodeActivity      = 21
	CodeAvailability  = 22
)

const (
	SourceActivity     condition.Source = "activity"
	SourceAvailability condition.Source = "availability"
)

var DeclaredCodes = []int{
	CodeTag, CodePriority, CodeStatus,
	CodeScore, CodeOccurredAt, CodeReferenceDate,
	CodeActivity, CodeAvailability,
}

func NewTagCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeTag,
			Label:     "标签",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet(ScopeSingle, ScopeShared),
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "常规"},
				{Value: "2", Label: "加急"},
				{Value: "3", Label: "夜间"},
				{Value: "8", Label: "归档"},
			})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("tags") },
	)
}

func NewPriorityCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodePriority,
			Label:     "优先级",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet(ScopeSingle, ScopeShared),
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "低"},
				{Value: "2", Label: "中"},
				{Value: "3", Label: "高"},
				{Value: "8", Label: "紧急"},
			})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("priorities") },
	)
}

func NewStatusCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeStatus,
			Label:     "状态",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet(ScopeSingle, ScopeShared),
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "待处理"},
				{Value: "2", Label: "已完成"},
				{Value: "3", Label: "已取消"},
			})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("statuses") },
	)
}

func NewScoreCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeScore,
			Label:     "评分",
			Component: rule.ComponentInput,
			Operators: rule.EqualityAndOrderingOperators(),
			Scopes:    condition.NewScopeSet(ScopeSet),
		},
		func() *condition.ValueDomain[int] {
			return condition.CodeDomain(nil, "分")
		},
		func(ctx *rule.Context) []int { return ctx.Ints("scores") },
	)
}

func NewOccurredAtCondition() condition.Condition {
	return condition.NewBaseCondition[time.Time](
		condition.Definition{
			Code:      CodeOccurredAt,
			Label:     "发生时间",
			Component: rule.ComponentDatePicker,
			Operators: rule.OrderingOperators(),
			Scopes:    condition.NewScopeSet(ScopeSet),
		},
		func() *condition.ValueDomain[time.Time] {
			return condition.DateDomain("年月日")
		},
		func(ctx *rule.Context) []time.Time {
			date, ok := ctx.Date("occurredAt")
			if !ok || date.IsZero() {
				return nil
			}
			return []time.Time{date}
		},
	)
}

type referenceDateCondition struct {
	*condition.BaseCondition[int]
}

func NewReferenceDateCondition() condition.Condition {
	base := condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeReferenceDate,
			Label:     "基准时间",
			Component: rule.ComponentSelect,
			Operators: rule.OrderingOperators(),
			Scopes:    condition.NewScopeSet(ScopeSet),
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "开始时间"},
				{Value: "2", Label: "结束时间"},
				{Value: "3", Label: "终止时间"},
			})
		},
		func(ctx *rule.Context) []int { return nil },
	)
	return &referenceDateCondition{BaseCondition: base}
}

func (c *referenceDateCondition) Match(op rule.Operator, rawValue string, ctx *rule.Context, trace *rule.Trace) bool {
	code, err := strconv.Atoi(strings.TrimSpace(rawValue))
	if err != nil {
		trace.AppendResult(false, "%s 基准时间值格式错误: val=%s", c.Label(), rawValue)
		return false
	}
	rawDates, _ := ctx.Get("referenceDates")
	dateMap, _ := rawDates.(map[int]time.Time)
	date, ok := dateMap[code]
	// 终止时间缺失或早于 2000 年，按无终止时间约束处理
	if code == 3 && (!ok || date.IsZero() || date.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local))) {
		date = time.Date(9999, 12, 31, 0, 0, 0, 0, time.Local)
		ok = true
	}
	if !ok || date.IsZero() {
		trace.AppendResult(false, "%s 未找到对应日期: code=%d", c.Label(), code)
		return false
	}
	asOfDate, ok := ctx.Date("asOfDate")
	if !ok || asOfDate.IsZero() {
		trace.AppendResult(false, "%s 基准日期为空", c.Label())
		return false
	}
	displayValue := fmt.Sprintf("%d|%s", code, date.Format("2006-01-02"))
	return condition.CompareDates(asOfDate, date, op, displayValue, c.Label(), trace)
}

func NewActivityCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeActivity,
			Label:     "活跃状态",
			Component: rule.ComponentSelect,
			Operators: rule.ContainmentOperators(),
			Scopes:    condition.NewScopeSet(ScopeSet),
			Sources:   []condition.Source{SourceActivity},
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "活跃"},
				{Value: "2", Label: "休眠"},
			})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("activities") },
	)
}

func NewAvailabilityCondition() condition.Condition {
	return condition.NewBaseCondition[int](
		condition.Definition{
			Code:      CodeAvailability,
			Label:     "可用状态",
			Component: rule.ComponentSelect,
			Operators: rule.EqualOnlyOperators(),
			Scopes:    condition.NewScopeSet(ScopeSet),
			Sources:   []condition.Source{SourceAvailability},
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "不可用"},
				{Value: "2", Label: "可用"},
			})
		},
		func(ctx *rule.Context) []int {
			if ctx.Bool("available") {
				return []int{2}
			}
			return []int{1}
		},
	)
}

func Conditions() []condition.Condition {
	return []condition.Condition{
		NewTagCondition(),
		NewPriorityCondition(),
		NewStatusCondition(),
		NewScoreCondition(),
		NewOccurredAtCondition(),
		NewReferenceDateCondition(),
		NewActivityCondition(),
		NewAvailabilityCondition(),
	}
}

func Registry() *registry.Registry {
	return registry.MustNew(Conditions()...)
}

func ComparisonTokens(code int, op rule.Operator, value string) []rule.Token {
	return []rule.Token{rule.NewConditionToken(code), rule.NewOperatorToken(op), rule.NewValueToken(value)}
}

func InnerComplexTokens() []rule.Token {
	return []rule.Token{
		rule.NewConditionToken(CodeTag), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("1"),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(CodePriority), rule.NewOperatorToken(rule.OpNotIn), rule.NewValueToken("2,3"),
		rule.NewOperatorToken(rule.OpOr),
		rule.NewConditionToken(CodeStatus), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2"),
		rule.NewOperatorToken(rule.OpRightParen),
	}
}

func EdgeParenthesisTokens() []rule.Token {
	return []rule.Token{
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewConditionToken(CodePriority), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("8"),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewConditionToken(CodeOccurredAt), rule.NewOperatorToken(rule.OpLessThanOrEqual), rule.NewValueToken("2023-01-01"),
		rule.NewOperatorToken(rule.OpRightParen),
	}
}

func JoinTokens(op rule.Operator, parts ...[]rule.Token) []rule.Token {
	result := make([]rule.Token, 0)
	for i, part := range parts {
		if i > 0 {
			result = append(result, rule.NewOperatorToken(op))
		}
		result = append(result, part...)
	}
	return result
}

func MustTime(value string) time.Time {
	date, err := condition.ParseDate(value)
	if err != nil {
		panic(err)
	}
	return date
}
