package eval

import (
	"testing"

	"github.com/tdb-alcorn/gossip/lib/parser"
)

func TestEvalBasicValues(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "number",
			input:    "42",
			expected: 42,
		},
		{
			name:     "float",
			input:    "3.14",
			expected: 3.14,
		},
		{
			name:     "string",
			input:    `"hello"`,
			expected: `"hello"`,
		},
		{
			name:     "true",
			input:    "true",
			expected: true,
		},
		{
			name:     "false",
			input:    "false",
			expected: false,
		},
		{
			name:     "nil",
			input:    "nil",
			expected: nil,
		},
		{
			name:     "quoted symbol",
			input:    "foo:",
			expected: "foo:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if result != tt.expected {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalArithmetic(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "addition",
			input:    "[+ 1 2 3]",
			expected: 6,
		},
		{
			name:     "subtraction",
			input:    "[- 10 3]",
			expected: 7,
		},
		{
			name:     "multiplication",
			input:    "[* 2 3 4]",
			expected: 24,
		},
		{
			name:     "division",
			input:    "[/ 10 2]",
			expected: 5.0,
		},
		{
			name:     "mixed types",
			input:    "[+ 1 2.5 3]",
			expected: 6.5,
		},
		{
			name:     "empty addition",
			input:    "[+]",
			expected: 0,
		},
		{
			name:     "empty multiplication",
			input:    "[*]",
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if result != tt.expected {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalComparison(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "equal numbers",
			input:    "[= 1 1]",
			expected: true,
		},
		{
			name:     "unequal numbers",
			input:    "[= 1 2]",
			expected: false,
		},
		{
			name:     "multiple equal",
			input:    "[= 1 1 1]",
			expected: true,
		},
		{
			name:     "less than",
			input:    "[< 1 2 3]",
			expected: true,
		},
		{
			name:     "not less than",
			input:    "[< 3 2 1]",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if result != tt.expected {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalListFunctions(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "cons",
			input:    "[cons 1 2]",
			expected: []interface{}{1, 2},
		},
		{
			name:     "car",
			input:    "[car [cons 1 2]]",
			expected: 1,
		},
		{
			name:     "cdr",
			input:    "[cdr [cons 1 2]]",
			expected: []interface{}{2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if !equal(result, tt.expected) {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalTypePredicates(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "nil? nil",
			input:    "[nil? nil]",
			expected: true,
		},
		{
			name:     "nil? number",
			input:    "[nil? 42]",
			expected: false,
		},
		{
			name:     "number? integer",
			input:    "[number? 42]",
			expected: true,
		},
		{
			name:     "number? float",
			input:    "[number? 3.14]",
			expected: true,
		},
		{
			name:     "number? string",
			input:    `[number? "hello"]`,
			expected: false,
		},
		{
			name:     "string? string",
			input:    `[string? "hello"]`,
			expected: true,
		},
		{
			name:     "string? number",
			input:    "[string? 42]",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if result != tt.expected {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalSpecialForms(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:  "quote",
			input: "[quote [1 2 3]]",
			expected: &parser.Node{Type: parser.NodeList, Children: []*parser.Node{
				{Type: parser.NodeNumber, Value: 1},
				{Type: parser.NodeNumber, Value: 2},
				{Type: parser.NodeNumber, Value: 3},
			}},
		},
		{
			name:  "list literal",
			input: "[[1 2 3]]",
			expected: &parser.Node{Type: parser.NodeList, Children: []*parser.Node{
				{Type: parser.NodeNumber, Value: 1},
				{Type: parser.NodeNumber, Value: 2},
				{Type: parser.NodeNumber, Value: 3},
			}},
		},
		{
			name:     "if true",
			input:    "[if true 42 0]",
			expected: 42,
		},
		{
			name:     "if false",
			input:    "[if false 42 0]",
			expected: 0,
		},
		{
			name:     "if false no else",
			input:    "[if false 42]",
			expected: nil,
		},
		{
			name:     "define and use",
			input:    "[define x 42]",
			expected: 42,
		},
		{
			name:     "let binding",
			input:    "[let [[x 10] [y 20]] [+ x y]]",
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if !equal(result, tt.expected) {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalLambda(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "simple lambda",
			input:    "[[lambda [x] [+ x 1]] 5]",
			expected: 6,
		},
		{
			name:     "lambda with multiple parameters",
			input:    "[[lambda [x y] [+ x y]] 3 4]",
			expected: 7,
		},
		{
			name:     "nested lambda",
			input:    "[[lambda [x] [[lambda [y] [+ x y]] 2]] 3]",
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if result != tt.expected {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name        string
		input       string
		expectError bool
	}{
		{
			name:        "undefined symbol",
			input:       "undefined",
			expectError: true,
		},
		{
			name:        "division by zero",
			input:       "[/ 1 0]",
			expectError: true,
		},
		{
			name:        "wrong number of arguments",
			input:       "[car 1 2]",
			expectError: true,
		},
		{
			name:        "wrong argument type",
			input:       "[car 42]",
			expectError: true,
		},
		{
			name:        "not a function",
			input:       "[42 1 2]",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EvalString(tt.input, env)
			if tt.expectError && err == nil {
				t.Errorf("EvalString() expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("EvalString() unexpected error = %v", err)
			}
		})
	}
}

func TestEvalComplexExamples(t *testing.T) {
	env := NewStandardEnvironment()

	tests := []struct {
		name     string
		input    string
		expected interface{}
	}{
		{
			name:     "factorial function",
			input:    `[define factorial [lambda [n] [if [= n 0] 1 [* n [factorial [- n 1]]]]]]`,
			expected: "function", // Define returns the function
		},
		{
			name:     "fibonacci function",
			input:    `[define fib [lambda [n] [if [< n 2] n [+ [fib [- n 1]] [fib [- n 2]]]]]]`,
			expected: "function", // Define returns the function
		},
		{
			name:     "list operations",
			input:    "[car [cdr [cons 1 [cons 2 3]]]]",
			expected: []interface{}{2, 3},
		},
		{
			name:     "object creation",
			input:    "{foo: 123, bar: \"abc\"}",
			expected: map[string]interface{}{"foo": 123, "bar": `"abc"`},
		},
		{
			name:     "object field access",
			input:    "[get {foo: 123} foo:]",
			expected: 123,
		},
		{
			name:  "list literal syntax",
			input: "[[1 2 3]]",
			expected: &parser.Node{Type: parser.NodeList, Children: []*parser.Node{
				{Type: parser.NodeNumber, Value: 1},
				{Type: parser.NodeNumber, Value: 2},
				{Type: parser.NodeNumber, Value: 3},
			}},
		},
		{
			name:  "list literal with strings",
			input: `[["hello" "world"]]`,
			expected: &parser.Node{Type: parser.NodeList, Children: []*parser.Node{
				{Type: parser.NodeString, Value: `"hello"`},
				{Type: parser.NodeString, Value: `"world"`},
			}},
		},
		{
			name:     "object function call",
			input:    "[let [[x {foo: [lambda [] \"hello\"]}]] [x.foo]]",
			expected: `"hello"`,
		},
		{
			name:     "object function call with parameters",
			input:    "[let [[x {add: [lambda [a b] [+ a b]]}]] [x.add 5 3]]",
			expected: 8,
		},
		{
			name:  "nested list literal",
			input: "[[[1 2] [3 4]]]",
			expected: &parser.Node{Type: parser.NodeList, Children: []*parser.Node{
				{Type: parser.NodeList, Children: []*parser.Node{
					{Type: parser.NodeNumber, Value: 1},
					{Type: parser.NodeNumber, Value: 2},
				}},
				{Type: parser.NodeList, Children: []*parser.Node{
					{Type: parser.NodeNumber, Value: 3},
					{Type: parser.NodeNumber, Value: 4},
				}},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvalString(tt.input, env)
			if err != nil {
				t.Fatalf("EvalString() error = %v", err)
			}
			if tt.name == "factorial function" || tt.name == "fibonacci function" {
				// For function definitions, just check that we got a result (it's a function object)
				if result == nil {
					t.Errorf("EvalString() = %v, want non-nil result", result)
				}
			} else if !equal(result, tt.expected) {
				t.Errorf("EvalString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Helper function to compare values, including slices and parser nodes
func equal(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// Handle parser node comparison
	if aNode, ok := a.(*parser.Node); ok {
		if bNode, ok := b.(*parser.Node); ok {
			return nodesEqual(aNode, bNode)
		}
		return false
	}

	// Handle slice comparison
	if aSlice, ok := a.([]interface{}); ok {
		if bSlice, ok := b.([]interface{}); ok {
			if len(aSlice) != len(bSlice) {
				return false
			}
			for i, v := range aSlice {
				if !equal(v, bSlice[i]) {
					return false
				}
			}
			return true
		}
		return false
	}

	// Handle map comparison
	if aMap, ok := a.(map[string]interface{}); ok {
		if bMap, ok := b.(map[string]interface{}); ok {
			if len(aMap) != len(bMap) {
				return false
			}
			for key, aValue := range aMap {
				if bValue, exists := bMap[key]; !exists || !equal(aValue, bValue) {
					return false
				}
			}
			return true
		}
		return false
	}

	return a == b
}

// Helper function to compare parser nodes
func nodesEqual(a, b *parser.Node) bool {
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
