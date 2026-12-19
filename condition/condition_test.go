package condition_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

func TestDomainsAndParsing(t *testing.T) {
	enum := condition.EnumDomain([]condition.Option{{Value: "1", Label: "是"}})
	if !enum.HasOptions() || enum.Unit() != "" || len(enum.Options()) != 1 {
		t.Fatalf("枚举值域不正确: %+v", enum)
	}
	code := condition.CodeDomain(nil, "分")
	if code.HasOptions() || code.Unit() != "分" || len(code.Options()) != 0 {
		t.Fatalf("自由输入值域不正确: %+v", code)
	}
	if code.Options() == nil {
		t.Fatal("空选项列表应为非 nil 切片")
	}
	date := condition.DateDomain("年月日")
	if date.HasOptions() || date.Unit() != "年月日" {
		t.Fatalf("日期值域不正确: %+v", date)
	}
	if got := condition.Normalize([]int{2, 1, 2, 3, 1}); !reflect.DeepEqual(got, []int{2, 1, 3}) {
		t.Fatalf("Normalize 应去重并保留顺序: %v", got)
	}
	if got := condition.Normalize[int](nil); len(got) != 0 {
		t.Fatalf("Normalize 空输入应返回空: %v", got)
	}

	parsed, err := condition.ParseDate("2023/1/2")
	if err != nil || !parsed.Equal(mustTime("2023-01-02")) {
		t.Fatalf("日期解析不正确: %v %v", parsed, err)
	}
	if _, err := condition.ParseDate(" "); err == nil {
		t.Fatal("空日期应解析失败")
	}
	if _, err := condition.ParseDate("2023-13-40"); err == nil {
		t.Fatal("非法日期应解析失败")
	}
}

func TestScopeAndSourceCollections(t *testing.T) {
	scopes := condition.NewScopeSet("set", "single", "set")
	if !reflect.DeepEqual([]condition.Scope(scopes), []condition.Scope{"set", "single"}) {
		t.Fatalf("作用域应去重并保留插入顺序: %v", scopes)
	}
	if !scopes.Contains("single") || scopes.Contains("shared") {
		t.Fatalf("作用域包含判断不正确: %v", scopes)
	}

	sources := condition.NewSourceSet("", "b", "a", "b")
	if got := sources.Sorted(); !reflect.DeepEqual(got, []condition.Source{"a", "b"}) {
		t.Fatalf("数据源应忽略空值并排序: %v", got)
	}
	if sources.Has("") || !sources.Has("a") {
		t.Fatalf("数据源包含判断不正确: %v", sources)
	}
}

func TestComparatorsUnsupportedCases(t *testing.T) {
	trace := rule.NewTrace()
	if (condition.CodeSetComparator{}).Compare([]int{1}, rule.OpAnd, "1", "标签", trace) {
		t.Fatal("集合比较器不支持逻辑操作符")
	}
	if !strings.Contains(trace.String(), "不支持的操作") {
		t.Fatalf("不支持操作应写入追踪: %s", trace.String())
	}

	trace.Reset()
	if (condition.DateComparator{}).Compare([]time.Time{mustTime("2023-01-01")}, rule.OpEqual, "bad-date", "发生时间", trace) {
		t.Fatal("日期比较器解析失败时应不匹配")
	}
	if !strings.Contains(trace.String(), "日期解析失败") {
		t.Fatalf("日期解析失败应写入追踪: %s", trace.String())
	}

	trace.Reset()
	if condition.CompareDates(mustTime("2023-01-01"), mustTime("2023-01-02"), rule.OpEqual, "2023-01-02", "发生时间", trace) {
		t.Fatal("日期比较不支持等于操作")
	}
	if !strings.Contains(trace.String(), "不支持的日期比较操作") {
		t.Fatalf("不支持日期比较操作应写入追踪: %s", trace.String())
	}

	trace.Reset()
	if condition.CompareDates(time.Time{}, mustTime("2023-01-02"), rule.OpLessThan, "2023-01-02", "发生时间", trace) {
		t.Fatal("实际日期为空时应不匹配")
	}
	if !strings.Contains(trace.String(), "实际日期为空") {
		t.Fatalf("实际日期为空应写入追踪: %s", trace.String())
	}

	trace.Reset()
	if (condition.DateComparator{}).Compare(nil, rule.OpLessThan, "2023-01-02", "发生时间", trace) {
		t.Fatal("实际值为空时应不匹配")
	}
	if !strings.Contains(trace.String(), "实际日期为空") {
		t.Fatalf("实际值为空应写入追踪: %s", trace.String())
	}
}

