package rule

type Node struct {
	Kind     TokenKind `json:"kind"`
	Code     int       `json:"code,omitempty"`
	Operator Operator  `json:"operator,omitempty"`
	Value    string    `json:"value,omitempty"`
	Left     *Node     `json:"left,omitempty"`
	Right    *Node     `json:"right,omitempty"`
}
