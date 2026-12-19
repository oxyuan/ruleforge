package engine

import (
	"fmt"
	"strings"

	"github.com/oxyuan/ruleforge/condition"
	"github.com/oxyuan/ruleforge/rule"
)

func (e *Engine) ValidateInScope(tokens []rule.Token, scope condition.Scope) error {
	if strings.TrimSpace(string(scope)) == "" {
		return fmt.Errorf("作用域不能为空")
	}
	if _, err := e.parse(tokens); err != nil {
		return err
	}
	return e.checkScope(tokens, scope)
}

func (e *Engine) CompileInScope(tokens []rule.Token, scope condition.Scope) (*rule.Node, error) {
	if strings.TrimSpace(string(scope)) == "" {
		return nil, fmt.Errorf("作用域不能为空")
	}
	node, err := e.parse(tokens)
	if err != nil {
		return nil, err
	}
	if err := e.checkScope(tokens, scope); err != nil {
		return nil, err
	}
	return node, nil
}

func (e *Engine) checkScope(tokens []rule.Token, scope condition.Scope) error {
	for _, code := range ReferencedCodes(tokens) {
		cond, err := e.registry.Lookup(code)
		if err != nil {
			return fmt.Errorf("无效的条件码: %d", code)
		}
		if !cond.Scopes().Contains(scope) {
			return fmt.Errorf("条件“%s”不支持作用域: %s", cond.Label(), scope)
		}
	}
	return nil
}

func (e *Engine) ValidateDocument(doc rule.Document) error {
	if err := doc.ValidateVersion(); err != nil {
		return err
	}
	if doc.Scope != "" {
		return e.ValidateInScope(doc.Tokens, condition.Scope(doc.Scope))
	}
	return e.Validate(doc.Tokens)
}

func (e *Engine) CompileDocument(doc rule.Document) (*rule.Node, error) {
	if err := doc.ValidateVersion(); err != nil {
		return nil, err
	}
	if doc.Scope != "" {
		return e.CompileInScope(doc.Tokens, condition.Scope(doc.Scope))
	}
	return e.Compile(doc.Tokens)
}

func (e *Engine) RequiredSourcesForDocument(doc rule.Document) (condition.SourceSet, error) {
	if err := e.ValidateDocument(doc); err != nil {
		return nil, err
	}
	return e.registry.RequiredSources(ReferencedCodes(doc.Tokens))
}

func (e *Engine) MatchDocument(doc rule.Document, ctx *rule.Context) Result {
	node, err := e.CompileDocument(doc)
	if err != nil {
		return e.failureResult(err, "规则校验失败: %s\n", err)
	}
	return e.MatchNode(node, ctx)
}
