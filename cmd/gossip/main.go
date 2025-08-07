package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tdb-alcorn/gossip/lib/eval"
	"github.com/tdb-alcorn/gossip/lib/parser"
)

// prettyPrint formats a value for display in the REPL
func prettyPrint(value interface{}) string {
	switch v := value.(type) {
	case []interface{}:
		return prettyPrintList(v)
	case map[string]interface{}:
		return prettyPrintObject(v)
	case *parser.Node:
		return prettyPrintNode(v)
	case *eval.UserFunction:
		return "function"
	case string:
		// Don't add extra quotes for strings that are already quoted
		if len(v) > 0 && v[0] == '"' && v[len(v)-1] == '"' {
			return v
		}
		return fmt.Sprintf("%q", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// prettyPrintList formats a list for display
func prettyPrintList(list []interface{}) string {
	if len(list) == 0 {
		return "[]"
	}

	var parts []string
	for _, item := range list {
		if item == nil {
			parts = append(parts, "[]")
		} else {
			parts = append(parts, prettyPrint(item))
		}
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// prettyPrintObject formats an object for display
func prettyPrintObject(obj map[string]interface{}) string {
	if len(obj) == 0 {
		return "{}"
	}

	var parts []string
	for key, value := range obj {
		parts = append(parts, fmt.Sprintf("%s: %s", key, prettyPrint(value)))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// prettyPrintNode formats a parser node for display
func prettyPrintNode(node *parser.Node) string {
	if node == nil {
		return "[]"
	}

	switch node.Type {
	case parser.NodeList:
		if len(node.Children) == 0 {
			return "[]"
		}
		var parts []string
		for _, child := range node.Children {
			parts = append(parts, prettyPrintNode(child))
		}
		return "[" + strings.Join(parts, " ") + "]"
	case parser.NodeSymbol:
		return node.Value.(string)
	case parser.NodeNumber:
		return fmt.Sprintf("%v", node.Value)
	case parser.NodeString:
		return node.Value.(string)
	case parser.NodeBoolean:
		return fmt.Sprintf("%v", node.Value)
	case parser.NodeNil:
		return "[]"
	default:
		return fmt.Sprintf("%v", node.Value)
	}
}

func main() {
	fmt.Println("Welcome to Gossip Lisp REPL!")
	fmt.Println("Type expressions to evaluate them.")
	fmt.Println("Type 'exit' or 'quit' to exit.")
	fmt.Println()

	env := eval.NewStandardEnvironment()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("gossip> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		// Check for exit commands
		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		// Evaluate the input
		result, err := eval.EvalString(input, env)
		if err != nil {
			fmt.Printf("Error: %v\n\n", err)
			continue
		}

		// Print the result
		if result != nil {
			fmt.Printf("%s\n\n", prettyPrint(result))
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}
