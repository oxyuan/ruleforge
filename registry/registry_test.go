package registry_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/registry"
	"github.com/oxyuan/ruleforge/rule"
)

type fixtureCondition struct {
	code      int
	label     string
	component rule.Component
	operators []rule.Operator
	scopes    condition.ScopeSet
	domain    condition.Domain
	sources   []condition.Source
}

func (c fixtureCondition) Code() int                 { return c.code }
func (c fixtureCondition) Label() string             { return c.label }
func (c fixtureCondition) Component() rule.Component { return c.component }
func (c fixtureCondition) Operators() []rule.Operator {
	return c.operators
}
func (c fixtureCondition) Scopes() condition.ScopeSet { return c.scopes }
func (c fixtureCondition) Domain() condition.Domain   { return c.domain }
func (c fixtureCondition) RequiredSources() []condition.Source {
	return c.sources
}
func (c fixtureCondition) Match(rule.Operator, string, *rule.Context, *rule.Trace) bool {
	return false
}

func TestRegistryValidatesCompleteness(t *testing.T) {
	reg := testkit.Registry()
	if err := reg.ValidateCompleteness(testkit.DeclaredCodes); err != nil {
		t.Fatalf("完整实现应通过声明码校验: %v", err)
	}
	if err := reg.ValidateCompleteness(append(append([]int{}, testkit.DeclaredCodes...), 99)); err == nil {
		t.Fatal("未实现的条件码必须校验失败")
	} else if !strings.Contains(err.Error(), "条件未实现") || !strings.Contains(err.Error(), "99") {
		t.Fatalf("错误信息应包含条件未实现与条件码: %v", err)
	}
}

func TestRegistryRejectsInvalidDefinitions(t *testing.T) {
	validDomain := condition.EnumDomain([]condition.Option{{Value: "1", Label: "是"}})
	valid := fixtureCondition{
		code:      1,
		label:     "条件",
		component: rule.ComponentSelect,
		operators: []rule.Operator{rule.OpEqual},
		scopes:    condition.NewScopeSet(testkit.ScopeSingle),
		domain:    validDomain,
	}
	tests := []struct {
		name       string
		conditions []condition.Condition
		wantErr    string
	}{
		{name: "空定义", conditions: []condition.Condition{nil}, wantErr: "条件不能为空"},
		{name: "负条件码", conditions: []condition.Condition{withCode(valid, -1)}, wantErr: "条件码超出范围"},
		{name: "条件码超限", conditions: []condition.Condition{withCode(valid, registry.CodeLimit)}, wantErr: "条件码超出范围"},
		{name: "条件码重复", conditions: []condition.Condition{valid, valid}, wantErr: "条件码重复"},
		{name: "名称为空", conditions: []condition.Condition{withLabel(valid, " ")}, wantErr: "条件名称为空"},
		{name: "组件为空", conditions: []condition.Condition{withComponent(valid, "")}, wantErr: "条件组件为空"},
		{name: "操作符为空", conditions: []condition.Condition{withOperators(valid)}, wantErr: "条件操作符为空"},
		{name: "作用域为空", conditions: []condition.Condition{withScopes(valid)}, wantErr: "条件作用域为空"},
		{name: "作用域包含空值", conditions: []condition.Condition{withScopes(valid, condition.ScopeSet{""})}, wantErr: "条件作用域包含空值"},
		{name: "值域为空", conditions: []condition.Condition{withDomain(valid, nil)}, wantErr: "条件值域为空"},
		{name: "组件非法", conditions: []condition.Condition{withComponent(valid, "slider")}, wantErr: "条件组件非法"},
		{name: "非法操作符", conditions: []condition.Condition{withOperators(valid, 999)}, wantErr: "条件操作符非法"},
		{name: "逻辑操作符", conditions: []condition.Condition{withOperators(valid, rule.OpAnd)}, wantErr: "必须为比较操作符"},
		{name: "重复操作符", conditions: []condition.Condition{withOperators(valid, rule.OpEqual, rule.OpEqual)}, wantErr: "条件操作符重复"},
		{
			name: "日期值域不支持等于操作",
			conditions: []condition.Condition{withOperators(
				withDomain(valid, condition.DateDomain("年月日")),
				rule.OpEqual,
			)},
			wantErr: "条件操作符不受值域支持",
		},
		{
			name: "数据源包含空值",
			conditions: []condition.Condition{withSources(valid,
				[]condition.Source{" "},
			)},
			wantErr: "条件数据源包含空值",
		},
		{
			name: "数据源重复",
			conditions: []condition.Condition{withSources(valid,
				[]condition.Source{"activity", "activity"},
			)},
			wantErr: "条件数据源重复",
		},
		{
			name: "值域选项重复",
			conditions: []condition.Condition{withDomain(valid, condition.EnumDomain([]condition.Option{
				{Value: "1", Label: "是"},
				{Value: "1", Label: "否"},
			}))},
			wantErr: "值域选项值重复",
		},
		{
			name: "值域选项值为空",
			conditions: []condition.Condition{withDomain(valid, condition.EnumDomain([]condition.Option{
				{Value: " ", Label: "空"},
			}))},
			wantErr: "值域选项值为空",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := registry.New(test.conditions...)
			if err == nil {
				t.Fatalf("期望校验失败: %s", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("错误信息应包含 %q, 实际: %v", test.wantErr, err)
			}
		})
	}
}

