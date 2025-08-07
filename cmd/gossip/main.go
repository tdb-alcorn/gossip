package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tdb-alcorn/gossip/lib/eval"
)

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
			fmt.Printf("Error: %v\n", err)
			continue
		}

		// Print the result
		if result != nil {
			fmt.Printf("%v\n", result)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}
