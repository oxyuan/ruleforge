package meta_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/meta"
	"github.com/oxyuan/ruleforge/rule"
)

func TestConnectors(t *testing.T) {
	connectors := meta.Connectors()
	want := []meta.Connector{
		{Kind: rule.KindOperator, Value: "1", Label: "且"},
		{Kind: rule.KindOperator, Value: "2", Label: "或"},
		{Kind: rule.KindOperator, Value: "3", Label: "（"},
		{Kind: rule.KindOperator, Value: "4", Label: "）"},
	}
	if !reflect.DeepEqual(connectors, want) {
		t.Fatalf("连接符元数据不正确:\ngot:  %+v\nwant: %+v", connectors, want)
	}
}

func TestConfigsFollowRegistryOrder(t *testing.T) {
	reg := testkit.Registry()

	configs, err := meta.Configs(reg, []int{testkit.CodeOccurredAt, testkit.CodeTag, testkit.CodeAvailability, testkit.CodeScore})
	if err != nil {
		t.Fatalf("读取条件元数据失败: %v", err)
	}
	if len(configs) != 4 {
		t.Fatalf("元数据数量不正确: %d", len(configs))
	}
	gotCodes := []string{configs[0].Value, configs[1].Value, configs[2].Value, configs[3].Value}
	wantCodes := []string{"1", "11", "12", "22"}
	if !reflect.DeepEqual(gotCodes, wantCodes) {
		t.Fatalf("元数据顺序应遵循注册表顺序: got %v want %v", gotCodes, wantCodes)
	}

	tagConfig := configs[0]
	if tagConfig.Label != "标签" || len(tagConfig.Chain) != 2 {
		t.Fatalf("条件元数据基础字段不正确: %+v", tagConfig)
	}
	wantOperationItem := meta.Item{
		Kind:      rule.KindOperator,
		Component: rule.ComponentSelect,
		Enums: []condition.Option{
			{Value: "11", Label: "等于"},
			{Value: "12", Label: "不等于"},
			{Value: "13", Label: "包含"},
			{Value: "14", Label: "不包含"},
		},
		Description: "",
	}
	if !reflect.DeepEqual(tagConfig.Chain[0], wantOperationItem) {
		t.Fatalf("操作符配置项不正确:\ngot:  %+v\nwant: %+v", tagConfig.Chain[0], wantOperationItem)
	}
	wantValueItem := meta.Item{
		Kind:      rule.KindValue,
		Component: rule.ComponentSelect,
		Enums: []condition.Option{
			{Value: "1", Label: "常规"},
			{Value: "2", Label: "加急"},
			{Value: "3", Label: "夜间"},
			{Value: "8", Label: "归档"},
		},
		Description: "",
	}
	if !reflect.DeepEqual(tagConfig.Chain[1], wantValueItem) {
		t.Fatalf("值配置项不正确:\ngot:  %+v\nwant: %+v", tagConfig.Chain[1], wantValueItem)
	}

	scoreConfig := configs[1]
	if scoreConfig.Chain[1].Component != rule.ComponentInput || scoreConfig.Chain[1].Description != "分" {
		t.Fatalf("输入框条件配置项不正确: %+v", scoreConfig.Chain[1])
	}
	if scoreConfig.Chain[1].Enums == nil || len(scoreConfig.Chain[1].Enums) != 0 {
		t.Fatalf("自由输入值域应输出非 nil 空数组: %#v", scoreConfig.Chain[1].Enums)
	}
	wantScoreOps := []condition.Option{
		{Value: "11", Label: "等于"},
		{Value: "21", Label: "大于"},
		{Value: "22", Label: "大于等于"},
		{Value: "23", Label: "小于"},
		{Value: "24", Label: "小于等于"},
	}
	if !reflect.DeepEqual(scoreConfig.Chain[0].Enums, wantScoreOps) {
		t.Fatalf("评分操作符选项不正确: %+v", scoreConfig.Chain[0].Enums)
	}

	occurredAtConfig := configs[2]
	if occurredAtConfig.Chain[1].Component != rule.ComponentDatePicker || occurredAtConfig.Chain[1].Description != "年月日" {
		t.Fatalf("日期条件配置项不正确: %+v", occurredAtConfig.Chain[1])
	}
	if occurredAtConfig.Chain[1].Enums == nil || len(occurredAtConfig.Chain[1].Enums) != 0 {
		t.Fatalf("日期值域应输出非 nil 空数组: %#v", occurredAtConfig.Chain[1].Enums)
	}

	if got, err := meta.Configs(reg, nil); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("空条件码应返回空数组: %#v %v", got, err)
	}
	if got, err := meta.Configs(reg, []int{999}); err == nil || len(got) != 0 || !strings.Contains(err.Error(), "条件码未注册") {
		t.Fatalf("未注册条件码应返回错误: %v %v", got, err)
	}
	if got, err := meta.Configs(nil, []int{testkit.CodeTag}); err == nil || len(got) != 0 || !strings.Contains(err.Error(), "注册表不能为空") {
		t.Fatalf("空注册表应返回错误: %v %v", got, err)
	}
}

func TestMetaPageJSON(t *testing.T) {
	reg := testkit.Registry()
	page, err := meta.BuildPage(reg, []int{testkit.CodeTag, testkit.CodeScore})
	if err != nil {
		t.Fatalf("构建配置页失败: %v", err)
	}
	if len(page.Connectors) != 4 || len(page.Configs) != 2 {
		t.Fatalf("配置页元数据不完整: %+v", page)
	}

	encoded, err := json.Marshal(page)
	if err != nil {
		t.Fatalf("序列化配置页失败: %v", err)
	}
	text := string(encoded)
	if !strings.Contains(text, `"kind":"operator"`) || !strings.Contains(text, `"kind":"value"`) {
		t.Fatalf("序列化结果应包含元素类型: %s", text)
	}
	if !strings.Contains(text, `"enums":[]`) {
		t.Fatalf("空枚举应为空数组: %s", text)
	}

	var decoded meta.Page
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("反序列化配置页失败: %v", err)
	}
	if !reflect.DeepEqual(decoded, page) {
		t.Fatalf("配置页 JSON 往返不一致:\ngot:  %+v\nwant: %+v", decoded, page)
	}
	if bad, err := meta.BuildPage(reg, []int{999}); err == nil || len(bad.Configs) != 0 || len(bad.Connectors) != 0 {
		t.Fatalf("非法条件码构建配置页应返回错误: %+v %v", bad, err)
	}
}
