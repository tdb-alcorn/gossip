package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType represents the type of a lexical token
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

// Lexer tokenizes the input
type Lexer struct {
	input  string
	pos    int
	line   int
	column int
	tokens []Token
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
			// Single / character - treat as identifier
			return Token{Type: TokenIdentifier, Value: "/", Line: startLine, Column: startColumn}, nil
		}
	default:
		if unicode.IsDigit(rune(ch)) {
			return l.readNumber(ch, startLine, startColumn)
		} else if unicode.IsLetter(rune(ch)) || ch == '_' || ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '=' || ch == '<' || ch == '>' || ch == '?' {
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
		if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' || ch == '-' || ch == '+' || ch == '*' || ch == '/' || ch == '=' || ch == '<' || ch == '>' || ch == '?' {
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
