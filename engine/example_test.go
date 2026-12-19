package engine_test

import (
	"fmt"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/registry"
	"github.com/oxyuan/ruleforge/render"
	"github.com/oxyuan/ruleforge/rule"
)

func ExampleEngine_Match() {
	levelCondition := condition.NewBaseCondition[int](
		condition.Definition{
			Code:      1,
			Label:     "等级",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet("order"),
		},
		func() *condition.ValueDomain[int] {
			return condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "标准"},
				{Value: "2", Label: "高级"},
			})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("levels") },
	)
	reg, err := registry.New(levelCondition)
	if err != nil {
		panic(err)
	}
	eng, err := engine.New(reg)
	if err != nil {
		panic(err)
	}

	tokens := []rule.Token{
		rule.NewConditionToken(1),
		rule.NewOperatorToken(rule.OpEqual),
		rule.NewValueToken("2"),
	}
	result := eng.Match(tokens, rule.NewContext().Set("levels", []int{2}))

	fmt.Println(result.Matched)
	fmt.Println(render.Describe(eng, tokens))
	fmt.Print(result.Trace)
	// Output:
	// true
	// 等级 = '高级'
	// ✓ 等级 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)
}
