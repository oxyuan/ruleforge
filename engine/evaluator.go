package engine

import "ruleforge/rule"

func (e *Engine) Evaluate(node *rule.Node, ctx *rule.Context, log *rule.MatchLog) bool {
	if node == nil {
		log.AppendResult(false, "节点为空")
		return false
	}
	if ctx == nil {
		log.AppendResult(false, "匹配上下文为空")
		return false
	}
	if node.Kind == rule.KindOperator {
		switch node.Operator {
		case rule.OpAnd:
			log.Append("AND {")
			log.Indent()
			leftMatch := e.Evaluate(node.Left, ctx, log)
			rightMatch := e.Evaluate(node.Right, ctx, log)
			log.Dedent()
			result := leftMatch && rightMatch
			log.AppendResult(result, "}")
			return result
		case rule.OpOr:
			log.Append("OR {")
			log.Indent()
			leftMatch := e.Evaluate(node.Left, ctx, log)
			rightMatch := e.Evaluate(node.Right, ctx, log)
			log.Dedent()
			result := leftMatch || rightMatch
			log.AppendResult(result, "}")
			return result
		}
		return e.evaluateComparison(node, ctx, log)
	}
	log.AppendResult(false, "非操作符节点无法参与比较: kind=%s", node.Kind)
	return false
}

func (e *Engine) evaluateComparison(node *rule.Node, ctx *rule.Context, log *rule.MatchLog) bool {
	if node.Left == nil || node.Right == nil {
		log.AppendResult(false, "比较节点缺少条件或值子树")
		return false
	}
	if node.Left.Kind != rule.KindCondition || node.Right.Kind != rule.KindValue {
		log.AppendResult(false, "比较节点子树类型非法")
		return false
	}
	cond, err := e.registry.Lookup(node.Left.Code)
	if err != nil {
		log.AppendResult(false, "条件码未注册: code=%d", node.Left.Code)
		return false
	}
	if !node.Operator.IsValid() {
		log.AppendResult(false, "[%s] 不支持的操作符: code=%d", cond.Label(), node.Operator.Code())
		return false
	}
	return cond.Match(node.Operator, node.Right.Value, ctx, log)
}
