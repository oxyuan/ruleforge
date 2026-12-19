package ruleforge_test

import (
	"fmt"

	"github.com/oxyuan/ruleforge"
	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

func ExampleRuntime() {
	level := condition.NewEnumCondition(
		ruleforge.Definition{
			Code:      1,
			Label:     "等级",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet("order"),
		},
		[]condition.Option{
			{Value: "1", Label: "标准"},
			{Value: "2", Label: "高级"},
		},
		"levels",
	)
	runtime, err := ruleforge.New(level)
	if err != nil {
		panic(err)
	}
	compiled, err := runtime.Compile(rule.NewComparisonTokens(1, rule.OpEqual, "2"))
	if err != nil {
		panic(err)
	}
	result := compiled.Match(rule.NewContext().Set("levels", []int{2}))
	fmt.Println(result.Matched)
	fmt.Println(compiled.Describe())
	fmt.Print(result.Trace)
	// Output:
	// true
	// 等级 = '高级'
	// ✓ 等级 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)
}
