package rule

import (
	"errors"
	"fmt"
)

var ErrUnsupportedVersion = errors.New("不支持的规则文档版本")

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
		return fmt.Errorf("%w: %d (支持版本 %d)", ErrUnsupportedVersion, d.Version, SchemaVersion)
	}
	return nil
}
