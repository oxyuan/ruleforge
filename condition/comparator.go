package condition

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oxyuan/ruleforge/rule"
)

type CodeSetComparator struct{}

func (CodeSetComparator) SupportsOperator(op rule.Operator) bool {
	switch op {
	case rule.OpEqual, rule.OpNotEqual, rule.OpIn, rule.OpNotIn,
		rule.OpGreaterThan, rule.OpGreaterThanOrEqual, rule.OpLessThan, rule.OpLessThanOrEqual:
		return true
	default:
		return false
	}
}

func (CodeSetComparator) ValidateRawValue(raw string) error {
	for _, item := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(item)
		if _, err := strconv.Atoi(trimmed); err != nil {
			return fmt.Errorf("值 %q 不是合法整数", trimmed)
		}
	}
	return nil
}

func (CodeSetComparator) Compare(actual []int, op rule.Operator, rawValue, conditionLabel string, trace *rule.Trace) bool {
	actualValues := actual
	if actualValues == nil {
		actualValues = []int{}
	}
	rawItems := strings.Split(rawValue, ",")
	expectedValues := make([]int, 0, len(rawItems))
	for _, raw := range rawItems {
		value, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			trace.AppendResult(false, "%s 期望值解析失败: raw=%s", conditionLabel, rawValue)
			return false
		}
		expectedValues = append(expectedValues, value)
	}

	actualEmpty := len(actualValues) == 0
	operatorName := op.Label()

	switch op {
	case rule.OpEqual:
		if actualEmpty || len(actualValues) != len(expectedValues) {
			trace.AppendResult(false, "%s %s [%s]: 实际=%s, 期望=%s (实际值为空或数量不匹配)",
				conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
			return false
		}
		result := sameIntSet(actualValues, expectedValues)
		reason := "集合不一致"
		if result {
			reason = "集合完全相等"
		}
		trace.AppendResult(result, "%s %s [%s]: 实际=%s, 期望=%s (%s)",
			conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues), reason)
		return result

	case rule.OpNotEqual:
		if actualEmpty {
			trace.AppendResult(true, "%s %s [%s]: 实际=%s, 期望=%s (实际值为空)",
				conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
			return true
		}
		for _, value := range actualValues {
			if slices.Contains(expectedValues, value) {
				trace.AppendResult(false, "%s %s [%s]: 实际=%s, 期望=%s (存在交集: %d)",
					conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues), value)
				return false
			}
		}
		trace.AppendResult(true, "%s %s [%s]: 实际=%s, 期望=%s",
			conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
		return true

	case rule.OpIn:
		if actualEmpty {
			trace.AppendResult(false, "%s %s [%s]: 实际=%s, 期望=%s (实际值为空)",
				conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
			return false
		}
		result := slices.ContainsFunc(actualValues, func(value int) bool {
			return slices.Contains(expectedValues, value)
		})
		trace.AppendResult(result, "%s %s [%s]: 实际=%s, 期望=%s",
			conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
		return result

	case rule.OpNotIn:
		if actualEmpty {
			trace.AppendResult(true, "%s %s [%s]: 实际=%s, 期望=%s (实际值为空)",
				conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
			return true
		}
		for _, expectedValue := range expectedValues {
			if slices.Contains(actualValues, expectedValue) {
				trace.AppendResult(false, "%s %s [%s]: 实际=%s, 期望=%s (存在交集: %d)",
					conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues), expectedValue)
				return false
			}
		}
		trace.AppendResult(true, "%s %s [%s]: 实际=%s, 期望=%s",
			conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
		return true

	case rule.OpGreaterThan, rule.OpGreaterThanOrEqual, rule.OpLessThan, rule.OpLessThanOrEqual:
		if actualEmpty {
			trace.AppendResult(false, "%s %s [%s]: 实际=%s, 期望=%s (实际值为空)",
				conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), formatIntSlice(expectedValues))
			return false
		}
		expectedValue := expectedValues[0]
		for _, value := range actualValues {
			if !satisfiesOrdering(value, op, expectedValue) {
				trace.AppendResult(false, "%s %s [%s]: 实际=%d, 期望=%d (%s)",
					conditionLabel, operatorName, rawValue, value, expectedValue,
					orderingFailure(value, op, expectedValue))
				return false
			}
		}
		trace.AppendResult(true, "%s %s [%s]: 实际=%s, 期望=%d",
			conditionLabel, operatorName, rawValue, formatIntSlice(actualValues), expectedValue)
		return true
	}

	trace.AppendResult(false, "%s 不支持的操作符: code=%d", conditionLabel, op.Code())
	return false
}

func satisfiesOrdering(value int, op rule.Operator, expectedValue int) bool {
	switch op {
	case rule.OpGreaterThan:
		return value > expectedValue
	case rule.OpGreaterThanOrEqual:
		return value >= expectedValue
	case rule.OpLessThan:
		return value < expectedValue
	default:
		return value <= expectedValue
	}
}

func orderingFailure(value int, op rule.Operator, expectedValue int) string {
	switch op {
	case rule.OpGreaterThan:
		return fmt.Sprintf("%d <= %d", value, expectedValue)
	case rule.OpGreaterThanOrEqual:
		return fmt.Sprintf("%d < %d", value, expectedValue)
	case rule.OpLessThan:
		return fmt.Sprintf("%d >= %d", value, expectedValue)
	default:
		return fmt.Sprintf("%d > %d", value, expectedValue)
	}
}

func sameIntSet(left []int, right []int) bool {
	leftSet := make(map[int]struct{}, len(left))
	for _, value := range left {
		leftSet[value] = struct{}{}
	}
	rightSet := make(map[int]struct{}, len(right))
	for _, value := range right {
		rightSet[value] = struct{}{}
	}
	return maps.Equal(leftSet, rightSet)
}

func formatIntSlice(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

type DateComparator struct{}

func (DateComparator) SupportsOperator(op rule.Operator) bool {
	switch op {
	case rule.OpGreaterThan, rule.OpGreaterThanOrEqual, rule.OpLessThan, rule.OpLessThanOrEqual:
		return true
	default:
		return false
	}
}

func (DateComparator) ValidateRawValue(raw string) error {
	if _, err := ParseDate(raw); err != nil {
		return fmt.Errorf("日期格式非法: %s", raw)
	}
	return nil
}

func (DateComparator) Compare(actual []time.Time, op rule.Operator, rawValue, conditionLabel string, trace *rule.Trace) bool {
	var actualDate time.Time
	if len(actual) > 0 {
		actualDate = actual[0]
	}
	if actualDate.IsZero() {
		trace.AppendResult(false, "%s %s [%s]: 实际日期为空", conditionLabel, op.Label(), rawValue)
		return false
	}
	expectedDate, err := ParseDate(rawValue)
	if err != nil {
		trace.AppendResult(false, "%s 日期解析失败: value=%s", conditionLabel, rawValue)
		return false
	}
	return CompareDates(actualDate, expectedDate, op, rawValue, conditionLabel, trace)
}

func CompareDates(actual, expected time.Time, op rule.Operator, displayValue, conditionLabel string, trace *rule.Trace) bool {
	if actual.IsZero() {
		trace.AppendResult(false, "%s %s [%s]: 实际日期为空", conditionLabel, op.Label(), displayValue)
		return false
	}
	var result bool
	switch op {
	case rule.OpGreaterThan:
		result = actual.After(expected)
	case rule.OpGreaterThanOrEqual:
		result = !actual.Before(expected)
	case rule.OpLessThan:
		result = actual.Before(expected)
	case rule.OpLessThanOrEqual:
		result = !actual.After(expected)
	default:
		trace.AppendResult(false, "%s 不支持的日期比较操作符: code=%d", conditionLabel, op.Code())
		return false
	}
	trace.AppendResult(result, "%s %s [%s]: 实际=%s, 期望=%s",
		conditionLabel, op.Label(), displayValue, actual.Format("2006-01-02"), expected.Format("2006-01-02"))
	return result
}

var dateLayouts = []string{
	"2006-01-02",
	"2006-1-2",
	"2006/01/02",
	"2006/1/2",
	"2006.01.02",
	"2006.1.2",
	"20060102",
	"2006-01-02 15:04:05",
	"2006/01/02 15:04:05",
	"2006-01-02T15:04:05",
	time.RFC3339,
}

func ParseDate(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, fmt.Errorf("日期为空")
	}
	for _, layout := range dateLayouts {
		var (
			date time.Time
			err  error
		)
		if layout == time.RFC3339 {
			date, err = time.Parse(layout, trimmed)
		} else {
			date, err = time.ParseInLocation(layout, trimmed, time.Local)
		}
		if err == nil {
			return date, nil
		}
	}
	return time.Time{}, fmt.Errorf("不支持的日期格式: %s", value)
}

func Normalize[T comparable](values []T) []T {
	seen := make(map[T]struct{}, len(values))
	result := make([]T, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
