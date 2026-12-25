package pipeline

import (
	"errors"
	"fmt"

	"anysub/core/model"
	"anysub/core/selector"
)

// Scenario is a validated scenario with compiled expressions.
type Scenario struct {
	target   model.Target
	selects  []selector.Expr
	excludes []selector.Expr
	steps    []step
	use      string // selected tag; empty = not set
}

// step is one rule. Exactly one action is set.
type step struct {
	number   int           // 1-based position in the scenario
	where    selector.Expr // nil = all nodes
	override *model.Override
	urltest  *model.URLTestStep
	detour   *model.DetourStep
}

// Compile validates a scenario and compiles all its expressions.
func Compile(s model.Scenario) (*Scenario, error) {
	switch s.Target {
	case model.TargetSingBox, model.TargetXray, model.TargetLinks:
	default:
		return nil, fmt.Errorf("unknown target %q", s.Target)
	}
	c := &Scenario{target: s.Target}
	if s.Use != nil {
		c.use = s.Use.Tag
	}
	var err error
	if c.selects, err = compileList("select", s.Select); err != nil {
		return nil, err
	}
	if c.excludes, err = compileList("exclude", s.Exclude); err != nil {
		return nil, err
	}
	for i, raw := range s.Steps {
		compiled, err := compileStep(raw)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", i+1, err)
		}
		compiled.number = i + 1
		c.steps = append(c.steps, compiled)
	}
	return c, nil
}

func compileList(name string, expressions []string) ([]selector.Expr, error) {
	var list []selector.Expr
	for i, expression := range expressions {
		expr, err := selector.Compile(expression)
		if err != nil {
			return nil, fmt.Errorf("%s %d: %w", name, i+1, err)
		}
		list = append(list, expr)
	}
	return list, nil
}

func compileStep(s model.Step) (step, error) {
	c := step{override: s.Override, urltest: s.URLTest, detour: s.Detour}
	actions := 0
	for _, set := range []bool{s.Override != nil, s.URLTest != nil, s.Detour != nil} {
		if set {
			actions++
		}
	}
	if actions != 1 {
		return c, errors.New("exactly one of override, urltest and detour is required")
	}
	if s.Override != nil {
		if err := validateOverride(s.Override); err != nil {
			return c, err
		}
	}
	if s.Detour != nil && s.Detour.Via == "" {
		return c, errors.New("detour.via is empty")
	}
	if s.Where != "" {
		expr, err := selector.Compile(s.Where)
		if err != nil {
			return c, fmt.Errorf("where: %w", err)
		}
		c.where = expr
	}
	return c, nil
}

// validateOverride never puts a value into an error: it may be a secret.
func validateOverride(o *model.Override) error {
	keys := 0
	for _, set := range []bool{
		o.VLESSUUID != nil, o.SSPass != nil, o.TLSSNI != nil,
		o.TLSInsecure != nil, o.TLSVerifyNameFromSNI != nil, o.ResolveDNS != nil,
	} {
		if set {
			keys++
		}
	}
	switch {
	case keys != 1:
		return errors.New("override needs exactly one key")
	case o.VLESSUUID != nil && *o.VLESSUUID == "":
		return errors.New("vless-uuid is empty")
	case o.SSPass != nil && *o.SSPass == "":
		return errors.New("ss-pass is empty")
	case o.TLSSNI != nil && *o.TLSSNI == "":
		return errors.New("tls-sni is empty")
	case o.TLSVerifyNameFromSNI != nil && !*o.TLSVerifyNameFromSNI:
		return errors.New("tls-verify-name-from-sni accepts only true")
	case o.ResolveDNS != nil && !*o.ResolveDNS:
		return errors.New("resolve-dns accepts only true")
	}
	return nil
}