func TestValueDomainCapabilities(t *testing.T) {
	code := condition.CodeDomain(nil, "分")
	for _, op := range []rule.Operator{
		rule.OpEqual, rule.OpNotEqual, rule.OpIn, rule.OpNotIn,
		rule.OpGreaterThan, rule.OpGreaterThanOrEqual, rule.OpLessThan, rule.OpLessThanOrEqual,
	} {
		if !code.SupportsOperator(op) {
			t.Fatalf("整数值域应支持比较操作符 %s", op.Label())
		}
	}
	if code.SupportsOperator(rule.OpAnd) || code.SupportsOperator(rule.OpLeftParen) {
		t.Fatal("整数值域不应支持逻辑操作符或括号")
	}
	if err := code.ValidateRawValue("1, 2"); err != nil {
		t.Fatalf("合法整数列表应通过校验: %v", err)
	}
	if err := code.ValidateRawValue("1, x"); err == nil || !strings.Contains(err.Error(), "不是合法整数") {
		t.Fatalf("非法整数应报错: %v", err)
	}

	date := condition.DateDomain("年月日")
	for _, op := range []rule.Operator{
		rule.OpGreaterThan, rule.OpGreaterThanOrEqual, rule.OpLessThan, rule.OpLessThanOrEqual,
	} {
		if !date.SupportsOperator(op) {
			t.Fatalf("日期值域应支持排序操作符 %s", op.Label())
		}
	}
	if date.SupportsOperator(rule.OpEqual) || date.SupportsOperator(rule.OpIn) {
		t.Fatal("日期值域不应支持等于或包含操作符")
	}
	if err := date.ValidateRawValue("2023-01-02"); err != nil {
		t.Fatalf("合法日期应通过校验: %v", err)
	}
	if err := date.ValidateRawValue("bad-date"); err == nil || !strings.Contains(err.Error(), "日期格式非法") {
		t.Fatalf("非法日期应报错: %v", err)
	}
}

func TestBaseConditionDomainAndPanics(t *testing.T) {
	var events []string
	cond := condition.NewBaseCondition[int](
		condition.Definition{
			Code:      1,
			Label:     "等级",
			Component: rule.ComponentSelect,
			Operators: rule.MembershipOperators(),
			Scopes:    condition.NewScopeSet("order"),
		},
		func() *condition.ValueDomain[int] {
			events = append(events, "build")
			return condition.EnumDomain([]condition.Option{{Value: "1", Label: "标准"}})
		},
		func(ctx *rule.Context) []int { return ctx.Ints("levels") },
	)

	if len(events) != 0 {
		t.Fatal("值域应在首次访问时构建")
	}
	first := cond.Domain()
	second := cond.Domain()
	if first != second || len(events) != 1 {
		t.Fatalf("值域应只构建一次并保持同一实例: %d %v %v", len(events), first, second)
	}

	trace := rule.NewTrace()
	if !cond.Match(rule.OpEqual, "1", rule.NewContext().Set("levels", []int{1}), trace) {
		t.Fatalf("基础条件匹配失败: %s", trace.String())
	}
	if cond.Match(rule.OpEqual, "1", nil, trace) {
		t.Fatal("nil 上下文应按空实际值处理")
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("comparator 为空应触发 panic")
			}
		}()
		condition.NewValueDomain[int](nil, "", nil)
	}()

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("实际值函数为空应触发 panic")
			}
		}()
		condition.NewBaseCondition[int](condition.Definition{Code: 1}, func() *condition.ValueDomain[int] {
			return condition.EnumDomain(nil)
		}, nil)
	}()

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("值域构造函数为空应触发 panic")
			}
		}()
		condition.NewBaseCondition[int](condition.Definition{Code: 1}, nil, func(*rule.Context) []int { return nil })
	}()

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("值域构造返回空应触发 panic")
			}
		}()
		empty := condition.NewBaseCondition[int](condition.Definition{Code: 1}, func() *condition.ValueDomain[int] {
			return nil
		}, func(*rule.Context) []int { return nil })
		_ = empty.Domain()
	}()
}

func mustTime(value string) time.Time {
	date, err := condition.ParseDate(value)
	if err != nil {
		panic(err)
	}
	return date
}
