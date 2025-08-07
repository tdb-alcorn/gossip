package parser

import (
	"fmt"
	"strconv"

	"github.com/tdb-alcorn/gossip/lib/lexer"
)

// Re-export lexer types for convenience
type Token = lexer.Token
type TokenType = lexer.TokenType

// Re-export lexer constants
const (
	TokenEOF          = lexer.TokenEOF
	TokenLeftBracket  = lexer.TokenLeftBracket
	TokenRightBracket = lexer.TokenRightBracket
	TokenQuote        = lexer.TokenQuote
	TokenTrue         = lexer.TokenTrue
	TokenFalse        = lexer.TokenFalse
	TokenNil          = lexer.TokenNil
	TokenIdentifier   = lexer.TokenIdentifier
	TokenString       = lexer.TokenString
	TokenNumber       = lexer.TokenNumber
	TokenComment      = lexer.TokenComment
	TokenCommentStart = lexer.TokenCommentStart
	TokenCommentEnd   = lexer.TokenCommentEnd
	TokenDot          = lexer.TokenDot
	TokenLeftBrace    = lexer.TokenLeftBrace
	TokenRightBrace   = lexer.TokenRightBrace
	TokenComma        = lexer.TokenComma
)

// AST Node types
type NodeType int

const (
	NodeList NodeType = iota
	NodeSymbol
	NodeString
	NodeNumber
	NodeBoolean
	NodeNil
	NodeObjectLiteral
	NodeFieldAccess
)

// Node represents an AST node
type Node struct {
	Type     NodeType
	Value    interface{}
	Children []*Node
	Line     int
	Column   int
}

// Parser parses tokens into an AST
type Parser struct {
	tokens []Token
	pos    int
}

// PreParser handles desugaring of object literals and field access
type PreParser struct {
	tokens []Token
	pos    int
}

func NewPreParser(tokens []Token) *PreParser {
	return &PreParser{tokens: tokens}
}

// Desugar transforms object literals and field access into standard lisp forms
func (p *PreParser) Desugar() ([]Token, error) {
	var result []Token

	for p.pos < len(p.tokens) {
		if p.tokens[p.pos].Type == TokenLeftBrace {
			// Handle object literal {foo: 123, bar: "abc"} -> [new foo: 123 bar: "abc"]
			transformed, err := p.desugarObjectLiteral()
			if err != nil {
				return nil, err
			}
			result = append(result, transformed...)
		} else if p.pos+2 < len(p.tokens) &&
			p.tokens[p.pos].Type == TokenIdentifier &&
			p.tokens[p.pos+1].Type == TokenDot &&
			p.tokens[p.pos+2].Type == TokenIdentifier {
			// Handle field access obj.foo -> [get obj foo:]
			transformed, err := p.desugarFieldAccess()
			if err != nil {
				return nil, err
			}
			result = append(result, transformed...)
		} else if p.pos+1 < len(p.tokens) &&
			p.tokens[p.pos].Type == TokenLeftBracket &&
			p.tokens[p.pos+1].Type == TokenLeftBracket {
			// Handle list literal [[ -> [quote [ (but not in special forms)
			// Check if we're in a let binding or other special form
			if p.pos > 0 && p.tokens[p.pos-1].Type == TokenIdentifier {
				prevToken := p.tokens[p.pos-1].Value
				if prevToken == "let" || prevToken == "define" || prevToken == "if" {
					// Don't desugar in special forms
					result = append(result, p.tokens[p.pos])
					p.pos++
					continue
				}
			}

			transformed, err := p.desugarListLiteral()
			if err != nil {
				return nil, err
			}
			result = append(result, transformed...)
		} else {
			result = append(result, p.tokens[p.pos])
			p.pos++
		}
	}

	return result, nil
}

func (p *PreParser) desugarObjectLiteral() ([]Token, error) {
	// Skip the opening brace
	p.pos++

	// Start with [new
	result := []Token{
		{Type: TokenLeftBracket, Value: "[", Line: p.tokens[p.pos-1].Line, Column: p.tokens[p.pos-1].Column},
		{Type: TokenIdentifier, Value: "new", Line: p.tokens[p.pos-1].Line, Column: p.tokens[p.pos-1].Column},
	}

	// Parse the first key-value pair
	if p.pos >= len(p.tokens) || p.tokens[p.pos].Type != TokenIdentifier {
		return nil, fmt.Errorf("expected identifier in object literal at line %d, column %d",
			p.tokens[p.pos].Line, p.tokens[p.pos].Column)
	}

	key := p.tokens[p.pos]
	p.pos++

	// Add the key with colon
	keyValue := key.Value + ":"
	result = append(result, Token{Type: TokenIdentifier, Value: keyValue, Line: key.Line, Column: key.Column})

	// Skip colon if present
	if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenQuote {
		p.pos++
	}

	// Add all remaining tokens until the closing brace as the value
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenRightBrace {
		result = append(result, p.tokens[p.pos])
		p.pos++
	}

	if p.pos >= len(p.tokens) || p.tokens[p.pos].Type != TokenRightBrace {
		return nil, fmt.Errorf("expected '}' in object literal")
	}

	// Add closing bracket
	result = append(result, Token{Type: TokenRightBracket, Value: "]", Line: p.tokens[p.pos].Line, Column: p.tokens[p.pos].Column})
	p.pos++

	return result, nil
}

