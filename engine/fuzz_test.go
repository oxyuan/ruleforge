package engine_test

import (
	"reflect"
	"testing"

	"github.com/oxyuan/ruleforge/engine"
	"github.com/oxyuan/ruleforge/internal/testkit"
	"github.com/oxyuan/ruleforge/rule"
)

func FuzzValidateAndCompile(f *testing.F) {
	validTokens := testkit.InnerComplexTokens()
	seed := make([]byte, 0, len(validTokens)*2)
	for _, token := range validTokens {
		seed = append(seed, byte(len(seed)%3), byte(len(token.Value)))
	}
	f.Add(seed)
	f.Add([]byte{0, 1, 2, 3, 4, 5})
	f.Add([]byte{})

	eng := engine.MustNew(testkit.Registry())
	f.Fuzz(func(t *testing.T, data []byte) {
		tokens := decodeTokens(data)
		err := eng.Validate(tokens)
		node, compileErr := eng.Compile(tokens)
		if (err == nil) != (compileErr == nil) {
			t.Fatalf("Validate 与 Compile 结果不一致: validate=%v compile=%v tokens=%+v", err, compileErr, tokens)
		}
		if err != nil {
			return
		}
		if node == nil {
			t.Fatalf("校验通过的规则应生成表达式树: %+v", tokens)
		}
		roundTrip := eng.Tokens(node)
		if err := eng.Validate(roundTrip); err != nil {
			t.Fatalf("序列化结果应通过校验: %v\noriginal=%+v\nroundTrip=%+v", err, tokens, roundTrip)
		}
		roundTripNode, err := eng.Compile(roundTrip)
		if err != nil {
			t.Fatalf("序列化结果应可编译: %v", err)
		}
		if twice := eng.Tokens(roundTripNode); !reflect.DeepEqual(twice, roundTrip) {
			t.Fatalf("序列化应保持幂等:\nfirst=%+v\nsecond=%+v", roundTrip, twice)
		}
		result := eng.Match(tokens, rule.NewContext())
		if result.Err != nil {
			t.Fatalf("合法规则匹配不应返回错误: %v", result.Err)
		}
	})
}

func decodeTokens(data []byte) []rule.Token {
	pool := []rule.Token{
		rule.NewConditionToken(testkit.CodeTag),
		rule.NewConditionToken(testkit.CodeStatus),
		rule.NewConditionToken(testkit.CodeScore),
		rule.NewConditionToken(testkit.CodeOccurredAt),
		rule.NewConditionToken(999),
		rule.NewOperatorToken(rule.OpEqual),
		rule.NewOperatorToken(rule.OpNotEqual),
		rule.NewOperatorToken(rule.OpIn),
		rule.NewOperatorToken(rule.OpNotIn),
		rule.NewOperatorToken(rule.OpGreaterThan),
		rule.NewOperatorToken(rule.OpAnd),
		rule.NewOperatorToken(rule.OpOr),
		rule.NewOperatorToken(rule.OpLeftParen),
		rule.NewOperatorToken(rule.OpRightParen),
		rule.NewValueToken("1"),
		rule.NewValueToken("8"),
		rule.NewValueToken("2,3"),
		rule.NewValueToken("2023-01-01"),
		rule.NewValueToken(" "),
		{Kind: rule.KindOperator, Value: "999"},
		{Kind: "unknown", Value: "x"},
	}
	if len(data) > 64 {
		data = data[:64]
	}
	tokens := make([]rule.Token, 0, len(data))
	for _, value := range data {
		tokens = append(tokens, pool[int(value)%len(pool)])
	}
	return tokens
}

func BenchmarkMatch(b *testing.B) {
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		b.Fatal(err)
	}
	tokens := testkit.InnerComplexTokens()
	context := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if result := eng.Match(tokens, context); !result.Matched || result.Err != nil {
			b.Fatalf("匹配失败: %+v", result)
		}
	}
}

func BenchmarkMatchNode(b *testing.B) {
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		b.Fatal(err)
	}
	tokens := testkit.InnerComplexTokens()
	node, err := eng.Compile(tokens)
	if err != nil {
		b.Fatal(err)
	}
	context := rule.NewContext().
		Set("tags", []int{1}).
		Set("priorities", []int{8}).
		Set("statuses", []int{2})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if result := eng.MatchNode(node, context); !result.Matched || result.Err != nil {
			b.Fatalf("匹配失败: %+v", result)
		}
	}
}

func BenchmarkValidate(b *testing.B) {
	eng, err := engine.New(testkit.Registry())
	if err != nil {
		b.Fatal(err)
	}
	tokens := testkit.InnerComplexTokens()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := eng.Validate(tokens); err != nil {
			b.Fatal(err)
		}
	}
}
