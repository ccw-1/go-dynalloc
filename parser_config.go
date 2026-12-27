package dynalloc

import (
	"fmt"
	"strings"
	"sync/atomic"
)

type config struct {
	prefix  string
	nameGen func() string
}

// Option customizes parsing and execution.
type Option func(*config)

// WithPrefix sets the TSO user prefix used for unquoted data set names.
// TSO prefixes unquoted names with the user ID; when prefix is empty (the
// default), unquoted names are used as written, uppercased.
func WithPrefix(prefix string) Option {
	return func(c *config) {
		c.prefix = strings.TrimSuffix(strings.ToUpper(strings.TrimSpace(prefix)), ".")
	}
}

// WithDDNameGenerator replaces the generator for automatically chosen
// DD names (used when FILE/DDNAME is omitted or FILE(*) is given, and for
// temporary DD names in multi-data-set concatenation).
func WithDDNameGenerator(f func() string) Option {
	return func(c *config) { c.nameGen = f }
}

func defaultConfig() *config {
	return &config{nameGen: defaultDDName}
}

var ddCounter atomic.Uint32

func defaultDDName() string {
	n := ddCounter.Add(1)
	return fmt.Sprintf("DYN%05d", n%100000)
}

func validateDDName(name string) (string, error) {
	name = strings.ToUpper(strings.TrimSpace(name))
	if len(name) == 0 || len(name) > 8 {
		return "", fmt.Errorf("ddname %q must be 1 to 8 characters", name)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '@' || c == '#' || c == '$') {
			return "", fmt.Errorf("ddname %q contains invalid character %q", name, c)
		}
	}
	if !(name[0] >= 'A' && name[0] <= 'Z' || name[0] == '@' || name[0] == '#' || name[0] == '$') {
		return "", fmt.Errorf("ddname %q must start with a letter or @, #, $", name)
	}
	return name, nil
}

func (cfg *config) newDDName() (string, error) {
	if cfg.nameGen == nil {
		return validateDDName(defaultDDName())
	}
	return validateDDName(cfg.nameGen())
}

type dsNameRef struct {
	name   string
	quoted bool
	member string
}

// parseDSName splits a trailing (member) suffix, uppercases the name, and
// applies the optional TSO prefix to unquoted names.
func (cfg *config) parseDSName(s scalar) (dsNameRef, error) {
	raw := s.text
	member := ""
	name := raw
	if strings.HasSuffix(name, ")") {
		if i := strings.LastIndexByte(name, '('); i > 0 {
			member = strings.ToUpper(strings.TrimSpace(name[i+1 : len(name)-1]))
			name = name[:i]
		}
	}
	name = strings.ToUpper(strings.TrimSpace(name))
	if name == "" {
		return dsNameRef{}, fmt.Errorf("empty data set name")
	}
	if !s.quoted && cfg.prefix != "" {
		name = cfg.prefix + "." + name
	}
	if len(name) > 44 {
		return dsNameRef{}, fmt.Errorf("data set name %q exceeds 44 characters", name)
	}
	if !s.quoted && !validDSName(name) {
		return dsNameRef{}, fmt.Errorf("invalid data set name %q", name)
	}
	if member != "" && len(member) > 8 {
		// Relative GDG numbers such as +12345 are at most 3-6 chars; a PDS
		// member is at most 8.
		return dsNameRef{}, fmt.Errorf("member name %q exceeds 8 characters", member)
	}
	return dsNameRef{name: name, quoted: s.quoted, member: member}, nil
}

func validDSName(name string) bool {
	if len(name) == 0 || len(name) > 44 {
		return false
	}
	segLen := 0
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '.' {
			if segLen == 0 || i == len(name)-1 || segLen > 8 {
				return false
			}
			segLen = 0
			continue
		}
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '@' || c == '#' || c == '$' || c == '-' || c == '_' || c == '&') {
			return false
		}
		if segLen == 0 && c >= '0' && c <= '9' {
			return false
		}
		segLen++
		if segLen > 8 {
			return false
		}
	}
	return segLen > 0
}

func wrapOpErr(op operand, err error) error {
	if err == nil {
		return nil
	}
	if pe, ok := err.(*ParseError); ok {
		return pe
	}
	return &ParseError{Pos: op.pos, Msg: fmt.Sprintf("%s: %v", op.kw, err)}
}
