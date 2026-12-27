package dynalloc

import (
	"fmt"
	"strings"
)

type freeTargetKind int

const (
	freeDD freeTargetKind = iota
	freeDS
	freePath
)

type freeTarget struct {
	kind   freeTargetKind
	name   string
	member string
}

type freeParser struct {
	cfg      *config
	over     *Request
	targets  []freeTarget
	all      bool
	attrlist bool
}

func newFreeParser(cfg *config) *freeParser {
	return &freeParser{cfg: cfg, over: &Request{Verb: VerbUnalloc}}
}

func parseFreeCommand(input string, ops []operand, cfg *config) (*Command, error) {
	st := newFreeParser(cfg)
	handlers := freeHandlerMap()
	for _, op := range ops {
		name, err := resolveKeyword(op.kw, freeKeywordSpecs)
		if err != nil {
			return nil, &ParseError{Pos: op.pos, Msg: err.Error()}
		}
		h := handlers[name]
		if h == nil {
			return nil, &ParseError{Pos: op.pos, Msg: fmt.Sprintf("keyword %s is not implemented", name)}
		}
		if err := h(st, op); err != nil {
			return nil, wrapOpErr(op, err)
		}
	}
	return st.finish(input)
}

var freeKeywordSpecs = []kwSpec{
	{name: "ALL"},
	{name: "ATTRLIST"},
	{name: "DATASET", aliases: []string{"DA", "DS", "DSN"}, fullAliases: []string{"DSNAME"}},
	{name: "FILE", aliases: []string{"F", "FI"}, fullAliases: []string{"DDNAME"}},
	{name: "OUTDES"},
	{name: "DEST"},
	{name: "HOLD"}, {name: "NOHOLD"},
	{name: "KEEP"}, {name: "DELETE"}, {name: "CATALOG"}, {name: "UNCATALOG"},
	{name: "SYSOUT"},
	{name: "SPIN"},
	{name: "PATH"},
	{name: "PATHDISP"},
}

type freeHandler func(st *freeParser, op operand) error

func freeHandlerMap() map[string]freeHandler {
	return map[string]freeHandler{
		"ALL":       (*freeParser).opAll,
		"ATTRLIST":  (*freeParser).opAttrlist,
		"DATASET":   (*freeParser).opDataset,
		"FILE":      (*freeParser).opFile,
		"OUTDES":    unsupportedFree("OUTDES"),
		"DEST":      (*freeParser).opDest,
		"HOLD":      freeOverFlag(DUNOVSHQ, DUNOVSNH),
		"NOHOLD":    freeOverFlag(DUNOVSNH, DUNOVSHQ),
		"KEEP":      freeOverDisp(DispKeep),
		"DELETE":    freeOverDisp(DispDelete),
		"CATALOG":   freeOverDisp(DispCatlg),
		"UNCATALOG": freeOverDisp(DispUncatlg),
		"SYSOUT":    (*freeParser).opSysout,
		"SPIN":      (*freeParser).opSpin,
		"PATH":      (*freeParser).opPath,
		"PATHDISP":  (*freeParser).opPathdisp,
	}
}

func unsupportedFree(name string) freeHandler {
	return func(st *freeParser, op operand) error {
		return op.errf("%s is not supported on FREE by this package", name)
	}
}

func freeOverFlag(key, opposite uint16) freeHandler {
	return func(st *freeParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.over.Remove(opposite)
		st.over.Set(TUFlag(key))
		return nil
	}
}

func freeOverDisp(v byte) freeHandler {
	return func(st *freeParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.over.Set(TUByte(DUNOVDSP, v))
		return nil
	}
}

func (st *freeParser) opAll(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.all = true
	return nil
}

func (st *freeParser) opAttrlist(op operand) error {
	if _, err := op.requireValue(); err != nil {
		return err
	}
	st.attrlist = true
	return nil
}

func (st *freeParser) opFile(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "FILE")
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return op.errf("FILE requires at least one ddname")
	}
	for _, s := range ss {
		name, err := validateDDName(s.text)
		if err != nil {
			return op.errf("%v", err)
		}
		st.targets = append(st.targets, freeTarget{kind: freeDD, name: name})
	}
	return nil
}

