package dynalloc

import (
	"errors"
	"fmt"
)

type planKind int

const (
	planSingle planKind = iota
	planAllocConcat
	planFreeList
	planFreeAll
)

type execPlan struct {
	kind      planKind
	primary   *Request
	extras    []*Request
	concat    *Request
	cleanup   []*Request
	reuse     bool
	ddName    string
	reuseFree *Request
	freeList  []*Request
}

// Command is a parsed TSO style ALLOCATE or FREE command.
type Command struct {
	Input    string
	Verb     Verb
	Requests []*Request
	plan     *execPlan
}

// Parse parses a TSO style ALLOCATE/ALLOC/ALC or FREE command.
func Parse(input string, opts ...Option) (*Command, error) {
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	cmdTok, ops, err := scanOperands(input)
	if err != nil {
		return nil, err
	}
	switch {
	case len(cmdTok) >= 3 && len(cmdTok) <= len("ALLOCATE") && hasPrefixFold("ALLOCATE", cmdTok):
		return parseAllocCommand(input, ops, cfg)
	case len(cmdTok) >= 3 && len(cmdTok) <= len("FREE") && hasPrefixFold("FREE", cmdTok):
		return parseFreeCommand(input, ops, cfg)
	default:
		return nil, &ParseError{Pos: 0, Msg: fmt.Sprintf("unknown command %q, expected ALLOCATE or FREE", cmdTok)}
	}
}

func hasPrefixFold(full, prefix string) bool {
	if len(prefix) > len(full) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a, b := full[i], prefix[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// Run executes the parsed command through SVC 99.
func (c *Command) Run() (*Result, error) {
	if c == nil || c.plan == nil {
		return nil, errors.New("dynalloc: nil command")
	}
	return c.plan.run(c)
}

// DD parses and executes one TSO style ALLOCATE or FREE command.
// The returned Result is non-nil when SVC 99 ran; err reports both parse
// failures and nonzero SVC 99 return/error codes.
func DD(command string, opts ...Option) (*Result, error) {
	cmd, err := Parse(command, opts...)
	if err != nil {
		return nil, err
	}
	return cmd.Run()
}
