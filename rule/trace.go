package rule

import (
	"fmt"
	"strings"
)

const indentUnit = "    "

// Trace 记录规则匹配的求值链路，按逻辑层级缩进并标记各节点结论。
type Trace struct {
	builder strings.Builder
	depth   int
}

func NewTrace() *Trace {
	return &Trace{}
}

func (t *Trace) Append(message string) {
	t.write(message)
}

func (t *Trace) Appendf(format string, args ...any) {
	t.write(fmt.Sprintf(format, args...))
}

func (t *Trace) AppendResult(passed bool, format string, args ...any) {
	marker := "✗"
	if passed {
		marker = "✓"
	}
	t.write(fmt.Sprintf(format, args...) + " " + marker)
}

func (t *Trace) Indent() {
	t.depth++
}

func (t *Trace) Dedent() {
	if t.depth > 0 {
		t.depth--
	}
}

func (t *Trace) String() string {
	return t.builder.String()
}

func (t *Trace) Reset() {
	t.builder.Reset()
	t.depth = 0
}

func (t *Trace) write(line string) {
	for i := 0; i < t.depth; i++ {
		t.builder.WriteString(indentUnit)
	}
	t.builder.WriteString(line)
	t.builder.WriteByte('\n')
}
