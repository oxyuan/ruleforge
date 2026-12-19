package rule_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oxyuan/ruleforge/rule"
)

func TestOperatorMetadataAndCategories(t *testing.T) {
	tests := []struct {
		op          rule.Operator
		symbol      string
		label       string
		logical     bool
		comparison  bool
		scalar      bool
		setCompare  bool
		containment bool
	}{
		{rule.OpAnd, "&&", "且", true, false, false, false, false},
		{rule.OpOr, "||", "或", true, false, false, false, false},
		{rule.OpLeftParen, "(", "（", false, false, false, false, false},
		{rule.OpRightParen, ")", "）", false, false, false, false, false},
		{rule.OpEqual, "=", "等于", false, true, false, true, false},
		{rule.OpNotEqual, "≠", "不等于", false, true, true, false, false},
		{rule.OpIn, "in", "包含", false, true, false, true, true},
		{rule.OpNotIn, "not in", "不包含", false, true, false, true, true},
		{rule.OpGreaterThan, ">", "大于", false, true, true, false, false},
		{rule.OpGreaterThanOrEqual, "≥", "大于等于", false, true, true, false, false},
		{rule.OpLessThan, "<", "小于", false, true, true, false, false},
		{rule.OpLessThanOrEqual, "≤", "小于等于", false, true, true, false, false},
	}
	for _, test := range tests {
		if test.op.Code() != int(test.op) {
			t.Fatalf("操作符码与常量不一致: %d", test.op)
		}
		if test.op.Symbol() != test.symbol || test.op.Label() != test.label {
			t.Fatalf("操作符 %d 文案不正确: symbol=%s label=%s", test.op, test.op.Symbol(), test.op.Label())
		}
		if test.op.IsLogical() != test.logical || test.op.IsComparison() != test.comparison ||
			test.op.IsScalarComparison() != test.scalar || test.op.IsSetComparison() != test.setCompare ||
			test.op.IsContainment() != test.containment || !test.op.IsValid() {
			t.Fatalf("操作符 %d 分类不正确", test.op)
		}
		parsed, ok := rule.ParseOperator(test.op.Code())
		if !ok || parsed != test.op {
			t.Fatalf("操作符解析失败: %d", test.op.Code())
		}
	}

	if _, ok := rule.ParseOperator(999); ok {
		t.Fatal("未知操作符码不应解析成功")
	}
	var invalid rule.Operator = 999
	if invalid.IsValid() || invalid.Symbol() != "" || invalid.Label() != "" {
		t.Fatal("未知操作符元数据应为空")
	}
	if !rule.OpLeftParen.IsLeftParen() || !rule.OpRightParen.IsRightParen() || rule.OpAnd.IsLeftParen() {
		t.Fatal("括号判断不正确")
	}
}

func TestTokenKindParsing(t *testing.T) {
	for _, kind := range []rule.TokenKind{rule.KindCondition, rule.KindOperator, rule.KindValue} {
		parsed, ok := rule.ParseTokenKind(kind.String())
		if !ok || parsed != kind {
			t.Fatalf("元素类型解析失败: %s", kind)
		}
	}
	if _, ok := rule.ParseTokenKind("operation"); ok {
		t.Fatal("旧命名 operation 不应被识别为合法元素类型")
	}
}

func TestTokenJSONContract(t *testing.T) {
	tokens := []rule.Token{
		rule.NewConditionToken(1),
		rule.NewOperatorToken(rule.OpEqual),
		rule.NewValueToken("1"),
	}
	encoded, err := json.Marshal(tokens)
	if err != nil {
		t.Fatalf("序列化 Token 失败: %v", err)
	}
	want := `[{"kind":"condition","value":"1"},{"kind":"operator","value":"11"},{"kind":"value","value":"1"}]`
	if string(encoded) != want {
		t.Fatalf("Token JSON 格式不正确:\ngot:  %s\nwant: %s", encoded, want)
	}
	var decoded []rule.Token
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("反序列化 Token 失败: %v", err)
	}
	if !reflect.DeepEqual(decoded, tokens) {
		t.Fatalf("Token JSON 往返不一致: %+v", decoded)
	}
}

func TestComponentLabels(t *testing.T) {
	if rule.ComponentSelect.Label() != "下拉选择器" || rule.ComponentDatePicker.Label() != "日期选择器" ||
		rule.ComponentInput.Label() != "输入框" || rule.Component("unknown").Label() != "" {
		t.Fatal("组件标签不正确")
	}
}

