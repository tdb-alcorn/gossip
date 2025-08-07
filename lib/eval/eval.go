package eval

import (
	"fmt"

	"github.com/tdb-alcorn/gossip/lib/parser"
)

// Environment represents the evaluation environment with variable bindings
type Environment struct {
	parent *Environment
	values map[string]interface{}
}

// NewEnvironment creates a new environment
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		parent: parent,
		values: make(map[string]interface{}),
	}
}

// Set binds a variable to a value in this environment
func (env *Environment) Set(name string, value interface{}) {
	env.values[name] = value
}

// Get retrieves a variable's value, searching up the environment chain
func (env *Environment) Get(name string) (interface{}, bool) {
	if value, exists := env.values[name]; exists {
		return value, true
	}
	if env.parent != nil {
		return env.parent.Get(name)
	}
	return nil, false
}

// Evaluator evaluates AST nodes
type Evaluator struct {
	env *Environment
}

// NewEvaluator creates a new evaluator with the given environment
func NewEvaluator(env *Environment) *Evaluator {
	return &Evaluator{env: env}
}

// Eval evaluates an AST node
func (e *Evaluator) Eval(node *parser.Node) (interface{}, error) {
	if node == nil {
		return nil, nil // Return nil for empty expressions (like comments)
	}

	switch node.Type {
	case parser.NodeSymbol:
		return e.evalSymbol(node)
	case parser.NodeNumber:
		return node.Value, nil
	case parser.NodeString:
		return node.Value, nil
	case parser.NodeBoolean:
		return node.Value, nil
	case parser.NodeNil:
		return nil, nil
	case parser.NodeList:
		return e.evalList(node)
	default:
		return nil, fmt.Errorf("unknown node type: %d", node.Type)
	}
}

// evalSymbol evaluates a symbol (variable lookup)
func (e *Evaluator) evalSymbol(node *parser.Node) (interface{}, error) {
	symbol := node.Value.(string)

	// Handle quoted symbols (symbols ending with :)
	if len(symbol) > 0 && symbol[len(symbol)-1] == ':' {
		return symbol, nil // Return quoted symbols as-is
	}

	// Look up the symbol in the environment
	if value, exists := e.env.Get(symbol); exists {
		return value, nil
	}

	return nil, fmt.Errorf("undefined symbol: %s", symbol)
}

// evalList evaluates a list (function application)
func (e *Evaluator) evalList(node *parser.Node) (interface{}, error) {
	if len(node.Children) == 0 {
		return nil, nil // Empty list evaluates to nil
	}

	// Special case: if the list has exactly one element and that element is a list,
	// return the nested list directly (e.g., [[1 2 3]] -> [1 2 3])
	if len(node.Children) == 1 && node.Children[0].Type == parser.NodeList {
		return node.Children[0], nil
	}

	// Get the first element (function)
	funcNode := node.Children[0]

	// Handle special forms first (before evaluating the function)
	if funcNode.Type == parser.NodeSymbol {
		funcName := funcNode.Value.(string)
		switch funcName {
		case "quote":
			return e.evalQuote(node)
		case "if":
			return e.evalIf(node)
		case "define":
			return e.evalDefine(node)
		case "lambda":
			return e.evalLambda(node)
		case "let":
			return e.evalLet(node)
		}
	}

	// Evaluate the first element to get the function
	funcValue, err := e.Eval(funcNode)
	if err != nil {
		return nil, err
	}

	// Handle built-in functions
	if builtin, ok := funcValue.(BuiltinFunction); ok {
		return e.evalBuiltin(builtin, node)
	}

	// Handle user-defined functions
	if userFunc, ok := funcValue.(*UserFunction); ok {
		return e.evalUserFunction(userFunc, node)
	}

	return nil, fmt.Errorf("not a function: %v", funcValue)
}

// evalQuote handles the quote special form
func (e *Evaluator) evalQuote(node *parser.Node) (interface{}, error) {
	if len(node.Children) != 2 {
		return nil, fmt.Errorf("quote expects exactly one argument")
	}
	return node.Children[1], nil
}

