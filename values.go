package dynalloc

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type kwSpec struct {
	name        string
	aliases     []string // exact short aliases only
	fullAliases []string // full alternate names, also eligible for prefix match
}

func resolveKeyword(tok string, specs []kwSpec) (string, error) {
	for _, sp := range specs {
		if tok == sp.name {
			return sp.name, nil
		}
		for _, a := range sp.aliases {
			if tok == a {
				return sp.name, nil
			}
		}
		for _, a := range sp.fullAliases {
			if tok == a {
				return sp.name, nil
			}
		}
	}
	cand := map[string]bool{}
	for _, sp := range specs {
		match := strings.HasPrefix(sp.name, tok)
		for _, a := range sp.fullAliases {
			if strings.HasPrefix(a, tok) {
				match = true
			}
		}
		if match {
			cand[sp.name] = true
		}
	}
	if len(cand) == 1 {
		for k := range cand {
			return k, nil
		}
	}
	if len(cand) > 1 {
		list := make([]string, 0, len(cand))
		for k := range cand {
			list = append(list, k)
		}
		sort.Strings(list)
		return "", fmt.Errorf("ambiguous keyword %q: could be %s", tok, strings.Join(list, ", "))
	}
	return "", fmt.Errorf("unknown keyword %q", tok)
}

type scalar struct {
	text   string
	quoted bool
}

func (o operand) errf(format string, args ...any) error {
	return &ParseError{Pos: o.pos, Msg: fmt.Sprintf(format, args...)}
}

func (o operand) requireValue() (*operandValue, error) {
	if o.val == nil {
		return nil, o.errf("%s requires a value in parentheses", o.kw)
	}
	return o.val, nil
}

func (o operand) requireFlag() error {
	if o.val != nil {
		return o.errf("%s does not take a value", o.kw)
	}
	return nil
}

func scalarOfElem(e elem, name string) (scalar, error) {
	if e.kind == elemGroup {
		return scalar{}, fmt.Errorf("%s does not accept a nested list here", name)
	}
	return scalar{text: e.text, quoted: e.kind == elemQuoted}, nil
}

// flattenScalars returns every element of every comma field in order.
func flattenScalars(v *operandValue, name string) ([]scalar, error) {
	var out []scalar
	for _, f := range v.fields {
		for _, e := range f {
			s, err := scalarOfElem(e, name)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		}
	}
	return out, nil
}

func singleScalar(v *operandValue, name string) (scalar, error) {
	ss, err := flattenScalars(v, name)
	if err != nil {
		return scalar{}, err
	}
	if len(ss) != 1 {
		return scalar{}, fmt.Errorf("%s requires exactly one value, got %d", name, len(ss))
	}
	return ss[0], nil
}

// positionalFields returns the comma-separated fields. An empty field is
// returned as one scalar with empty text.
func positionalFields(v *operandValue, name string) ([]scalar, error) {
	out := make([]scalar, 0, len(v.fields))
	for _, f := range v.fields {
		if len(f) == 0 {
			out = append(out, scalar{})
			continue
		}
		if len(f) > 1 {
			// Allow space-separated subvalues inside a positional field only
			// by joining them? No: report an error for clarity.
			for _, e := range f {
				if e.kind == elemGroup {
					return nil, fmt.Errorf("%s does not accept a nested list inside a subfield", name)
				}
			}
			// Treat space-separated values like comma-separated positions.
			for _, e := range f {
				out = append(out, scalar{text: e.text, quoted: e.kind == elemQuoted})
			}
			continue
		}
		e := f[0]
		if e.kind == elemGroup {
			return nil, fmt.Errorf("%s does not accept a nested list inside a subfield", name)
		}
		out = append(out, scalar{text: e.text, quoted: e.kind == elemQuoted})
	}
	return out, nil
}

// matchChoice resolves a keyword-like choice by exact match or unique prefix.
func matchChoice(tok string, choices []string, what string) (string, error) {
	t := strings.ToUpper(tok)
	for _, c := range choices {
		if t == c {
			return c, nil
		}
	}
	var cand []string
	for _, c := range choices {
		if strings.HasPrefix(c, t) {
			cand = append(cand, c)
		}
	}
	if len(cand) == 1 {
		return cand[0], nil
	}
	if len(cand) > 1 {
		sort.Strings(cand)
		return "", fmt.Errorf("ambiguous %s %q: could be %s", what, tok, strings.Join(cand, ", "))
	}
	return "", fmt.Errorf("invalid %s %q", what, tok)
}

func parseUint(s string, max uint64, what string) (uint64, error) {
	if s == "" {
		return 0, fmt.Errorf("%s: empty number", what)
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid decimal number %q", what, s)
	}
	if v > max {
		return 0, fmt.Errorf("%s: %d exceeds maximum %d", what, v, max)
	}
	return v, nil
}

func parseScaled(s string, what string) (val uint64, suffix byte, err error) {
	if s == "" {
		return 0, 0, fmt.Errorf("%s: empty value", what)
	}
	suffix = strings.ToUpper(s[len(s)-1:])[0]
	num := s
	if suffix == 'K' || suffix == 'M' || suffix == 'G' {
		num = s[:len(s)-1]
	} else {
		suffix = 0
	}
	v, err := strconv.ParseUint(num, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("%s: invalid number %q", what, s)
	}
	return v, suffix, nil
}

func upper(s string) string { return strings.ToUpper(s) }

func upperScalar(s scalar) string { return strings.ToUpper(s.text) }
