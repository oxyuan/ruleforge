package engine

import "ruleforge/rule"

func (e *Engine) Evaluate(node *rule.Node, ctx *rule.Context, trace *rule.Trace) bool {
	if node == nil {
		trace.AppendResult(false, "节点为空")
		return false
	}
	if ctx == nil {
		trace.AppendResult(false, "匹配上下文为空")
		return false
	}
	if node.Kind == rule.KindOperator {
		switch node.Operator {
		case rule.OpAnd, rule.OpOr:
			return e.evaluateLogical(node, ctx, trace)
		}
		return e.evaluateComparison(node, ctx, trace)
	}
	trace.AppendResult(false, "非操作符节点无法参与比较: kind=%s", node.Kind)
	return false
}

func (e *Engine) evaluateLogical(node *rule.Node, ctx *rule.Context, trace *rule.Trace) bool {
	isAnd := node.Operator == rule.OpAnd
	if isAnd {
		trace.Append("AND {")
	} else {
		trace.Append("OR {")
	}
	trace.Indent()

	leftMatch := e.Evaluate(node.Left, ctx, trace)
	rightMatch := false
	if e.shortCircuits(isAnd, leftMatch) {
		trace.Append("右侧分支短路跳过")
	} else {
		rightMatch = e.Evaluate(node.Right, ctx, trace)
	}

	trace.Dedent()
	result := leftMatch && rightMatch
	if !isAnd {
		result = leftMatch || rightMatch
	}
	trace.AppendResult(result, "}")
	return result
}

func (e *Engine) shortCircuits(isAnd bool, leftMatch bool) bool {
	if e.evaluationMode != ShortCircuitEvaluation {
		return false
	}
	if isAnd {
		return !leftMatch
	}
	return leftMatch
}

func (e *Engine) evaluateComparison(node *rule.Node, ctx *rule.Context, trace *rule.Trace) bool {
	if node.Left == nil || node.Right == nil {
		trace.AppendResult(false, "比较节点缺少条件或值子树")
		return false
	}
	if node.Left.Kind != rule.KindCondition || node.Right.Kind != rule.KindValue {
		trace.AppendResult(false, "比较节点子树类型非法")
		return false
	}
	cond, err := e.registry.Lookup(node.Left.Code)
	if err != nil {
		trace.AppendResult(false, "条件码未注册: code=%d", node.Left.Code)
		return false
	}
	if !node.Operator.IsValid() {
		trace.AppendResult(false, "[%s] 不支持的操作符: code=%d", cond.Label(), node.Operator.Code())
		return false
	}
	return cond.Match(node.Operator, node.Right.Value, ctx, trace)
}