// evalIf handles the if special form
func (e *Evaluator) evalIf(node *parser.Node) (interface{}, error) {
	if len(node.Children) < 3 || len(node.Children) > 4 {
		return nil, fmt.Errorf("if expects 2 or 3 arguments")
	}

	// Evaluate condition
	condition, err := e.Eval(node.Children[1])
	if err != nil {
		return nil, err
	}

	// Check if condition is truthy
	if isTruthy(condition) {
		return e.Eval(node.Children[2])
	}

	// Evaluate else branch if it exists
	if len(node.Children) == 4 {
		return e.Eval(node.Children[3])
	}

	return nil, nil
}

// evalDefine handles the define special form
func (e *Evaluator) evalDefine(node *parser.Node) (interface{}, error) {
	if len(node.Children) != 3 {
		return nil, fmt.Errorf("define expects exactly 2 arguments")
	}

	// Get the variable name
	varName, ok := node.Children[1].Value.(string)
	if !ok {
		return nil, fmt.Errorf("define first argument must be a symbol")
	}

	// Evaluate the value
	value, err := e.Eval(node.Children[2])
	if err != nil {
		return nil, err
	}

	// Bind the variable
	e.env.Set(varName, value)
	return value, nil
}

// evalLambda handles the lambda special form
func (e *Evaluator) evalLambda(node *parser.Node) (interface{}, error) {
	if len(node.Children) != 3 {
		return nil, fmt.Errorf("lambda expects exactly 2 arguments")
	}

	// Get parameter list
	paramsNode := node.Children[1]
	if paramsNode.Type != parser.NodeList {
		return nil, fmt.Errorf("lambda parameters must be a list")
	}

	// Extract parameter names
	var paramNames []string
	for _, param := range paramsNode.Children {
		if param.Type != parser.NodeSymbol {
			return nil, fmt.Errorf("lambda parameter must be a symbol")
		}
		paramNames = append(paramNames, param.Value.(string))
	}

	// Create user function
	userFunc := &UserFunction{
		Params: paramNames,
		Body:   node.Children[2],
		Env:    e.env,
	}

	return userFunc, nil
}

// evalLet handles the let special form
func (e *Evaluator) evalLet(node *parser.Node) (interface{}, error) {
	if len(node.Children) != 3 {
		return nil, fmt.Errorf("let expects exactly 2 arguments")
	}

	// Create new environment for let bindings
	letEnv := NewEnvironment(e.env)

	// Get bindings list
	bindingsNode := node.Children[1]
	if bindingsNode.Type != parser.NodeList {
		return nil, fmt.Errorf("let bindings must be a list")
	}

	// Evaluate each binding
	for _, binding := range bindingsNode.Children {
		if binding.Type != parser.NodeList || len(binding.Children) != 2 {
			return nil, fmt.Errorf("let binding must be a list with 2 elements")
		}

		varName, ok := binding.Children[0].Value.(string)
		if !ok {
			return nil, fmt.Errorf("let binding variable must be a symbol")
		}

		value, err := e.Eval(binding.Children[1])
		if err != nil {
			return nil, err
		}

		letEnv.Set(varName, value)
	}

	// Evaluate body in new environment
	bodyEvaluator := NewEvaluator(letEnv)
	return bodyEvaluator.Eval(node.Children[2])
}

// evalBuiltin evaluates a built-in function
func (e *Evaluator) evalBuiltin(builtin BuiltinFunction, node *parser.Node) (interface{}, error) {
	// Evaluate arguments
	var args []interface{}
	for i := 1; i < len(node.Children); i++ {
		arg, err := e.Eval(node.Children[i])
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}

	return builtin(args)
}

// evalUserFunction evaluates a user-defined function
func (e *Evaluator) evalUserFunction(userFunc *UserFunction, node *parser.Node) (interface{}, error) {
	if len(node.Children)-1 != len(userFunc.Params) {
		return nil, fmt.Errorf("function expects %d arguments, got %d", len(userFunc.Params), len(node.Children)-1)
	}

	// Create new environment for function call
	funcEnv := NewEnvironment(userFunc.Env)

	// Evaluate arguments and bind to parameters
	for i, param := range userFunc.Params {
		arg, err := e.Eval(node.Children[i+1])
		if err != nil {
			return nil, err
		}
		funcEnv.Set(param, arg)
	}

	// Evaluate function body in new environment
	bodyEvaluator := NewEvaluator(funcEnv)
	return bodyEvaluator.Eval(userFunc.Body)
}

// BuiltinFunction represents a built-in function
type BuiltinFunction func(args []interface{}) (interface{}, error)

