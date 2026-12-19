package rule

import "fmt"

const SchemaVersion = 1

type Document struct {
	Version int     `json:"version"`
	Scope   string  `json:"scope,omitempty"`
	Tokens  []Token `json:"tokens"`
}

func NewDocument(scope string, tokens []Token) Document {
	copied := make([]Token, len(tokens))
	copy(copied, tokens)
	return Document{Version: SchemaVersion, Scope: scope, Tokens: copied}
}

func (d Document) ValidateVersion() error {
	if d.Version != SchemaVersion {
		return fmt.Errorf("不支持的规则文档版本: %d (支持版本 %d)", d.Version, SchemaVersion)
	}
	return nil
}
