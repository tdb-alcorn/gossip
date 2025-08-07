package parser

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Token types
type TokenType int

const (
	TokenEOF          TokenType = iota
	TokenLeftBracket            // [
	TokenRightBracket           // ]
	TokenQuote                  // :
	TokenTrue
	TokenFalse
	TokenNil
	TokenIdentifier
	TokenString
	TokenNumber
	TokenComment      // //
	TokenCommentStart // /*
	TokenCommentEnd   // */
	TokenDot          // .
	TokenLeftBrace    // {
	TokenRightBrace   // }
	TokenComma        // ,
)

// Token represents a lexical token
type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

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

// Lexer tokenizes the input
type Lexer struct {
	input  string
	pos    int
	line   int
	column int
	tokens []Token
}

// Parser parses tokens into an AST
type Parser struct {
	tokens []Token
	pos    int
}

// NewLexer creates a new lexer
func NewLexer(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// Tokenize converts input string to tokens
func (l *Lexer) Tokenize() ([]Token, error) {
	for l.pos < len(l.input) {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			break
		}

		token, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		l.tokens = append(l.tokens, token)
	}

	l.tokens = append(l.tokens, Token{Type: TokenEOF, Line: l.line, Column: l.column})
	return l.tokens, nil
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.pos++
	}
}

func (l *Lexer) nextToken() (Token, error) {
	startLine := l.line
	startColumn := l.column

	ch := l.input[l.pos]
	l.pos++
	l.column++

	switch ch {
	case '[':
		return Token{Type: TokenLeftBracket, Value: "[", Line: startLine, Column: startColumn}, nil
	case ']':
		return Token{Type: TokenRightBracket, Value: "]", Line: startLine, Column: startColumn}, nil
	case '{':
		return Token{Type: TokenLeftBrace, Value: "{", Line: startLine, Column: startColumn}, nil
	case '}':
		return Token{Type: TokenRightBrace, Value: "}", Line: startLine, Column: startColumn}, nil
	case ',':
		return Token{Type: TokenComma, Value: ",", Line: startLine, Column: startColumn}, nil
	case '.':
		return Token{Type: TokenDot, Value: ".", Line: startLine, Column: startColumn}, nil
	case ':':
		return Token{Type: TokenQuote, Value: ":", Line: startLine, Column: startColumn}, nil
	case '"':
		return l.readString(startLine, startColumn)
	case '/':
		if l.pos < len(l.input) && l.input[l.pos] == '/' {
			l.pos++
			l.column++
			return l.readSingleLineComment(startLine, startColumn)
		} else if l.pos < len(l.input) && l.input[l.pos] == '*' {
			l.pos++
			l.column++
			return l.readMultiLineComment(startLine, startColumn)
		} else {
			return Token{}, fmt.Errorf("unexpected character '/' at line %d, column %d", startLine, startColumn)
		}
	default:
		if unicode.IsDigit(rune(ch)) {
			return l.readNumber(ch, startLine, startColumn)
		} else if unicode.IsLetter(rune(ch)) || ch == '_' {
			return l.readIdentifier(ch, startLine, startColumn)
		} else {
			return Token{}, fmt.Errorf("unexpected character '%c' at line %d, column %d", ch, startLine, startColumn)
		}
	}
}

func (l *Lexer) readString(startLine, startColumn int) (Token, error) {
	var value strings.Builder
	value.WriteRune('"')

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '"' {
			value.WriteRune('"')
			l.pos++
			l.column++
			return Token{Type: TokenString, Value: value.String(), Line: startLine, Column: startColumn}, nil
		} else if ch == '\\' && l.pos+1 < len(l.input) {
			// Handle escape sequences
			value.WriteRune('\\')
			l.pos++
			l.column++
			value.WriteByte(l.input[l.pos])
			l.pos++
			l.column++
		} else {
			value.WriteByte(ch)
			l.pos++
			l.column++
		}
	}

	return Token{}, fmt.Errorf("unterminated string at line %d, column %d", startLine, startColumn)
}

func (l *Lexer) readNumber(firstChar byte, startLine, startColumn int) (Token, error) {
	var value strings.Builder
	value.WriteByte(firstChar)

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsDigit(rune(ch)) || ch == '.' {
			value.WriteByte(ch)
			l.pos++
			l.column++
		} else {
			break
		}
	}

	return Token{Type: TokenNumber, Value: value.String(), Line: startLine, Column: startColumn}, nil
}

func (l *Lexer) readIdentifier(firstChar byte, startLine, startColumn int) (Token, error) {
	var value strings.Builder
	value.WriteByte(firstChar)

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' || ch == '-' {
			value.WriteByte(ch)
			l.pos++
			l.column++
		} else {
			break
		}
	}

	ident := value.String()

	// Check for keywords
	switch ident {
	case "true":
		return Token{Type: TokenTrue, Value: "true", Line: startLine, Column: startColumn}, nil
	case "false":
		return Token{Type: TokenFalse, Value: "false", Line: startLine, Column: startColumn}, nil
	case "nil":
		return Token{Type: TokenNil, Value: "nil", Line: startLine, Column: startColumn}, nil
	default:
		// Check if the next character is a colon (for quoted symbols)
		if l.pos < len(l.input) && l.input[l.pos] == ':' {
			value.WriteByte(':')
			l.pos++
			l.column++
			ident = value.String()
		}
		return Token{Type: TokenIdentifier, Value: ident, Line: startLine, Column: startColumn}, nil
	}
}

func (l *Lexer) readSingleLineComment(startLine, startColumn int) (Token, error) {
	var value strings.Builder
	value.WriteString("//")

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '\n' {
			break
		}
		value.WriteByte(ch)
		l.pos++
		l.column++
	}

	return Token{Type: TokenComment, Value: value.String(), Line: startLine, Column: startColumn}, nil
}

func (l *Lexer) readMultiLineComment(startLine, startColumn int) (Token, error) {
	var value strings.Builder
	value.WriteString("/*")

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		value.WriteByte(ch)
		l.pos++

		if ch == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}

		if ch == '*' && l.pos < len(l.input) && l.input[l.pos] == '/' {
			value.WriteByte('/')
			l.pos++
			l.column++
			return Token{Type: TokenComment, Value: value.String(), Line: startLine, Column: startColumn}, nil
		}
	}

	return Token{}, fmt.Errorf("unterminated comment at line %d, column %d", startLine, startColumn)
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

	// Parse key-value pairs
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type != TokenRightBrace {
		if p.tokens[p.pos].Type != TokenIdentifier {
			return nil, fmt.Errorf("expected identifier in object literal at line %d, column %d",
				p.tokens[p.pos].Line, p.tokens[p.pos].Column)
		}

		key := p.tokens[p.pos]
		p.pos++

		// Add the key with quote (but don't double the colon)
		keyValue := key.Value
		if !strings.HasSuffix(keyValue, ":") {
			keyValue = keyValue + ":"
		}
		result = append(result, Token{Type: TokenIdentifier, Value: keyValue, Line: key.Line, Column: key.Column})

		// Skip colon if present
		if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenQuote {
			p.pos++
		}

		// Add the value
		if p.pos >= len(p.tokens) {
			return nil, fmt.Errorf("unexpected end of input in object literal")
		}
		result = append(result, p.tokens[p.pos])
		p.pos++

		// Skip comma if present
		if p.pos < len(p.tokens) && p.tokens[p.pos].Type == TokenComma {
			p.pos++
		}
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
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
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
