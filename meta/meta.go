package meta

import (
	"strconv"

	"ruleforge/condition"
	"ruleforge/registry"
	"ruleforge/rule"
)

type Connector struct {
	Kind  rule.TokenKind `json:"kind"`
	Value string         `json:"value"`
	Label string         `json:"label"`
}

type Item struct {
	Kind        rule.TokenKind     `json:"kind"`
	Component   rule.Component     `json:"component"`
	Enums       []condition.Option `json:"enums"`
	Description string             `json:"desc"`
}

type Config struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Chain []Item `json:"chain"`
}

type Page struct {
	Configs    []Config    `json:"configList"`
	Connectors []Connector `json:"connectors"`
}

var connectorOperators = []rule.Operator{rule.OpAnd, rule.OpOr, rule.OpLeftParen, rule.OpRightParen}

func Connectors() []Connector {
	connectors := make([]Connector, 0, len(connectorOperators))
	for _, op := range connectorOperators {
		connectors = append(connectors, Connector{
			Kind:  rule.KindOperator,
			Value: strconv.Itoa(op.Code()),
			Label: op.Label(),
		})
	}
	return connectors
}

func Configs(reg *registry.Registry, codes []int) []Config {
	if len(codes) == 0 {
		return []Config{}
	}
	codeSet := make(map[int]struct{}, len(codes))
	for _, code := range codes {
		codeSet[code] = struct{}{}
	}
	configs := make([]Config, 0)
	for _, cond := range reg.All() {
		if _, ok := codeSet[cond.Code()]; !ok {
			continue
		}
		configs = append(configs, configOf(cond))
	}
	return configs
}

func configOf(cond condition.Condition) Config {
	operationOptions := make([]condition.Option, 0, len(cond.Operators()))
	for _, op := range cond.Operators() {
		operationOptions = append(operationOptions, condition.Option{
			Value: strconv.Itoa(op.Code()),
			Label: op.Label(),
		})
	}
	operationItem := Item{
		Kind:        rule.KindOperator,
		Component:   rule.ComponentSelect,
		Enums:       operationOptions,
		Description: "",
	}
	valueItem := Item{
		Kind:        rule.KindValue,
		Component:   cond.Component(),
		Enums:       cond.Domain().Options(),
		Description: cond.Domain().Unit(),
	}
	return Config{
		Value: strconv.Itoa(cond.Code()),
		Label: cond.Label(),
		Chain: []Item{operationItem, valueItem},
	}
}

func BuildPage(reg *registry.Registry, codes []int) Page {
	return Page{
		Configs:    Configs(reg, codes),
		Connectors: Connectors(),
	}
}