func TestContextAccessors(t *testing.T) {
	context := rule.NewContext().
		Set("int", 5).
		Set("ints", []int{1, 2}).
		Set("date", time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)).
		Set("dates", []time.Time{time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)}).
		Set("bool", true).
		Set("string", "text").
		Set("strings", []string{"a", "b"})

	if value, ok := context.Get("int"); !ok || value != 5 {
		t.Fatalf("Get 读取不正确: %v %v", value, ok)
	}
	if _, ok := context.Get("missing"); ok {
		t.Fatal("不存在的键不应返回 ok")
	}
	if number, ok := context.Int("int"); !ok || number != 5 {
		t.Fatalf("Int 读取不正确: %d %v", number, ok)
	}
	if _, ok := context.Int("string"); ok {
		t.Fatal("类型不匹配时 Int 不应成功")
	}
	if _, ok := context.Int("missing"); ok {
		t.Fatal("缺失键 Int 不应成功")
	}

	ints := context.Ints("ints")
	ints[0] = 99
	if got := context.Ints("ints"); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Ints 应返回副本: %v", got)
	}
	if got := context.Ints("string"); got != nil {
		t.Fatalf("类型不匹配时 Ints 应返回 nil: %v", got)
	}
	if got := context.Ints("missing"); got != nil {
		t.Fatalf("缺失键 Ints 应返回 nil: %v", got)
	}

	date, ok := context.Date("date")
	if !ok || !date.Equal(time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("Date 读取不正确: %v %v", date, ok)
	}
	if _, ok := context.Date("missing"); ok {
		t.Fatal("缺失键 Date 不应成功")
	}
	dates := context.Dates("dates")
	dates[0] = time.Time{}
	if got := context.Dates("dates"); len(got) != 1 || !got[0].Equal(time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("Dates 应返回副本: %v", got)
	}
	if got := context.Dates("date"); got != nil {
		t.Fatalf("类型不匹配时 Dates 应返回 nil: %v", got)
	}
	if got := context.Dates("missing"); got != nil {
		t.Fatalf("缺失键 Dates 应返回 nil: %v", got)
	}

	if !context.Bool("bool") {
		t.Fatal("Bool 读取不正确")
	}
	if context.Bool("missing") || context.Bool("int") {
		t.Fatal("缺失或类型不匹配时 Bool 应为 false")
	}
	if context.String("string") != "text" {
		t.Fatal("String 读取不正确")
	}
	if context.String("missing") != "" || context.String("int") != "" {
		t.Fatal("缺失或类型不匹配时 String 应为空")
	}
	stringsCopy := context.Strings("strings")
	stringsCopy[0] = "changed"
	if got := context.Strings("strings"); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("Strings 应返回副本: %v", got)
	}
	if got := context.Strings("string"); got != nil {
		t.Fatalf("类型不匹配时 Strings 应返回 nil: %v", got)
	}
	if got := context.Strings("missing"); got != nil {
		t.Fatalf("缺失键 Strings 应返回 nil: %v", got)
	}

	var nilContext *rule.Context
	if _, ok := nilContext.Get("int"); ok {
		t.Fatal("nil Context 读取应返回 false")
	}
	var zero rule.Context
	zero.Set("key", "value")
	if zero.String("key") != "value" {
		t.Fatal("零值 Context 应可写入")
	}
}

func TestTokenParsing(t *testing.T) {
	code, ok := rule.NewConditionToken(7).ConditionCode()
	if !ok || code != 7 {
		t.Fatalf("条件 Token 解析不正确: %d %v", code, ok)
	}
	if _, ok := rule.NewConditionToken(7).Operator(); ok {
		t.Fatal("条件 Token 不应解析为操作符")
	}
	if _, ok := rule.NewValueToken("7").ConditionCode(); ok {
		t.Fatal("值 Token 不应解析为条件码")
	}

	op, ok := rule.NewOperatorToken(rule.OpIn).Operator()
	if !ok || op != rule.OpIn {
		t.Fatalf("操作符 Token 解析不正确: %v %v", op, ok)
	}
	if _, ok := rule.NewOperatorToken(rule.OpIn).ConditionCode(); ok {
		t.Fatal("操作符 Token 不应解析为条件码")
	}
	if _, ok := (rule.Token{Kind: rule.KindCondition, Value: "abc"}).ConditionCode(); ok {
		t.Fatal("非数字条件码不应解析成功")
	}
	if _, ok := (rule.Token{Kind: rule.KindOperator, Value: "999"}).Operator(); ok {
		t.Fatal("未知操作符码不应解析成功")
	}
}

