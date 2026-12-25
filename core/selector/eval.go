package selector

import (
	"slices"
	"strings"

	"anysub/core/model"
)

// Expr is a compiled selection expression.
type Expr interface {
	Match(node *model.Node) bool
}

type orExpr []Expr

func (e orExpr) Match(node *model.Node) bool {
	for _, term := range e {
		if term.Match(node) {
			return true
		}
	}
	return false
}

type andExpr []Expr

func (e andExpr) Match(node *model.Node) bool {
	for _, term := range e {
		if !term.Match(node) {
			return false
		}
	}
	return true
}

type notExpr struct{ expr Expr }

func (e notExpr) Match(node *model.Node) bool {
	return !e.expr.Match(node)
}

// condExpr tests one property against a list of values.
type condExpr struct {
	property *property
	op       operator
	values   []string // prepared by property.prepare
}

// Match reports for "=" and "~" whether any value fits, and for "!=" and "!~"
// whether none does.
func (e condExpr) Match(node *model.Node) bool {
	found := false
	if actual, ok := e.property.get(node); ok {
		if e.property.ignoreCase {
			actual = strings.ToLower(actual)
		}
		if e.op == opGlob || e.op == opNotGlob {
			found = slices.ContainsFunc(e.values, func(pattern string) bool {
				return matchGlob(pattern, actual)
			})
		} else {
			found = slices.Contains(e.values, actual)
		}
	}
	return found != (e.op == opNotEqual || e.op == opNotGlob)
}
