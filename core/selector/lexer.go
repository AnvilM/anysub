package selector

import (
	"slices"
	"strings"
)

type tokenKind int

const (
	tokenEnd tokenKind = iota
	tokenOr
	tokenAnd
	tokenNot
	tokenOpen
	tokenClose
	tokenComma
	tokenEqual
	tokenNotEqual
	tokenGlob
	tokenNotGlob
	tokenIdent
	tokenValue
	tokenQuoted
)

type token struct {
	kind tokenKind
	text string // identifier or value, without quotes and escapes
	pos  int    // 1-based position in characters
}

// valueStops are the characters that end an unquoted value.
const valueStops = " \t,&|()'\""

// lexer reads tokens on demand. The caller says whether it expects a value,
// because the same characters mean different things inside an unquoted value.
type lexer struct {
	input []rune
	next  int // index of the first unread character
}

func newLexer(expression string) *lexer {
	return &lexer{input: []rune(expression)}
}

func (l *lexer) skipSpaces() {
	for l.next < len(l.input) && (l.input[l.next] == ' ' || l.input[l.next] == '\t') {
		l.next++
	}
}

// accept consumes the next character if it is r.
func (l *lexer) accept(r rune) bool {
	if l.next < len(l.input) && l.input[l.next] == r {
		l.next++
		return true
	}
	return false
}

// read returns the next token of the places where no value is expected.
func (l *lexer) read() (token, error) {
	l.skipSpaces()
	t := token{pos: l.next + 1}
	if l.next == len(l.input) {
		return t, nil
	}
	r := l.input[l.next]
	l.next++
	switch r {
	case '|':
		t.kind = tokenOr
	case '&':
		t.kind = tokenAnd
	case '(':
		t.kind = tokenOpen
	case ')':
		t.kind = tokenClose
	case ',':
		t.kind = tokenComma
	case '=':
		t.kind = tokenEqual
	case '~':
		t.kind = tokenGlob
	case '!':
		switch {
		case l.accept('='):
			t.kind = tokenNotEqual
		case l.accept('~'):
			t.kind = tokenNotGlob
		default:
			t.kind = tokenNot
		}
	default:
		if !isIdentStart(r) {
			return t, errorAt(t.pos, "unexpected character %q", r)
		}
		start := l.next - 1
		for l.next < len(l.input) && isIdentPart(l.input[l.next]) {
			l.next++
		}
		t.kind = tokenIdent
		t.text = string(l.input[start:l.next])
	}
	return t, nil
}

// readValue returns a quoted or unquoted value.
func (l *lexer) readValue() (token, error) {
	l.skipSpaces()
	t := token{kind: tokenValue, pos: l.next + 1}
	if l.next < len(l.input) && (l.input[l.next] == '\'' || l.input[l.next] == '"') {
		return l.readQuoted()
	}
	start := l.next
	for l.next < len(l.input) && !strings.ContainsRune(valueStops, l.input[l.next]) {
		l.next++
	}
	if start == l.next {
		return t, errorAt(t.pos, "missing value")
	}
	t.text = string(l.input[start:l.next])
	return t, nil
}

func (l *lexer) readQuoted() (token, error) {
	t := token{kind: tokenQuoted, pos: l.next + 1}
	quote := l.input[l.next]
	l.next++
	var text []rune
	for l.next < len(l.input) {
		r := l.input[l.next]
		l.next++
		switch r {
		case quote:
			if len(text) == 0 {
				return t, errorAt(t.pos, "empty value")
			}
			t.text = string(text)
			return t, nil
		case '\\':
			if l.next == len(l.input) || !slices.Contains([]rune{'\'', '"', '\\'}, l.input[l.next]) {
				return t, errorAt(l.next, "unsupported escape")
			}
			r = l.input[l.next]
			l.next++
		}
		text = append(text, r)
	}
	return t, errorAt(t.pos, "unterminated quote")
}

func isIdentStart(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}
