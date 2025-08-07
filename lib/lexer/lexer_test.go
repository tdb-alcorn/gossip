package lexer

import (
	"testing"
)

func TestTokenizeBasicTokens(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "empty input",
			input: "",
			expected: []Token{
				{Type: TokenEOF, Value: "", Line: 1, Column: 1},
			},
		},
		{
			name:  "brackets",
			input: "[]",
			expected: []Token{
				{Type: TokenLeftBracket, Value: "[", Line: 1, Column: 1},
				{Type: TokenRightBracket, Value: "]", Line: 1, Column: 2},
				{Type: TokenEOF, Value: "", Line: 1, Column: 3},
			},
		},
		{
			name:  "braces",
			input: "{}",
			expected: []Token{
				{Type: TokenLeftBrace, Value: "{", Line: 1, Column: 1},
				{Type: TokenRightBrace, Value: "}", Line: 1, Column: 2},
				{Type: TokenEOF, Value: "", Line: 1, Column: 3},
			},
		},
		{
			name:  "dot and comma",
			input: ".,",
			expected: []Token{
				{Type: TokenDot, Value: ".", Line: 1, Column: 1},
				{Type: TokenComma, Value: ",", Line: 1, Column: 2},
				{Type: TokenEOF, Value: "", Line: 1, Column: 3},
			},
		},
		{
			name:  "quote",
			input: ":",
			expected: []Token{
				{Type: TokenQuote, Value: ":", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeIdentifiers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "simple identifier",
			input: "foo",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 4},
			},
		},
		{
			name:  "identifier with numbers",
			input: "foo123",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo123", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 7},
			},
		},
		{
			name:  "identifier with underscore",
			input: "foo_bar",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo_bar", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 8},
			},
		},
		{
			name:  "identifier with hyphen",
			input: "foo-bar",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo-bar", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 8},
			},
		},
		{
			name:  "quoted symbol",
			input: "foo:",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo:", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 5},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeKeywords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "true keyword",
			input: "true",
			expected: []Token{
				{Type: TokenTrue, Value: "true", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 5},
			},
		},
		{
			name:  "false keyword",
			input: "false",
			expected: []Token{
				{Type: TokenFalse, Value: "false", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 6},
			},
		},
		{
			name:  "nil keyword",
			input: "nil",
			expected: []Token{
				{Type: TokenNil, Value: "nil", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 4},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeNumbers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "integer",
			input: "123",
			expected: []Token{
				{Type: TokenNumber, Value: "123", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 4},
			},
		},
		{
			name:  "float",
			input: "3.14",
			expected: []Token{
				{Type: TokenNumber, Value: "3.14", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 5},
			},
		},
		{
			name:  "zero",
			input: "0",
			expected: []Token{
				{Type: TokenNumber, Value: "0", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "simple string",
			input: `"hello"`,
			expected: []Token{
				{Type: TokenString, Value: `"hello"`, Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 8},
			},
		},
		{
			name:  "empty string",
			input: `""`,
			expected: []Token{
				{Type: TokenString, Value: `""`, Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 3},
			},
		},
		{
			name:  "string with spaces",
			input: `"hello world"`,
			expected: []Token{
				{Type: TokenString, Value: `"hello world"`, Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 14},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "single line comment",
			input: "// this is a comment",
			expected: []Token{
				{Type: TokenComment, Value: "// this is a comment", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 1, Column: 21},
			},
		},
		{
			name:  "multi-line comment",
			input: "/* this is a\nmulti-line comment */",
			expected: []Token{
				{Type: TokenComment, Value: "/* this is a\nmulti-line comment */", Line: 1, Column: 1},
				{Type: TokenEOF, Value: "", Line: 2, Column: 22},
			},
		},
		{
			name:  "comment with code after",
			input: "// comment\nfoo",
			expected: []Token{
				{Type: TokenComment, Value: "// comment", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "foo", Line: 2, Column: 1},
				{Type: TokenEOF, Value: "", Line: 2, Column: 4},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeComplexExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "simple list",
			input: "[foo bar]",
			expected: []Token{
				{Type: TokenLeftBracket, Value: "[", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "foo", Line: 1, Column: 2},
				{Type: TokenIdentifier, Value: "bar", Line: 1, Column: 6},
				{Type: TokenRightBracket, Value: "]", Line: 1, Column: 9},
				{Type: TokenEOF, Value: "", Line: 1, Column: 10},
			},
		},
		{
			name:  "list with mixed types",
			input: `[add 1 "hello" true]`,
			expected: []Token{
				{Type: TokenLeftBracket, Value: "[", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "add", Line: 1, Column: 2},
				{Type: TokenNumber, Value: "1", Line: 1, Column: 6},
				{Type: TokenString, Value: `"hello"`, Line: 1, Column: 8},
				{Type: TokenTrue, Value: "true", Line: 1, Column: 16},
				{Type: TokenRightBracket, Value: "]", Line: 1, Column: 20},
				{Type: TokenEOF, Value: "", Line: 1, Column: 21},
			},
		},
		{
			name:  "object literal",
			input: "{foo: 123, bar: \"abc\"}",
			expected: []Token{
				{Type: TokenLeftBrace, Value: "{", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "foo:", Line: 1, Column: 2},
				{Type: TokenNumber, Value: "123", Line: 1, Column: 7},
				{Type: TokenComma, Value: ",", Line: 1, Column: 10},
				{Type: TokenIdentifier, Value: "bar:", Line: 1, Column: 12},
				{Type: TokenString, Value: `"abc"`, Line: 1, Column: 17},
				{Type: TokenRightBrace, Value: "}", Line: 1, Column: 22},
				{Type: TokenEOF, Value: "", Line: 1, Column: 23},
			},
		},
		{
			name:  "field access",
			input: "obj.foo",
			expected: []Token{
				{Type: TokenIdentifier, Value: "obj", Line: 1, Column: 1},
				{Type: TokenDot, Value: ".", Line: 1, Column: 4},
				{Type: TokenIdentifier, Value: "foo", Line: 1, Column: 5},
				{Type: TokenEOF, Value: "", Line: 1, Column: 8},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "spaces between tokens",
			input: "foo   bar",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "bar", Line: 1, Column: 7},
				{Type: TokenEOF, Value: "", Line: 1, Column: 10},
			},
		},
		{
			name:  "tabs and newlines",
			input: "foo\tbar\nbaz",
			expected: []Token{
				{Type: TokenIdentifier, Value: "foo", Line: 1, Column: 1},
				{Type: TokenIdentifier, Value: "bar", Line: 1, Column: 5},
				{Type: TokenIdentifier, Value: "baz", Line: 2, Column: 1},
				{Type: TokenEOF, Value: "", Line: 2, Column: 4},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("Tokenize() error = %v", err)
			}
			if !tokensEqual(tokens, tt.expected) {
				t.Errorf("Tokenize() = %v, want %v", tokens, tt.expected)
			}
		})
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
	}{
		{
			name:        "unterminated string",
			input:       `"unterminated`,
			expectError: true,
		},
		{
			name:        "unterminated comment",
			input:       "/* unterminated",
			expectError: true,
		},
		{
			name:        "unexpected character",
			input:       "@",
			expectError: true,
		},
		{
			name:        "invalid slash",
			input:       "/",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			_, err := lexer.Tokenize()
			if tt.expectError && err == nil {
				t.Errorf("Tokenize() expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Tokenize() unexpected error = %v", err)
			}
		})
	}
}

// Helper function to compare token slices
func tokensEqual(a, b []Token) bool {
	if len(a) != len(b) {
		return false
	}
	for i, token := range a {
		if token.Type != b[i].Type {
			return false
		}
		if token.Value != b[i].Value {
			return false
		}
		if token.Line != b[i].Line {
			return false
		}
		if token.Column != b[i].Column {
			return false
		}
	}
	return true
}