func TestTraceFormatting(t *testing.T) {
	trace := rule.NewTrace()
	trace.BeginGroup("AND")
	trace.AppendResult(true, "标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)")
	trace.BeginGroup("OR")
	trace.AppendResult(false, "状态 等于 [2]: 实际=[], 期望=[2] (实际值为空)")
	trace.Append("右侧分支短路跳过")
	trace.EndGroup(true)
	trace.EndGroup(false)
	want := "✗ AND\n" +
		"├── ✓ 标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)\n" +
		"└── ✓ OR\n" +
		"    ├── ✗ 状态 等于 [2]: 实际=[], 期望=[2] (实际值为空)\n" +
		"    └── 右侧分支短路跳过\n"
	if trace.String() != want {
		t.Fatalf("追踪格式不正确:\ngot:\n%s\nwant:\n%s", trace.String(), want)
	}
	trace.Append("")
	if trace.String() != want+"\n" {
		t.Fatalf("空追踪行应只输出换行: %q", trace.String())
	}
	trace.EndGroup(true)
	trace.Reset()
	if trace.String() != "" {
		t.Fatal("Reset 应清空追踪")
	}

	plain := rule.NewTrace()
	plain.Appendf("value=%d", 7)
	if plain.String() != "value=7\n" {
		t.Fatalf("Appendf 输出不正确: %q", plain.String())
	}
}

func TestDocumentVersionAndCopy(t *testing.T) {
	original := []rule.Token{rule.NewConditionToken(1), rule.NewOperatorToken(rule.OpEqual), rule.NewValueToken("2")}
	doc := rule.NewDocument("order", original)
	if doc.Version != rule.SchemaVersion || doc.Scope != "order" {
		t.Fatalf("规则文档基础字段不正确: %+v", doc)
	}
	original[0] = rule.NewValueToken("changed")
	if doc.Tokens[0] != rule.NewConditionToken(1) {
		t.Fatalf("规则文档应复制 Token 切片: %+v", doc.Tokens)
	}
	if err := doc.ValidateVersion(); err != nil {
		t.Fatalf("当前版本应通过校验: %v", err)
	}
	doc.Version = 0
	if err := doc.ValidateVersion(); err == nil || !errors.Is(err, rule.ErrUnsupportedVersion) ||
		!strings.Contains(err.Error(), "不支持的规则文档版本") {
		t.Fatalf("旧版本应校验失败: %v", err)
	}
	doc.Version = rule.SchemaVersion + 1
	if err := doc.ValidateVersion(); err == nil || !errors.Is(err, rule.ErrUnsupportedVersion) {
		t.Fatalf("未知版本应校验失败: %v", err)
	}
}

func TestTraceEntriesAndJSON(t *testing.T) {
	trace := rule.NewTrace()
	trace.BeginGroup("AND")
	trace.AppendResult(true, "标签 等于 [1]")
	trace.Append("右侧分支短路跳过")
	trace.EndGroup(false)

	entries := trace.Entries()
	if len(entries) != 1 {
		t.Fatalf("根条目数量不正确: %+v", entries)
	}
	root := entries[0]
	if root.Kind != rule.TraceKindGroup || root.Message != "AND" || root.Passed == nil || *root.Passed {
		t.Fatalf("逻辑节点条目不正确: %+v", root)
	}
	if len(root.Children) != 2 {
		t.Fatalf("子条目数量不正确: %+v", root.Children)
	}
	if root.Children[0].Kind != rule.TraceKindCondition || root.Children[0].Passed == nil || !*root.Children[0].Passed {
		t.Fatalf("条件条目不正确: %+v", root.Children[0])
	}
	if root.Children[1].Kind != rule.TraceKindNote || root.Children[1].Passed != nil {
		t.Fatalf("说明条目不正确: %+v", root.Children[1])
	}

	encoded, err := json.Marshal(trace)
	if err != nil {
		t.Fatalf("序列化追踪失败: %v", err)
	}
	wantJSON := `[{"kind":"group","message":"AND","passed":false,"children":[` +
		`{"kind":"condition","message":"标签 等于 [1]","passed":true},` +
		`{"kind":"note","message":"右侧分支短路跳过"}]}]`
	if string(encoded) != wantJSON {
		t.Fatalf("追踪 JSON 不正确:\ngot:  %s\nwant: %s", encoded, wantJSON)
	}
	var decoded []rule.TraceEntry
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("反序列化追踪失败: %v", err)
	}

	empty := rule.NewTrace()
	if entries := empty.Entries(); entries == nil || len(entries) != 0 {
		t.Fatalf("空追踪应返回非 nil 空切片: %#v", entries)
	}
	if encoded, err := json.Marshal(empty); err != nil || string(encoded) != "[]" {
		t.Fatalf("空追踪 JSON 应为空数组: %s %v", encoded, err)
	}
	var nilTrace *rule.Trace
	if entries := nilTrace.Entries(); entries == nil || len(entries) != 0 {
		t.Fatalf("nil 追踪应返回非 nil 空切片: %#v", entries)
	}
}

