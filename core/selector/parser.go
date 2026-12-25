package selector

import "slices"

type operator int

const (
	opEqual operator = iota
	opNotEqual
	opGlob
	opNotGlob
)

// operators maps the token of an operator to the operator.
var operators = map[tokenKind]operator{
	tokenEqual:    opEqual,
	tokenNotEqual: opNotEqual,
	tokenGlob:     opGlob,
	tokenNotGlob:  opNotGlob,
}

type parser struct {
	lexer *lexer
	tok   token // the current token, read without expecting a value
}

// Compile parses a selection expression.
func Compile(expression string) (Expr, error) {
	p := &parser{lexer: newLexer(expression)}
	if err := p.advance(); err != nil {
		return nil, err
	}
	expr, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.tok.kind != tokenEnd {
		return nil, errorAt(p.tok.pos, "expected '&', '|' or the end of the expression")
	}
	return expr, nil
}

func (p *parser) advance() error {
	var err error
	p.tok, err = p.lexer.read()
	return err
}

func (p *parser) or() (Expr, error) {
	expr, err := p.and()
	if err != nil {
		return nil, err
	}
	terms := orExpr{expr}
	for p.tok.kind == tokenOr {
		if err := p.advance(); err != nil {
			return nil, err
		}
		if expr, err = p.and(); err != nil {
			return nil, err
		}
		terms = append(terms, expr)
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return terms, nil
}

func (p *parser) and() (Expr, error) {
	expr, err := p.unary()
	if err != nil {
		return nil, err
	}
	terms := andExpr{expr}
	for p.tok.kind == tokenAnd {
		if err := p.advance(); err != nil {
			return nil, err
		}
		if expr, err = p.unary(); err != nil {
			return nil, err
		}
		terms = append(terms, expr)
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return terms, nil
}

func (p *parser) unary() (Expr, error) {
	switch p.tok.kind {
	case tokenNot:
		if err := p.advance(); err != nil {
			return nil, err
		}
		expr, err := p.unary()
		if err != nil {
			return nil, err
		}
		return notExpr{expr}, nil
	case tokenOpen:
		if err := p.advance(); err != nil {
			return nil, err
		}
		expr, err := p.or()
		if err != nil {
			return nil, err
		}
		if p.tok.kind != tokenClose {
			return nil, errorAt(p.tok.pos, "expected ')'")
		}
		return expr, p.advance()
	case tokenIdent:
		return p.condition()
	default:
		return nil, errorAt(p.tok.pos, "expected a property, '!' or '('")
	}
}

func (p *parser) condition() (Expr, error) {
	name := p.tok
	prop, ok := lookupProperty(name.text)
	if !ok {
		return nil, unknownProperty(name)
	}
	if err := p.advance(); err != nil {
		return nil, err
	}
	op, ok := operators[p.tok.kind]
	if !ok {
		return nil, errorAt(p.tok.pos, "expected '=', '!=', '~' or '!~'")
	}
	if prop.operators != nil && !slices.Contains(prop.operators, op) {
		return nil, errorAt(p.tok.pos, "property %s supports only '=' and '!='", prop.name)
	}
	cond := condExpr{property: prop, op: op}
	for {
		value, err := p.lexer.readValue()
		if err != nil {
			return nil, err
		}
		text, err := prop.prepare(value.text, op)
		if err != nil {
			return nil, errorAt(value.pos, "%v", err)
		}
		cond.values = append(cond.values, text)
		if err := p.advance(); err != nil {
			return nil, err
		}
		if p.tok.kind != tokenComma {
			return cond, nil
		}
	}
}