func (st *freeParser) opDataset(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "DATASET")
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return op.errf("DATASET requires at least one data set name")
	}
	for _, s := range ss {
		ref, err := st.cfg.parseDSName(s)
		if err != nil {
			return err
		}
		st.targets = append(st.targets, freeTarget{kind: freeDS, name: ref.name, member: ref.member})
	}
	return nil
}

func (st *freeParser) opPath(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "PATH")
	if err != nil {
		return err
	}
	if len(s.text) < 2 || len(s.text) > 255 || s.text[0] != '/' {
		return op.errf("PATH %q must start with / and be 2 to 255 characters", s.text)
	}
	st.targets = append(st.targets, freeTarget{kind: freePath, name: s.text})
	return nil
}

func (st *freeParser) opDest(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "DEST")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if txt == "" {
		return op.errf("DEST requires a destination")
	}
	parts := strings.SplitN(txt, ".", 2)
	if len(parts) == 2 {
		if parts[0] == "" || parts[1] == "" || len(parts[0]) > 8 || len(parts[1]) > 8 {
			return op.errf("DEST destination and user id must each be 1 to 8 characters")
		}
		st.over.Set(TUText(DUNOVSUS, parts[0]))
		st.over.Set(TUText(DUNOVUID, parts[1]))
		return nil
	}
	if len(txt) > 8 {
		return op.errf("DEST %q exceeds 8 characters", txt)
	}
	st.over.Remove(DUNOVUID)
	st.over.Set(TUText(DUNOVSUS, txt))
	return nil
}

func (st *freeParser) opSysout(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "SYSOUT")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if len(txt) != 1 {
		return op.errf("SYSOUT class must be a single character")
	}
	st.over.Set(TUText(DUNOVCLS, txt))
	return nil
}

func (st *freeParser) opSpin(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "SPIN")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"UNALLOC", "NO"}, "SPIN")
	if err != nil {
		return err
	}
	b := SpinNo
	if c == "UNALLOC" {
		b = SpinUnalloc
	}
	st.over.Set(TUByte(DUNSPIN, b))
	return nil
}

func (st *freeParser) opPathdisp(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "PATHDISP")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"KEEP", "DELETE"}, "PATHDISP")
	if err != nil {
		return err
	}
	b := DispKeep
	if c == "DELETE" {
		b = DispDelete
	}
	st.over.Set(TUByte(DUNOVPDS, b))
	return nil
}

func (st *freeParser) finish(input string) (*Command, error) {
	if st.attrlist {
		return nil, &ParseError{Pos: 0, Msg: "ATTRLIST is a TSO command attribute list; it cannot be freed through SVC 99"}
	}
	if st.all {
		if len(st.targets) > 0 {
			return nil, &ParseError{Pos: 0, Msg: "ALL cannot be combined with FILE, DATASET, or PATH"}
		}
		return &Command{
			Input: input,
			Verb:  VerbUnalloc,
			plan:  &execPlan{kind: planFreeAll},
		}, nil
	}
	if len(st.targets) == 0 {
		return nil, &ParseError{Pos: 0, Msg: "FREE requires FILE, DATASET, PATH, or ALL"}
	}
	reqs := make([]*Request, 0, len(st.targets))
	for _, t := range st.targets {
		req := cloneRequestTUs(st.over)
		req.Verb = VerbUnalloc
		switch t.kind {
		case freeDD:
			req.Set(TUText(DUNDDNAM, t.name))
		case freeDS:
			req.Set(TUText(DUNDSNAM, t.name))
			if t.member != "" {
				req.Set(TUText(DUNMEMBR, t.member))
			}
		case freePath:
			req.Set(TUText(DUNPATH, t.name))
		}
		// TSO FREE actually deallocates resources that carry the permanently
		// allocated attribute (including JCL and previous TSO allocations).
		req.Set(TUFlag(DUNUNALC))
		sortRequest(req)
		reqs = append(reqs, req)
	}
	cmd := &Command{
		Input:    input,
		Verb:     VerbUnalloc,
		Requests: reqs,
		plan: &execPlan{
			kind:     planFreeList,
			freeList: reqs,
		},
	}
	return cmd, nil
}
