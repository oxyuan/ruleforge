package rule

import (
	"fmt"
	"strings"
)

const indentUnit = "    "

type MatchLog struct {
	builder strings.Builder
	depth   int
}

func NewMatchLog() *MatchLog {
	return &MatchLog{}
}

func (l *MatchLog) Append(message string) {
	l.write(message)
}

func (l *MatchLog) Appendf(format string, args ...any) {
	l.write(fmt.Sprintf(format, args...))
}

func (l *MatchLog) AppendResult(passed bool, format string, args ...any) {
	marker := "✗"
	if passed {
		marker = "✓"
	}
	l.write(fmt.Sprintf(format, args...) + " " + marker)
}

func (l *MatchLog) Indent() {
	l.depth++
}

func (l *MatchLog) Dedent() {
	if l.depth > 0 {
		l.depth--
	}
}

func (l *MatchLog) String() string {
	return l.builder.String()
}

func (l *MatchLog) Reset() {
	l.builder.Reset()
	l.depth = 0
}

func (l *MatchLog) write(line string) {
	for i := 0; i < l.depth; i++ {
		l.builder.WriteString(indentUnit)
	}
	l.builder.WriteString(line)
	l.builder.WriteByte('\n')
}
