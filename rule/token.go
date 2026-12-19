package rule

import (
	"strconv"
	"strings"
)

type TokenKind string

const (
	KindCondition TokenKind = "condition"
	KindOperator  TokenKind = "operator"
	KindValue     TokenKind = "value"
)

func (k TokenKind) String() string {
	return string(k)
}

func ParseTokenKind(value string) (TokenKind, bool) {
	kind := TokenKind(value)
	switch kind {
	case KindCondition, KindOperator, KindValue:
		return kind, true
	default:
		return "", false
	}
}

type Token struct {
	Kind  TokenKind `json:"kind"`
	Value string    `json:"value"`
}

func NewConditionToken(code int) Token {
	return Token{Kind: KindCondition, Value: strconv.Itoa(code)}
}

func NewOperatorToken(op Operator) Token {
	return Token{Kind: KindOperator, Value: strconv.Itoa(op.Code())}
}

func NewValueToken(value string) Token {
	return Token{Kind: KindValue, Value: value}
}

func NewComparisonTokens(code int, op Operator, value string) []Token {
	return []Token{NewConditionToken(code), NewOperatorToken(op), NewValueToken(value)}
}

func (t Token) ConditionCode() (int, bool) {
	if t.Kind != KindCondition {
		return 0, false
	}
	code, err := strconv.Atoi(strings.TrimSpace(t.Value))
	if err != nil {
		return 0, false
	}
	return code, true
}

func (t Token) Operator() (Operator, bool) {
	if t.Kind != KindOperator {
		return 0, false
	}
	code, err := strconv.Atoi(strings.TrimSpace(t.Value))
	if err != nil {
		return 0, false
	}
	return ParseOperator(code)
}

type Operator int

const (
	OpAnd        Operator = 1
	OpOr         Operator = 2
	OpLeftParen  Operator = 3
	OpRightParen Operator = 4

	OpEqual    Operator = 11
	OpNotEqual Operator = 12
	OpIn       Operator = 13
	OpNotIn    Operator = 14

	OpGreaterThan        Operator = 21
	OpGreaterThanOrEqual Operator = 22
	OpLessThan           Operator = 23
	OpLessThanOrEqual    Operator = 24
)

var operatorSymbols = map[Operator]string{
	OpAnd:                "&&",
	OpOr:                 "||",
	OpLeftParen:          "(",
	OpRightParen:         ")",
	OpEqual:              "=",
	OpNotEqual:           "≠",
	OpIn:                 "in",
	OpNotIn:              "not in",
	OpGreaterThan:        ">",
	OpGreaterThanOrEqual: "≥",
	OpLessThan:           "<",
	OpLessThanOrEqual:    "≤",
}

var operatorLabels = map[Operator]string{
	OpAnd:                "且",
	OpOr:                 "或",
	OpLeftParen:          "（",
	OpRightParen:         "）",
	OpEqual:              "等于",
	OpNotEqual:           "不等于",
	OpIn:                 "包含",
	OpNotIn:              "不包含",
	OpGreaterThan:        "大于",
	OpGreaterThanOrEqual: "大于等于",
	OpLessThan:           "小于",
	OpLessThanOrEqual:    "小于等于",
}

func (o Operator) Code() int {
	return int(o)
}

func (o Operator) Symbol() string {
	return operatorSymbols[o]
}

func (o Operator) Label() string {
	return operatorLabels[o]
}

func ParseOperator(code int) (Operator, bool) {
	op := Operator(code)
	if _, ok := operatorSymbols[op]; ok {
		return op, true
	}
	return 0, false
}

func (o Operator) IsValid() bool {
	_, ok := operatorSymbols[o]
	return ok
}

func (o Operator) IsLogical() bool {
	return o == OpAnd || o == OpOr
}

func (o Operator) IsComparison() bool {
	return o.IsScalarComparison() || o.IsSetComparison()
}

func (o Operator) IsScalarComparison() bool {
	switch o {
	case OpNotEqual, OpGreaterThan, OpGreaterThanOrEqual, OpLessThan, OpLessThanOrEqual:
		return true
	default:
		return false
	}
}

func (o Operator) IsSetComparison() bool {
	switch o {
	case OpEqual, OpIn, OpNotIn:
		return true
	default:
		return false
	}
}

func (o Operator) IsContainment() bool {
	return o == OpIn || o == OpNotIn
}

func (o Operator) IsLeftParen() bool {
	return o == OpLeftParen
}

func (o Operator) IsRightParen() bool {
	return o == OpRightParen
}

type Component string

const (
	ComponentSelect     Component = "select"
	ComponentDatePicker Component = "datepicker"
	ComponentInput      Component = "input"
)

func (c Component) Label() string {
	switch c {
	case ComponentSelect:
		return "下拉选择器"
	case ComponentDatePicker:
		return "日期选择器"
	case ComponentInput:
		return "输入框"
	default:
		return ""
	}
}

func MembershipOperators() []Operator {
	return []Operator{OpEqual, OpNotEqual, OpIn, OpNotIn}
}

func EqualityOperators() []Operator {
	return []Operator{OpEqual, OpNotEqual}
}

func EqualOnlyOperators() []Operator {
	return []Operator{OpEqual}
}

func ContainmentOperators() []Operator {
	return []Operator{OpIn, OpNotIn}
}

func OrderingOperators() []Operator {
	return []Operator{OpGreaterThan, OpGreaterThanOrEqual, OpLessThan, OpLessThanOrEqual}
}

func EqualityAndOrderingOperators() []Operator {
	return []Operator{OpEqual, OpGreaterThan, OpGreaterThanOrEqual, OpLessThan, OpLessThanOrEqual}
}