// UserFunction represents a user-defined function
type UserFunction struct {
	Params []string
	Body   *parser.Node
	Env    *Environment
}

// isTruthy checks if a value is truthy
func isTruthy(value interface{}) bool {
	if value == nil {
		return false
	}
	if b, ok := value.(bool); ok {
		return b
	}
	if n, ok := value.(int); ok {
		return n != 0
	}
	if f, ok := value.(float64); ok {
		return f != 0
	}
	if s, ok := value.(string); ok {
		return s != ""
	}
	return true
}

// EvalString evaluates a string input by parsing and then evaluating
func EvalString(input string, env *Environment) (interface{}, error) {
	// Parse the input
	node, err := parser.ParseString(input)
	if err != nil {
		return nil, fmt.Errorf("parse error: %v", err)
	}

	// Evaluate the parsed AST
	evaluator := NewEvaluator(env)
	return evaluator.Eval(node)
}

// EvalMultiple evaluates multiple expressions in a string, returning the last result
func EvalMultiple(input string, env *Environment) (interface{}, error) {
	// For now, we'll just use EvalString and handle multiple expressions later
	// This is a simplified approach - in a real implementation, you'd want to
	// parse multiple expressions and evaluate them sequentially
	return EvalString(input, env)
}

// NewStandardEnvironment creates an environment with standard built-in functions
func NewStandardEnvironment() *Environment {
	env := NewEnvironment(nil)

	// Arithmetic functions
	env.Set("+", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) == 0 {
			return 0, nil
		}
		sum := 0.0
		for _, arg := range args {
			switch v := arg.(type) {
			case int:
				sum += float64(v)
			case float64:
				sum += v
			default:
				return nil, fmt.Errorf("+ expects numbers, got %T", arg)
			}
		}
		if sum == float64(int(sum)) {
			return int(sum), nil
		}
		return sum, nil
	}))

	env.Set("-", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("- expects at least one argument")
		}
		if len(args) == 1 {
			switch v := args[0].(type) {
			case int:
				return -v, nil
			case float64:
				return -v, nil
			default:
				return nil, fmt.Errorf("- expects numbers, got %T", args[0])
			}
		}
		result := 0.0
		switch v := args[0].(type) {
		case int:
			result = float64(v)
		case float64:
			result = v
		default:
			return nil, fmt.Errorf("- expects numbers, got %T", args[0])
		}
		for _, arg := range args[1:] {
			switch v := arg.(type) {
			case int:
				result -= float64(v)
			case float64:
				result -= v
			default:
				return nil, fmt.Errorf("- expects numbers, got %T", arg)
			}
		}
		if result == float64(int(result)) {
			return int(result), nil
		}
		return result, nil
	}))

	env.Set("*", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) == 0 {
			return 1, nil
		}
		product := 1.0
		for _, arg := range args {
			switch v := arg.(type) {
			case int:
				product *= float64(v)
			case float64:
				product *= v
			default:
				return nil, fmt.Errorf("* expects numbers, got %T", arg)
			}
		}
		if product == float64(int(product)) {
			return int(product), nil
		}
		return product, nil
	}))

	env.Set("/", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("/ expects at least one argument")
		}
		if len(args) == 1 {
			switch v := args[0].(type) {
			case int:
				if v == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				return 1.0 / float64(v), nil
			case float64:
				if v == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				return 1.0 / v, nil
			default:
				return nil, fmt.Errorf("/ expects numbers, got %T", args[0])
			}
		}
		result := 0.0
		switch v := args[0].(type) {
		case int:
			result = float64(v)
		case float64:
			result = v
		default:
			return nil, fmt.Errorf("/ expects numbers, got %T", args[0])
		}
		for _, arg := range args[1:] {
			switch v := arg.(type) {
			case int:
				if v == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				result /= float64(v)
			case float64:
				if v == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				result /= v
			default:
				return nil, fmt.Errorf("/ expects numbers, got %T", arg)
			}
		}
		return result, nil
	}))

	// Comparison functions
	env.Set("=", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("= expects at least 2 arguments")
		}
		first := args[0]
		for _, arg := range args[1:] {
			if first != arg {
				return false, nil
			}
		}
		return true, nil
	}))

	env.Set("<", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("< expects at least 2 arguments")
		}
		for i := 0; i < len(args)-1; i++ {
			switch a := args[i].(type) {
			case int:
				switch b := args[i+1].(type) {
				case int:
					if a >= b {
						return false, nil
					}
				case float64:
					if float64(a) >= b {
						return false, nil
					}
				default:
					return nil, fmt.Errorf("< expects numbers, got %T", args[i+1])
				}
			case float64:
				switch b := args[i+1].(type) {
				case int:
					if a >= float64(b) {
						return false, nil
					}
				case float64:
					if a >= b {
						return false, nil
					}
				default:
					return nil, fmt.Errorf("< expects numbers, got %T", args[i+1])
				}
			default:
				return nil, fmt.Errorf("< expects numbers, got %T", args[i])
			}
		}
		return true, nil
	}))

	env.Set(">", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("> expects at least 2 arguments")
		}
		for i := 0; i < len(args)-1; i++ {
			switch a := args[i].(type) {
			case int:
				switch b := args[i+1].(type) {
				case int:
					if a <= b {
						return false, nil
					}
				case float64:
					if float64(a) <= b {
						return false, nil
					}
				default:
					return nil, fmt.Errorf("> expects numbers, got %T", args[i+1])
				}
			case float64:
				switch b := args[i+1].(type) {
				case int:
					if a <= float64(b) {
						return false, nil
					}
				case float64:
					if a <= b {
						return false, nil
					}
				default:
					return nil, fmt.Errorf("> expects numbers, got %T", args[i+1])
				}
			default:
				return nil, fmt.Errorf("> expects numbers, got %T", args[i])
			}
		}
		return true, nil
	}))

	// List functions
	env.Set("cons", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("cons expects exactly 2 arguments")
		}
		return []interface{}{args[0], args[1]}, nil
	}))

	env.Set("car", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("car expects exactly 1 argument")
		}
		if list, ok := args[0].([]interface{}); ok && len(list) > 0 {
			return list[0], nil
		}
		return nil, fmt.Errorf("car expects a list, got %T", args[0])
	}))

	env.Set("cdr", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("cdr expects exactly 1 argument")
		}
		if list, ok := args[0].([]interface{}); ok && len(list) > 0 {
			return list[1:], nil
		}
		return nil, fmt.Errorf("cdr expects a list, got %T", args[0])
	}))

	// Type predicates
	env.Set("nil?", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("nil? expects exactly 1 argument")
		}
		return args[0] == nil, nil
	}))

	env.Set("number?", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("number? expects exactly 1 argument")
		}
		switch args[0].(type) {
		case int, float64:
			return true, nil
		default:
			return false, nil
		}
	}))

	env.Set("string?", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("string? expects exactly 1 argument")
		}
		_, ok := args[0].(string)
		return ok, nil
	}))

	// Output functions
	env.Set("display", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		for _, arg := range args {
			fmt.Print(arg)
		}
		return nil, nil
	}))

	env.Set("newline", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 0 {
			return nil, fmt.Errorf("newline expects no arguments")
		}
		fmt.Println()
		return nil, nil
	}))

	// Object creation function
	env.Set("new", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) == 0 {
			return make(map[string]interface{}), nil
		}

		// Create object from key-value pairs
		obj := make(map[string]interface{})
		for i := 0; i < len(args); i += 2 {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("new expects even number of arguments (key-value pairs)")
			}

			key, ok := args[i].(string)
			if !ok {
				return nil, fmt.Errorf("new expects string keys, got %T", args[i])
			}

			// Remove trailing colon from key if present
			if len(key) > 0 && key[len(key)-1] == ':' {
				key = key[:len(key)-1]
			}

			obj[key] = args[i+1]
		}

		return obj, nil
	}))

	// Object field access function
	env.Set("get", BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("get expects exactly 2 arguments")
		}

		obj, ok := args[0].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("get expects object as first argument, got %T", args[0])
		}

		key, ok := args[1].(string)
		if !ok {
			return nil, fmt.Errorf("get expects string as second argument, got %T", args[1])
		}

		// Remove trailing colon from key if present
		if len(key) > 0 && key[len(key)-1] == ':' {
			key = key[:len(key)-1]
		}

		value, exists := obj[key]
		if !exists {
			return nil, fmt.Errorf("field '%s' not found in object", key)
		}

		return value, nil
	}))

	return env
}
