package condition

import (
	"time"

	"github.com/oxyuan/ruleforge/rule"
)

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Domain interface {
	Options() []Option
	Unit() string
	HasOptions() bool
}

type Comparator[T comparable] interface {
	Compare(actual []T, op rule.Operator, rawValue, conditionLabel string, trace *rule.Trace) bool
}

type OperatorSupport interface {
	SupportsOperator(op rule.Operator) bool
}

type RawValueValidator interface {
	ValidateRawValue(raw string) error
}

type ValueDomain[T comparable] struct {
	options    []Option
	unit       string
	comparator Comparator[T]
}

func NewValueDomain[T comparable](options []Option, unit string, comparator Comparator[T]) *ValueDomain[T] {
	if comparator == nil {
		panic("ruleforge: 比较器不能为空")
	}
	copied := make([]Option, len(options))
	copy(copied, options)
	return &ValueDomain[T]{options: copied, unit: unit, comparator: comparator}
}

func CodeDomain(options []Option, unit string) *ValueDomain[int] {
	return NewValueDomain(options, unit, CodeSetComparator{})
}

func EnumDomain(options []Option) *ValueDomain[int] {
	return CodeDomain(options, "")
}

func DateDomain(unit string) *ValueDomain[time.Time] {
	return NewValueDomain[time.Time](nil, unit, DateComparator{})
}

func (d *ValueDomain[T]) Options() []Option {
	result := make([]Option, len(d.options))
	copy(result, d.options)
	return result
}

func (d *ValueDomain[T]) Unit() string {
	return d.unit
}

func (d *ValueDomain[T]) HasOptions() bool {
	return len(d.options) > 0
}

func (d *ValueDomain[T]) Comparator() Comparator[T] {
	return d.comparator
}

func (d *ValueDomain[T]) SupportsOperator(op rule.Operator) bool {
	support, ok := any(d.comparator).(OperatorSupport)
	if !ok {
		return true
	}
	return support.SupportsOperator(op)
}

func (d *ValueDomain[T]) ValidateRawValue(raw string) error {
	validator, ok := any(d.comparator).(RawValueValidator)
	if !ok {
		return nil
	}
	return validator.ValidateRawValue(raw)
}