func TestOperatorSetsReturnCopies(t *testing.T) {
	first := rule.MembershipOperators()
	first[0] = rule.OpGreaterThan
	second := rule.MembershipOperators()
	if !reflect.DeepEqual(second, []rule.Operator{rule.OpEqual, rule.OpNotEqual, rule.OpIn, rule.OpNotIn}) {
		t.Fatalf("操作符集合应返回独立副本: %v", second)
	}
	sets := [][]rule.Operator{
		rule.EqualityOperators(), rule.EqualOnlyOperators(), rule.ContainmentOperators(),
		rule.OrderingOperators(), rule.EqualityAndOrderingOperators(),
	}
	for _, set := range sets {
		for _, op := range set {
			if !op.IsComparison() {
				t.Fatalf("预置操作符集合只能包含比较操作符: %v", set)
			}
		}
	}
}

func TestNilTraceIsSafeNoop(t *testing.T) {
	var trace *rule.Trace
	trace.Append("说明")
	trace.Appendf("value=%d", 1)
	trace.AppendResult(true, "条件通过")
	trace.BeginGroup("AND")
	trace.AppendResult(false, "条件失败")
	trace.EndGroup(false)
	trace.Reset()
	if trace.String() != "" {
		t.Fatalf("nil 追踪字符串应为空: %q", trace.String())
	}
	if entries := trace.Entries(); entries == nil || len(entries) != 0 {
		t.Fatalf("nil 追踪条目应为空: %#v", entries)
	}
	encoded, err := trace.MarshalJSON()
	if err != nil || string(encoded) != "[]" {
		t.Fatalf("nil 追踪 JSON 应为空数组: %s %v", encoded, err)
	}
}

func TestContextBatchConstructionAndClone(t *testing.T) {
	values := map[string]any{
		"tags":   []int{1, 2},
		"status": "active",
	}
	context := rule.NewContextWith(values)
	values["status"] = "changed"
	if got := context.String("status"); got != "active" {
		t.Fatalf("批量构造应复制外部 map: %q", got)
	}
	if context.Len() != 2 {
		t.Fatalf("上下文长度不正确: %d", context.Len())
	}
	if keys := context.Keys(); !reflect.DeepEqual(keys, []string{"status", "tags"}) {
		t.Fatalf("上下文键应排序返回: %v", keys)
	}

	clone := context.Clone()
	clone.Set("status", "other")
	if context.String("status") != "active" || clone.String("status") != "other" {
		t.Fatalf("克隆上下文应独立修改: origin=%s clone=%s", context.String("status"), clone.String("status"))
	}
	cloneInts := clone.Ints("tags")
	cloneInts[0] = 9
	if got := context.Ints("tags"); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("上下文切片访问应返回副本: %v", got)
	}

	var nilContext *rule.Context
	if nilContext.Len() != 0 || len(nilContext.Keys()) != 0 {
		t.Fatal("nil 上下文长度与键列表应为空")
	}
	if nilClone := nilContext.Clone(); nilClone == nil || nilClone.Len() != 0 {
		t.Fatalf("nil 上下文克隆应返回空上下文: %#v", nilClone)
	}
	if empty := rule.NewContextWith(nil); empty.Len() != 0 || len(empty.Keys()) != 0 {
		t.Fatalf("空 map 构造应返回空上下文: %#v", empty)
	}
}
