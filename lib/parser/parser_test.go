package parser

import (
	"testing"
)

func TestParseBasicExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "simple symbol",
			input: "foo",
			expected: &Node{
				Type:   NodeSymbol,
				Value:  "foo",
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "simple symbol with number",
			input: "foo1",
			expected: &Node{
				Type:   NodeSymbol,
				Value:  "foo1",
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "quoted symbol",
			input: "foo:",
			expected: &Node{
				Type:   NodeSymbol,
				Value:  "foo:",
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "string literal",
			input: `"hello world"`,
			expected: &Node{
				Type:   NodeString,
				Value:  `"hello world"`,
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "integer",
			input: "123",
			expected: &Node{
				Type:   NodeNumber,
				Value:  123,
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "float",
			input: "3.14",
			expected: &Node{
				Type:   NodeNumber,
				Value:  3.14,
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "true boolean",
			input: "true",
			expected: &Node{
				Type:   NodeBoolean,
				Value:  true,
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "false boolean",
			input: "false",
			expected: &Node{
				Type:   NodeBoolean,
				Value:  false,
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "nil",
			input: "nil",
			expected: &Node{
				Type:   NodeNil,
				Value:  nil,
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseLists(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "empty list",
			input: "[]",
			expected: &Node{
				Type:     NodeList,
				Children: []*Node{},
				Line:     1,
				Column:   1,
			},
		},
		{
			name:  "simple list",
			input: "[foo bar]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "foo", Line: 1, Column: 2},
					{Type: NodeSymbol, Value: "bar", Line: 1, Column: 6},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "nested list",
			input: "[foo [bar baz]]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "foo", Line: 1, Column: 2},
					{
						Type: NodeList,
						Children: []*Node{
							{Type: NodeSymbol, Value: "bar", Line: 1, Column: 7},
							{Type: NodeSymbol, Value: "baz", Line: 1, Column: 11},
						},
						Line:   1,
						Column: 6,
					},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "list with mixed types",
			input: `[add 1 "hello" true]`,
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "add", Line: 1, Column: 2},
					{Type: NodeNumber, Value: 1, Line: 1, Column: 6},
					{Type: NodeString, Value: `"hello"`, Line: 1, Column: 8},
					{Type: NodeBoolean, Value: true, Line: 1, Column: 16},
				},
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseObjectLiterals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "simple object literal",
			input: "{foo: 123}",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "new", Line: 1, Column: 1},
					{Type: NodeSymbol, Value: "foo:", Line: 1, Column: 2},
					{Type: NodeNumber, Value: 123, Line: 1, Column: 7},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "object literal with multiple fields",
			input: `{foo: 123, bar: "abc"}`,
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "new", Line: 1, Column: 1},
					{Type: NodeSymbol, Value: "foo:", Line: 1, Column: 2},
					{Type: NodeNumber, Value: 123, Line: 1, Column: 7},
					{Type: NodeSymbol, Value: "bar:", Line: 1, Column: 12},
					{Type: NodeString, Value: `"abc"`, Line: 1, Column: 17},
				},
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseFieldAccess(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "simple field access",
			input: "obj.foo",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "get", Line: 1, Column: 1},
					{Type: NodeSymbol, Value: "obj", Line: 1, Column: 1},
					{Type: NodeSymbol, Value: "foo:", Line: 1, Column: 5},
				},
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "single line comment",
			input: "// this is a comment\nfoo",
			expected: &Node{
				Type:   NodeSymbol,
				Value:  "foo",
				Line:   2,
				Column: 1,
			},
		},
		{
			name:  "multi-line comment",
			input: "/* this is a\nmulti-line comment */\nfoo",
			expected: &Node{
				Type:   NodeSymbol,
				Value:  "foo",
				Line:   3,
				Column: 1,
			},
		},
		{
			name:  "comment in list",
			input: "[foo // comment\nbar]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "foo", Line: 1, Column: 2},
					{Type: NodeSymbol, Value: "bar", Line: 2, Column: 1},
				},
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseListLiterals(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *Node
	}{
		{
			name:  "simple list literal",
			input: "[[1 2 3]]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "quote", Line: 1, Column: 1},
					{Type: NodeList, Children: []*Node{
						{Type: NodeNumber, Value: 1, Line: 1, Column: 3},
						{Type: NodeNumber, Value: 2, Line: 1, Column: 5},
						{Type: NodeNumber, Value: 3, Line: 1, Column: 7},
					}, Line: 1, Column: 2},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "list literal with strings",
			input: `[["hello" "world"]]`,
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "quote", Line: 1, Column: 1},
					{Type: NodeList, Children: []*Node{
						{Type: NodeString, Value: `"hello"`, Line: 1, Column: 3},
						{Type: NodeString, Value: `"world"`, Line: 1, Column: 11},
					}, Line: 1, Column: 2},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "nested list literal",
			input: "[[[1 2] [3 4]]]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "quote", Line: 1, Column: 1},
					{Type: NodeList, Children: []*Node{
						{Type: NodeList, Children: []*Node{
							{Type: NodeNumber, Value: 1, Line: 1, Column: 3},
							{Type: NodeNumber, Value: 2, Line: 1, Column: 5},
						}, Line: 1, Column: 2},
						{Type: NodeList, Children: []*Node{
							{Type: NodeNumber, Value: 3, Line: 1, Column: 8},
							{Type: NodeNumber, Value: 4, Line: 1, Column: 10},
						}, Line: 1, Column: 7},
					}, Line: 1, Column: 2},
				},
				Line:   1,
				Column: 1,
			},
		},
		{
			name:  "list literal in let binding (should not desugar)",
			input: "[let [[x [[1 2 3]]]] x]",
			expected: &Node{
				Type: NodeList,
				Children: []*Node{
					{Type: NodeSymbol, Value: "let", Line: 1, Column: 1},
					{Type: NodeList, Children: []*Node{
						{Type: NodeList, Children: []*Node{
							{Type: NodeSymbol, Value: "x", Line: 1, Column: 6},
							{Type: NodeList, Children: []*Node{
								{Type: NodeList, Children: []*Node{
									{Type: NodeNumber, Value: 1, Line: 1, Column: 10},
									{Type: NodeNumber, Value: 2, Line: 1, Column: 12},
									{Type: NodeNumber, Value: 3, Line: 1, Column: 14},
								}, Line: 1, Column: 9},
							}, Line: 1, Column: 8},
						}, Line: 1, Column: 5},
					}, Line: 1, Column: 4},
					{Type: NodeSymbol, Value: "x", Line: 1, Column: 18},
				},
				Line:   1,
				Column: 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("ParseString() error = %v", err)
			}
			if !nodesEqual(result, tt.expected) {
				t.Errorf("ParseString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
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
			name:        "unterminated list",
			input:       "[foo",
			expectError: true,
		},
		{
			name:        "invalid object literal",
			input:       "{123: foo}",
			expectError: true,
		},
		{
			name:        "unexpected character",
			input:       "@",
			expectError: true,
		},
		{
			name:        "unexpected : in symbol",
			input:       "fo:o",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseString(tt.input)
			if tt.expectError && err == nil {
				t.Errorf("ParseString() expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("ParseString() unexpected error = %v", err)
			}
		})
	}
}

// Helper function to compare nodes
func nodesEqual(a, b *Node) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Type != b.Type {
		return false
	}
	if a.Value != b.Value {
		return false
	}
	if a.Line != b.Line || a.Column != b.Column {
		return false
	}
	if len(a.Children) != len(b.Children) {
		return false
	}
	for i, child := range a.Children {
		if !nodesEqual(child, b.Children[i]) {
			return false
		}
	}
	return true
}