func withCode(cond fixtureCondition, code int) fixtureCondition {
	cond.code = code
	return cond
}

func withLabel(cond fixtureCondition, label string) fixtureCondition {
	cond.label = label
	return cond
}

func withComponent(cond fixtureCondition, component rule.Component) fixtureCondition {
	cond.component = component
	return cond
}

func withOperators(cond fixtureCondition, operators ...rule.Operator) fixtureCondition {
	cond.operators = operators
	return cond
}

func withScopes(cond fixtureCondition, scopes ...condition.ScopeSet) fixtureCondition {
	if len(scopes) == 0 {
		cond.scopes = nil
		return cond
	}
	cond.scopes = scopes[0]
	return cond
}

func withDomain(cond fixtureCondition, domain condition.Domain) fixtureCondition {
	cond.domain = domain
	return cond
}

func withSources(cond fixtureCondition, sources []condition.Source) fixtureCondition {
	cond.sources = sources
	return cond
}

func TestRegistryLookupAndOrdering(t *testing.T) {
	reg := testkit.Registry()

	all := reg.All()
	codes := make([]int, 0, len(all))
	for _, cond := range all {
		codes = append(codes, cond.Code())
	}
	if !reflect.DeepEqual(codes, testkit.DeclaredCodes) {
		t.Fatalf("目录顺序应与注册顺序一致: got %v want %v", codes, testkit.DeclaredCodes)
	}

	cond, err := reg.Lookup(testkit.CodeTag)
	if err != nil {
		t.Fatalf("已注册条件应可读取: %v", err)
	}
	if cond.Label() != "标签" {
		t.Fatalf("条件标签不正确: %s", cond.Label())
	}
	if _, err := reg.Lookup(999); err == nil || !strings.Contains(err.Error(), "999") {
		t.Fatalf("未注册条件码应报错并包含条件码: %v", err)
	}
	if _, err := reg.Lookup(-1); err == nil {
		t.Fatal("负数条件码应报错")
	}

	if got := reg.CodesInScope(testkit.ScopeSingle); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("按单作用域条件码不正确: %v", got)
	}
	if got := reg.CodesInScope(testkit.ScopeShared); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("共享作用域条件码不正确: %v", got)
	}
	if got := reg.CodesInScope(testkit.ScopeSet); !reflect.DeepEqual(got, []int{11, 12, 13, 21, 22}) {
		t.Fatalf("按套作用域条件码不正确: %v", got)
	}
	if got := reg.CodesInScope("unknown"); len(got) != 0 {
		t.Fatalf("未知作用域应返回空: %v", got)
	}
	if inScope := reg.InScope(testkit.ScopeSet); len(inScope) != 5 || inScope[0].Code() != testkit.CodeScore {
		t.Fatalf("InScope 结果不正确: %v", inScope)
	}

	all[0] = nil
	if reg.All()[0] == nil {
		t.Fatal("All 应返回副本，外部修改不应影响注册表")
	}
}

func TestRegistryRequiredSources(t *testing.T) {
	reg := testkit.Registry()

	sources, err := reg.RequiredSources([]int{testkit.CodeTag, testkit.CodeActivity, testkit.CodeAvailability})
	if err != nil {
		t.Fatalf("汇总数据源失败: %v", err)
	}
	want := []condition.Source{testkit.SourceActivity, testkit.SourceAvailability}
	if got := sources.Sorted(); !reflect.DeepEqual(got, want) {
		t.Fatalf("所需数据源不正确: got %v want %v", got, want)
	}
	if !sources.Has(testkit.SourceActivity) || !sources.Has(testkit.SourceAvailability) {
		t.Fatal("数据源集合应包含声明的数据源")
	}

	empty, err := reg.RequiredSources([]int{testkit.CodeTag, testkit.CodePriority})
	if err != nil {
		t.Fatalf("无外部数据源条件汇总失败: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("不应产生外部数据源: %v", empty)
	}
	if nilSources, err := reg.RequiredSources(nil); err != nil || len(nilSources) != 0 {
		t.Fatalf("空条件码应返回空集合: %v %v", nilSources, err)
	}
	if _, err := reg.RequiredSources([]int{999}); err == nil {
		t.Fatal("包含未知条件码时应报错")
	}
}

func TestRegistryNilSafety(t *testing.T) {
	var nilRegistry *registry.Registry
	if _, err := nilRegistry.Lookup(1); err == nil || !strings.Contains(err.Error(), "注册表不能为空") {
		t.Fatalf("nil 注册表查找应报错: %v", err)
	}
	if nilRegistry.All() != nil || nilRegistry.InScope(testkit.ScopeSingle) != nil {
		t.Fatal("nil 注册表列表应返回 nil")
	}
	if err := nilRegistry.ValidateCompleteness([]int{1}); err == nil {
		t.Fatal("nil 注册表声明校验应失败")
	}
	if _, err := registry.New(); err != nil {
		t.Fatalf("空注册表构造应成功: %v", err)
	}
}

func TestMustNewPanicsOnInvalidRegistry(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("非法注册表应触发 panic")
		}
	}()
	registry.MustNew(nil)
}
