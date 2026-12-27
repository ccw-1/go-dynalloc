package dynalloc

import (
	"fmt"
	"strings"
)

// ParseError reports a syntax or value error in a TSO style command.
type ParseError struct {
	Pos int    // byte offset in the input string
	Msg string // description of the error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("dynalloc: parse error at offset %d: %s", e.Pos, e.Msg)
}

type elemKind int

const (
	elemBare elemKind = iota
	elemQuoted
	elemGroup
)

type elem struct {
	kind   elemKind
	text   string  // bare or quoted content
	fields []field // nested group
}

type field []elem

type operandValue struct {
	fields []field
	pos    int
}

type operand struct {
	kw  string
	val *operandValue
	pos int
}

type tsoScanner struct {
	src string
	pos int
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

func (s *tsoScanner) skipSpaceAndComments() {
	for s.pos < len(s.src) {
		c := s.src[s.pos]
		if isSpace(c) {
			s.pos++
			continue
		}
		if c == '/' && s.pos+1 < len(s.src) && s.src[s.pos+1] == '*' {
			end := strings.Index(s.src[s.pos+2:], "*/")
			if end < 0 {
				s.pos = len(s.src)
			} else {
				s.pos += 2 + end + 2
			}
			continue
		}
		break
	}
}

func (s *tsoScanner) skipBlanksAndComments() {
	for s.pos < len(s.src) {
		c := s.src[s.pos]
		if isSpace(c) {
			s.pos++
			continue
		}
		if c == '/' && s.pos+1 < len(s.src) && s.src[s.pos+1] == '*' {
			end := strings.Index(s.src[s.pos+2:], "*/")
			if end < 0 {
				s.pos = len(s.src)
			} else {
				s.pos += 2 + end + 2
			}
			continue
		}
		break
	}
}

func (s *tsoScanner) errf(pos int, format string, args ...any) error {
	return &ParseError{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

func isWordChar(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func isBareDelim(c byte) bool {
	return isSpace(c) || c == ',' || c == '(' || c == ')' || c == '\''
}

func (s *tsoScanner) parseQuoted() (string, error) {
	start := s.pos
	s.pos++ // opening quote
	var b strings.Builder
	for {
		if s.pos >= len(s.src) {
			return "", s.errf(start, "unterminated apostrophe")
		}
		c := s.src[s.pos]
		if c == '\'' {
			if s.pos+1 < len(s.src) && s.src[s.pos+1] == '\'' {
				b.WriteByte('\'')
				s.pos += 2
				continue
			}
			s.pos++
			return b.String(), nil
		}
		b.WriteByte(c)
		s.pos++
	}
}

// parseGroup parses a parenthesized value into comma-separated fields.
func (s *tsoScanner) parseGroup() ([]field, error) {
	start := s.pos
	if s.pos >= len(s.src) || s.src[s.pos] != '(' {
		return nil, s.errf(s.pos, "expected '('")
	}
	s.pos++
	var fields []field
	var cur field
	for {
		s.skipBlanksAndComments()
		if s.pos >= len(s.src) {
			return nil, s.errf(start, "unterminated parenthesized value")
		}
		c := s.src[s.pos]
		if c == ')' {
			fields = append(fields, cur)
			s.pos++
			return fields, nil
		}
		if c == ',' {
			fields = append(fields, cur)
			cur = nil
			s.pos++
			continue
		}
		var e elem
		switch {
		case c == '\'':
			q, err := s.parseQuoted()
			if err != nil {
				return nil, err
			}
			e = elem{kind: elemQuoted, text: q}
		case c == '(':
			inner, err := s.parseGroup()
			if err != nil {
				return nil, err
			}
			e = elem{kind: elemGroup, fields: inner}
		default:
			st := s.pos
			for s.pos < len(s.src) && !isBareDelim(s.src[s.pos]) {
				if s.src[s.pos] == '/' && s.pos+1 < len(s.src) && s.src[s.pos+1] == '*' {
					break
				}
				s.pos++
			}
			if s.pos == st {
				return nil, s.errf(s.pos, "unexpected character %q", c)
			}
			e = elem{kind: elemBare, text: s.src[st:s.pos]}
		}
		cur = append(cur, e)
	}
}

func scanOperands(src string) (cmd string, ops []operand, err error) {
	s := &tsoScanner{src: src}
	s.skipSpaceAndComments()
	st := s.pos
	for s.pos < len(s.src) && isWordChar(s.src[s.pos]) {
		s.pos++
	}
	cmd = strings.ToUpper(src[st:s.pos])
	if cmd == "" {
		return "", nil, s.errf(st, "missing command name, expected ALLOCATE or FREE")
	}
	for {
		s.skipBlanksAndComments()
		if s.pos >= len(s.src) {
			break
		}
		opPos := s.pos
		if s.src[s.pos] == ',' {
			s.pos++
			continue
		}
		st = s.pos
		if !isLetter(s.src[s.pos]) {
			return "", nil, s.errf(s.pos, "expected keyword, found %q", s.src[s.pos])
		}
		for s.pos < len(s.src) && isWordChar(s.src[s.pos]) {
			s.pos++
		}
		kw := strings.ToUpper(src[st:s.pos])
		// Optional whitespace between keyword and its parenthesized value.
		save := s.pos
		s.skipBlanksAndComments()
		var val *operandValue
		if s.pos < len(s.src) && s.src[s.pos] == '(' {
			fields, perr := s.parseGroup()
			if perr != nil {
				return "", nil, perr
			}
			val = &operandValue{fields: fields, pos: st}
		} else {
			s.pos = save
		}
		ops = append(ops, operand{kw: kw, val: val, pos: opPos})
	}
	return cmd, ops, nil
}

func isLetter(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