func (p *PreParser) desugarFieldAccess() ([]Token, error) {
	obj := p.tokens[p.pos]
	p.pos++ // skip object
	p.pos++ // skip dot
	field := p.tokens[p.pos]
	p.pos++ // skip field

	// Transform obj.foo -> [get obj foo:]
	result := []Token{
		{Type: TokenLeftBracket, Value: "[", Line: obj.Line, Column: obj.Column},
		{Type: TokenIdentifier, Value: "get", Line: obj.Line, Column: obj.Column},
		obj,
		{Type: TokenIdentifier, Value: field.Value + ":", Line: field.Line, Column: field.Column},
		{Type: TokenRightBracket, Value: "]", Line: field.Line, Column: field.Column},
	}

	return result, nil
}

func (p *PreParser) desugarListLiteral() ([]Token, error) {
	// Skip the first [
	p.pos++

	// Transform [[ -> [quote [
	result := []Token{
		{Type: TokenLeftBracket, Value: "[", Line: p.tokens[p.pos-1].Line, Column: p.tokens[p.pos-1].Column},
		{Type: TokenIdentifier, Value: "quote", Line: p.tokens[p.pos-1].Line, Column: p.tokens[p.pos-1].Column},
	}

	// Don't skip the second [ - let it be processed normally

	return result, nil
}

// NewParser creates a new parser
func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

// Parse converts tokens to an AST
func (p *Parser) Parse() (*Node, error) {
	if len(p.tokens) == 0 {
		return nil, fmt.Errorf("no tokens to parse")
	}

	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	// Skip any remaining comments before checking for unexpected tokens
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenComment {
		p.pos++
	}

	if p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenEOF {
		return nil, fmt.Errorf("unexpected token at end: %v", p.tokens[p.pos])
	}

	return node, nil
}

func (p *Parser) parseExpression() (*Node, error) {
	if p.pos >= len(p.tokens) {
		return nil, fmt.Errorf("unexpected end of input")
	}

	token := p.tokens[p.pos]

	switch token.Type {
	case TokenLeftBracket:
		return p.parseList()
	case TokenString:
		p.pos++
		return &Node{Type: NodeString, Value: token.Value, Line: token.Line, Column: token.Column}, nil
	case TokenNumber:
		p.pos++
		return p.parseNumber(token)
	case TokenTrue:
		p.pos++
		return &Node{Type: NodeBoolean, Value: true, Line: token.Line, Column: token.Column}, nil
	case TokenFalse:
		p.pos++
		return &Node{Type: NodeBoolean, Value: false, Line: token.Line, Column: token.Column}, nil
	case TokenNil:
		p.pos++
		return &Node{Type: NodeNil, Value: nil, Line: token.Line, Column: token.Column}, nil
	case TokenIdentifier:
		p.pos++
		return &Node{Type: NodeSymbol, Value: token.Value, Line: token.Line, Column: token.Column}, nil
	case TokenComment:
		p.pos++ // Skip comments
		// If we're at the end of tokens after skipping comment, return nil
		if p.pos >= len(p.tokens) || p.tokens[p.pos].Type == TokenEOF {
			return nil, nil
		}
		// Continue parsing after the comment
		return p.parseExpression()
	default:
		return nil, fmt.Errorf("unexpected token %v at line %d, column %d", token, token.Line, token.Column)
	}
}

func (p *Parser) parseList() (*Node, error) {
	startToken := p.tokens[p.pos]
	p.pos++ // skip [

	var children []*Node

	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenRightBracket {
		if p.tokens[p.pos].Type == TokenComment {
			p.pos++ // Skip comments
			continue
		}

		child, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		children = append(children, child)
	}

	if p.pos >= len(p.tokens) || p.tokens[p.pos].Type != TokenRightBracket {
		return nil, fmt.Errorf("expected ']' at line %d, column %d", startToken.Line, startToken.Column)
	}

	p.pos++ // skip ]

	return &Node{Type: NodeList, Children: children, Line: startToken.Line, Column: startToken.Column}, nil
}

func (p *Parser) parseNumber(token Token) (*Node, error) {
	// Try to parse as integer first
	if i, err := strconv.Atoi(token.Value); err == nil {
		return &Node{Type: NodeNumber, Value: i, Line: token.Line, Column: token.Column}, nil
	}

	// Try to parse as float
	if f, err := strconv.ParseFloat(token.Value, 64); err == nil {
		return &Node{Type: NodeNumber, Value: f, Line: token.Line, Column: token.Column}, nil
	}

	return nil, fmt.Errorf("invalid number format: %s at line %d, column %d", token.Value, token.Line, token.Column)
}

// ParseString parses a string input into an AST
func ParseString(input string) (*Node, error) {
	l := lexer.NewLexer(input)
	tokens, err := l.Tokenize()
	if err != nil {
		return nil, err
	}

	preParser := NewPreParser(tokens)
	desugaredTokens, err := preParser.Desugar()
	if err != nil {
		return nil, err
	}

	parser := NewParser(desugaredTokens)
	return parser.Parse()
}
