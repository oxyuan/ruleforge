package condition_test

import (
	"testing"
	"time"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

func TestConvenienceConstructors(t *testing.T) {
	options := []condition.Option{
		{Value: "1", Label: "标准"},
		{Value: "2", Label: "高级"},
	}
	enumCond := condition.NewEnumCondition(condition.Definition{
		Code: 1, Label: "等级", Component: rule.ComponentSelect,
		Operators: rule.MembershipOperators(), Scopes: condition.NewScopeSet("order"),
	}, options, "levels")
	options[0].Label = "已修改"
	if got := enumCond.Domain().Options(); len(got) != 2 || got[0].Label != "标准" {
		t.Fatalf("枚举条件应复制选项配置: %+v", got)
	}
	trace := rule.NewTrace()
	if !enumCond.Match(rule.OpEqual, "2", rule.NewContext().Set("levels", []int{2}), trace) {
		t.Fatalf("枚举条件匹配失败: %s", trace.String())
	}

	codeCond := condition.NewCodeCondition(condition.Definition{
		Code: 2, Label: "评分", Component: rule.ComponentInput,
		Operators: rule.EqualityAndOrderingOperators(), Scopes: condition.NewScopeSet("set"),
	}, "分", "scores")
	if codeCond.Domain().Unit() != "分" || codeCond.Domain().HasOptions() {
		t.Fatalf("整数条件值域不正确: %+v", codeCond.Domain())
	}
	trace.Reset()
	if !codeCond.Match(rule.OpGreaterThan, "3", rule.NewContext().Set("scores", []int{5}), trace) {
		t.Fatalf("整数条件匹配失败: %s", trace.String())
	}

	dateCond := condition.NewDateCondition(condition.Definition{
		Code: 3, Label: "发生时间", Component: rule.ComponentDatePicker,
		Operators: rule.OrderingOperators(), Scopes: condition.NewScopeSet("set"),
	}, "年月日", "occurredAt")
	if dateCond.Domain().Unit() != "年月日" {
		t.Fatalf("日期条件值域单位不正确: %q", dateCond.Domain().Unit())
	}
	date := mustTime("2023-01-01")
	trace.Reset()
	if !dateCond.Match(rule.OpLessThan, "2023-02-01", rule.NewContext().Set("occurredAt", date), trace) {
		t.Fatalf("单日期上下文匹配失败: %s", trace.String())
	}
	trace.Reset()
	if !dateCond.Match(rule.OpLessThan, "2023-02-01", rule.NewContext().Set("occurredAt", []time.Time{date}), trace) {
		t.Fatalf("日期列表上下文匹配失败: %s", trace.String())
	}
	trace.Reset()
	zero := time.Time{}
	if dateCond.Match(rule.OpLessThan, "2023-02-01", rule.NewContext().Set("occurredAt", []time.Time{zero}), trace) {
		t.Fatal("零值日期应从实际值中过滤")
	}
}

func TestComparisonTokensHelper(t *testing.T) {
	got := rule.NewComparisonTokens(7, rule.OpIn, "1,2")
	want := []rule.Token{
		rule.NewConditionToken(7),
		rule.NewOperatorToken(rule.OpIn),
		rule.NewValueToken("1,2"),
	}
	if len(got) != len(want) {
		t.Fatalf("比较 Token 数量不正确: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 个比较 Token 不正确: got %+v want %+v", i, got[i], want[i])
		}
	}
}
