package rule

import (
	"fmt"
	"strings"
)

// Trace 以树形结构记录规则匹配链路：逻辑节点带结论标记与子树，条件节点带实际值、期望值与原因。
type Trace struct {
	roots []*traceNode
	stack []*traceNode
}

type traceNode struct {
	message   string
	passed    bool
	hasResult bool
	children  []*traceNode
}

func NewTrace() *Trace {
	return &Trace{}
}

func (t *Trace) Append(message string) {
	t.appendNode(&traceNode{message: message})
}

func (t *Trace) Appendf(format string, args ...any) {
	t.Append(fmt.Sprintf(format, args...))
}

func (t *Trace) AppendResult(passed bool, format string, args ...any) {
	t.appendNode(&traceNode{
		message:   fmt.Sprintf(format, args...),
		passed:    passed,
		hasResult: true,
	})
}

func (t *Trace) BeginGroup(label string) {
	node := &traceNode{message: label, hasResult: true}
	t.appendNode(node)
	t.stack = append(t.stack, node)
}

func (t *Trace) EndGroup(passed bool) {
	if len(t.stack) == 0 {
		return
	}
	last := len(t.stack) - 1
	node := t.stack[last]
	node.passed = passed
	t.stack = t.stack[:last]
}

func (t *Trace) String() string {
	var builder strings.Builder
	for i, root := range t.roots {
		writeTraceNode(&builder, root, "", i == len(t.roots)-1, true)
	}
	return builder.String()
}

func (t *Trace) Reset() {
	t.roots = nil
	t.stack = nil
}

func (t *Trace) appendNode(node *traceNode) {
	if len(t.stack) == 0 {
		t.roots = append(t.roots, node)
		return
	}
	parent := t.stack[len(t.stack)-1]
	parent.children = append(parent.children, node)
}

func writeTraceNode(builder *strings.Builder, node *traceNode, prefix string, isLast, isRoot bool) {
	if !isRoot {
		builder.WriteString(prefix)
		if isLast {
			builder.WriteString("└── ")
		} else {
			builder.WriteString("├── ")
		}
	}
	if node.hasResult {
		marker := "✗"
		if node.passed {
			marker = "✓"
		}
		builder.WriteString(marker)
		builder.WriteByte(' ')
	}
	builder.WriteString(node.message)
	builder.WriteByte('\n')

	if len(node.children) == 0 {
		return
	}
	childPrefix := prefix
	if !isRoot {
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}
	}
	for i, child := range node.children {
		writeTraceNode(builder, child, childPrefix, i == len(node.children)-1, false)
	}
}
