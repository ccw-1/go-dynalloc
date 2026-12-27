package dynalloc

import (
	"fmt"
	"strings"
)

type allocParser struct {
	cfg *config
	req *Request

	ddName  string
	ddSet   bool
	ddAuto  bool
	dsRefs  []dsNameRef
	dsKwSet bool // DATASET/DSNAME keyword seen with a real name

	reuse        bool
	spaceSeen    bool
	blksizeBytes uint64
	hasBlksize   bool
	likeOrSpace  bool
	copiesSeen   bool
}

func newAllocParser(cfg *config) *allocParser {
	return &allocParser{cfg: cfg, req: &Request{Verb: VerbAlloc}}
}

type kwHandler func(st *allocParser, op operand) error

func parseAllocCommand(input string, ops []operand, cfg *config) (*Command, error) {
	st := newAllocParser(cfg)
	specs := allocKeywordSpecs
	handlers := allocHandlerMap()
	for _, op := range ops {
		name, err := resolveKeyword(op.kw, specs)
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

var allocKeywordSpecs = []kwSpec{
	{name: "DATASET", aliases: []string{"DA", "DS", "DSN"}, fullAliases: []string{"DSNAME"}},
	{name: "FILE", aliases: []string{"F", "FI"}, fullAliases: []string{"DDNAME"}},
	{name: "DUMMY"},
	{name: "OLD"}, {name: "SHR"}, {name: "MOD"}, {name: "NEW"},
	{name: "SYSOUT"},
	{name: "MAXGENS"},
	{name: "DATACLAS"},
	{name: "MGMTCLAS"},
	{name: "STORCLAS"},
	{name: "VOLUME", aliases: []string{"VOL"}},
	{name: "SPACE", aliases: []string{"SP"}},
	{name: "BLOCK", aliases: []string{"BLK"}},
	{name: "AVBLOCK", aliases: []string{"AVB"}},
	{name: "TRACKS", aliases: []string{"TRK"}},
	{name: "CYLINDERS", aliases: []string{"CYL"}},
	{name: "AVGREC"},
	{name: "BLKSIZE"},
	{name: "DIR", fullAliases: []string{"DIRECTORY"}},
	{name: "ALTFILE"},
	{name: "DEST"},
	{name: "REUSE"},
	{name: "HOLD"}, {name: "NOHOLD"},
	{name: "UNIT", aliases: []string{"UNT"}},
	{name: "UCOUNT"},
	{name: "PARALLEL"},
	{name: "LABEL"},
	{name: "ACCODE"},
	{name: "POSITION"},
	{name: "MAXVOL"},
	{name: "PRIVATE"},
	{name: "VSEQ"},
	{name: "LIKE"},
	{name: "USING"},
	{name: "REFDD"},
	{name: "SECMODEL"},
	{name: "RELEASE", aliases: []string{"RLSE"}},
	{name: "ROUND"},
	{name: "KEEP"}, {name: "DELETE"}, {name: "CATALOG"}, {name: "UNCATALOG"},
	{name: "BUFL"},
	{name: "BUFNO"},
	{name: "LRECL"},
	{name: "NCP"},
	{name: "INPUT"}, {name: "OUTPUT"},
	{name: "EXPDT"},
	{name: "RETPD"},
	{name: "BFALN"},
	{name: "EROPT"},
	{name: "OPTCD"},
	{name: "BFTEK"},
	{name: "DIAGNS"},
	{name: "RECFM"},
	{name: "LIMCT"},
	{name: "BUFOFF"},
	{name: "DSORG"},
	{name: "DEN"},
	{name: "TRTCH"},
	{name: "KEYLEN"},
	{name: "KEYOFF"},
	{name: "RECORG"},
	{name: "PROTECT"},
	{name: "COPIES", aliases: []string{"COPY"}},
	{name: "BURST"}, {name: "NOBURST"},
	{name: "CHARS"},
	{name: "FLASH"},
	{name: "MODIFY"},
	{name: "FCB"},
	{name: "FORMS"},
	{name: "OUTDES"},
	{name: "SPIN"},
	{name: "SEGMENT"},
	{name: "DSNTYPE"},
	{name: "UCS"},
	{name: "WRITER"},
	{name: "PATH"},
	{name: "PATHDISP"},
	{name: "PATHMODE"},
	{name: "PATHOPTS"},
	{name: "FILEDATA"},
	{name: "RLS"},
	{name: "EATTR"},
	{name: "CCSID"},
	{name: "LGSTREAM"},
	{name: "BLKSZLIM"},
	{name: "KEYLABL1"}, {name: "KEYLABL2"},
	{name: "KEYENCD1"}, {name: "KEYENCD2"},
	{name: "FREEVOL"},
	{name: "GDGORDER"},
	{name: "DSKEYLBL"},
	{name: "ROACCESS"},
	{name: "TERM", fullAliases: []string{"TERMINAL"}},
}

func allocHandlerMap() map[string]kwHandler {
	return map[string]kwHandler{
		"DATASET":   (*allocParser).opDataset,
		"FILE":      (*allocParser).opFile,
		"DUMMY":     (*allocParser).opDummy,
		"OLD":       flagStatus(StatusOld),
		"SHR":       flagStatus(StatusShr),
		"MOD":       flagStatus(StatusMod),
		"NEW":       flagStatus(StatusNew),
		"SYSOUT":    (*allocParser).opSysout,
		"MAXGENS":   (*allocParser).opMaxGens,
		"DATACLAS":  textClassOp(DALDACL, "DATACLAS"),
		"MGMTCLAS":  textClassOp(DALMGCL, "MGMTCLAS"),
		"STORCLAS":  textClassOp(DALSTCL, "STORCLAS"),
		"VOLUME":    (*allocParser).opVolume,
		"SPACE":     (*allocParser).opSpace,
		"BLOCK":     (*allocParser).opBlock,
		"AVBLOCK":   (*allocParser).opBlock,
		"TRACKS":    opSpaceKind(DALTRK),
		"CYLINDERS": opSpaceKind(DALCYL),
		"AVGREC":    (*allocParser).opAvgRec,
		"BLKSIZE":   (*allocParser).opBlksize,
		"DIR":       (*allocParser).opDir,
		"ALTFILE":   unsupportedOp("ALTFILE"),
		"DEST":      (*allocParser).opDest,
		"REUSE":     (*allocParser).opReuse,
		"HOLD":      (*allocParser).opHoldYes,
		"NOHOLD":    (*allocParser).opHoldNo,
		"UNIT":      (*allocParser).opUnit,
		"UCOUNT":    (*allocParser).opUCount,
		"PARALLEL":  (*allocParser).opParallel,
		"LABEL":     (*allocParser).opLabel,
		"ACCODE":    (*allocParser).opACCode,
		"POSITION":  (*allocParser).opPosition,
		"MAXVOL":    (*allocParser).opMaxVol,
		"PRIVATE":   (*allocParser).opPrivate,
		"VSEQ":      (*allocParser).opVSeq,
		"LIKE":      (*allocParser).opLike,
		"USING":     unsupportedOp("USING"),
		"REFDD":     (*allocParser).opRefDD,
		"SECMODEL":  (*allocParser).opSecModel,
		"RELEASE":   (*allocParser).opRelease,
		"ROUND":     (*allocParser).opRound,
		"KEEP":      flagDisp(DispKeep),
		"DELETE":    flagDisp(DispDelete),
		"CATALOG":   flagDisp(DispCatlg),
		"UNCATALOG": flagDisp(DispUncatlg),
		"BUFL":      (*allocParser).opBufL,
		"BUFNO":     (*allocParser).opBufNo,
		"LRECL":     (*allocParser).opLRecl,
		"NCP":       (*allocParser).opNCP,
		"INPUT":     flagInOut(InOutInput),
		"OUTPUT":    flagInOut(InOutOutput),
		"EXPDT":     (*allocParser).opExpdt,
		"RETPD":     (*allocParser).opRetpd,
		"BFALN":     (*allocParser).opBfaln,
		"EROPT":     (*allocParser).opEropt,
		"OPTCD":     (*allocParser).opOptcd,
		"BFTEK":     (*allocParser).opBftek,
		"DIAGNS":    (*allocParser).opDiagns,
		"RECFM":     (*allocParser).opRecfm,
		"LIMCT":     (*allocParser).opLimct,
		"BUFOFF":    (*allocParser).opBufoff,
		"DSORG":     (*allocParser).opDsorg,
		"DEN":       (*allocParser).opDen,
		"TRTCH":     (*allocParser).opTrtch,
		"KEYLEN":    (*allocParser).opKeyLen,
		"KEYOFF":    (*allocParser).opKeyOff,
		"RECORG":    (*allocParser).opRecorg,
		"PROTECT":   (*allocParser).opProtect,
		"COPIES":    (*allocParser).opCopies,
		"BURST":     flagByte(DALBURST, BurstYes),
		"NOBURST":   flagByte(DALBURST, BurstNo),
		"CHARS":     (*allocParser).opChars,
		"FLASH":     (*allocParser).opFlash,
		"MODIFY":    (*allocParser).opModify,
		"FCB":       (*allocParser).opFcb,
		"FORMS":     (*allocParser).opForms,
		"OUTDES":    (*allocParser).opOutdes,
		"SPIN":      (*allocParser).opSpin,
		"SEGMENT":   (*allocParser).opSegment,
		"DSNTYPE":   (*allocParser).opDsntype,
		"UCS":       (*allocParser).opUcs,
		"WRITER":    (*allocParser).opWriter,
		"PATH":      (*allocParser).opPath,
		"PATHDISP":  (*allocParser).opPathdisp,
		"PATHMODE":  (*allocParser).opPathmode,
		"PATHOPTS":  (*allocParser).opPathopts,
		"FILEDATA":  (*allocParser).opFiledata,
		"RLS":       (*allocParser).opRLS,
		"EATTR":     (*allocParser).opEattr,
		"CCSID":     (*allocParser).opCcsid,
		"LGSTREAM":  (*allocParser).opLgstream,
		"BLKSZLIM":  (*allocParser).opBlkszlim,
		"KEYLABL1":  textFieldOp(DALKYL1, 64),
		"KEYLABL2":  textFieldOp(DALKYL2, 64),
		"KEYENCD1":  keyEncOp(DALKYC1),
		"KEYENCD2":  keyEncOp(DALKYC2),
		"FREEVOL":   (*allocParser).opFreevol,
		"GDGORDER":  (*allocParser).opGDGOrder,
		"DSKEYLBL":  textFieldOp(DALDKYL, 64),
		"ROACCESS":  (*allocParser).opROAccess,
		"TERM":      (*allocParser).opTerm,
	}
}

func unsupportedOp(name string) kwHandler {
	return func(st *allocParser, op operand) error {
		return op.errf("%s is not supported by this package", name)
	}
}

func flagStatus(v byte) kwHandler {
	return func(st *allocParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.req.Remove(DALSYSOU)
		st.req.Set(TUByte(DALSTATS, v))
		return nil
	}
}

func flagDisp(v byte) kwHandler {
	return func(st *allocParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.req.Set(TUByte(DALNDISP, v))
		st.req.Set(TUByte(DALCDISP, v))
		return nil
	}
}

func flagInOut(v byte) kwHandler {
	return func(st *allocParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.req.Set(TUByte(DALINOUT, v))
		return nil
	}
}

func flagByte(key uint16, v byte) kwHandler {
	return func(st *allocParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		st.req.Set(TUByte(key, v))
		return nil
	}
}

func textClassOp(key uint16, name string) kwHandler {
	return func(st *allocParser, op operand) error {
		v, err := op.requireValue()
		if err != nil {
			return err
		}
		s, err := singleScalar(v, name)
		if err != nil {
			return err
		}
		s.text = upper(s.text)
		if len(s.text) < 1 || len(s.text) > 8 {
			return op.errf("%s must be 1 to 8 characters", name)
		}
		if !validClassChars(s.text) {
			return op.errf("%s has invalid characters", name)
		}
		st.req.Set(TUText(key, s.text))
		return nil
	}
}

func textFieldOp(key uint16, max int) kwHandler {
	return func(st *allocParser, op operand) error {
		v, err := op.requireValue()
		if err != nil {
			return err
		}
		s, err := singleScalar(v, op.kw)
		if err != nil {
			return err
		}
		s.text = upper(s.text)
		if s.text == "" || len(s.text) > max {
			return op.errf("%s must be 1 to %d characters", op.kw, max)
		}
		st.req.Set(TUText(key, s.text))
		return nil
	}
}

func keyEncOp(key uint16) kwHandler {
	return func(st *allocParser, op operand) error {
		v, err := op.requireValue()
		if err != nil {
			return err
		}
		s, err := singleScalar(v, op.kw)
		if err != nil {
			return err
		}
		c, err := matchChoice(s.text, []string{"H", "L"}, op.kw)
		if err != nil {
			return err
		}
		st.req.Set(TUText(key, c))
		return nil
	}
}

func validClassChars(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '@' || c == '#' || c == '$') {
			return false
		}
	}
	return true
}

func (st *allocParser) opDataset(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := positionalFields(v, "DATASET")
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return op.errf("DATASET requires a name or *")
	}
	if len(ss) == 1 && strings.TrimSpace(ss[0].text) == "*" {
		st.dsRefs = nil
		st.dsKwSet = false
		st.req.Remove(DALDUMMY)
		st.req.Set(TUFlag(DALTERM))
		return nil
	}
	var refs []dsNameRef
	for _, s := range ss {
		if s.text == "" {
			return op.errf("DATASET has an empty data set name")
		}
		if strings.TrimSpace(s.text) == "*" {
			return op.errf("* cannot be combined with data set names")
		}
		ref, err := st.cfg.parseDSName(s)
		if err != nil {
			return err
		}
		refs = append(refs, ref)
	}
	st.dsRefs = refs
	st.dsKwSet = true
	st.req.Remove(DALTERM)
	st.req.Remove(DALDUMMY)
	return nil
}

func (st *allocParser) opFile(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "FILE")
	if err != nil {
		return err
	}
	if strings.TrimSpace(s.text) == "*" {
		st.ddSet = false
		st.ddAuto = true
		return nil
	}
	name, err := validateDDName(s.text)
	if err != nil {
		return op.errf("%v", err)
	}
	st.ddName = name
	st.ddSet = true
	st.ddAuto = false
	return nil
}

func (st *allocParser) opDummy(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.dsRefs = nil
	st.dsKwSet = false
	st.req.Remove(DALTERM)
	st.req.Set(TUFlag(DALDUMMY))
	return nil
}

func (st *allocParser) opTerm(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.dsRefs = nil
	st.dsKwSet = false
	st.req.Remove(DALDUMMY)
	st.req.Set(TUFlag(DALTERM))
	return nil
}

func (st *allocParser) opSysout(op operand) error {
	st.req.Remove(DALSTATS)
	if op.val == nil {
		st.req.Set(TUFlag(DALSYSOU))
		return nil
	}
	s, err := singleScalar(op.val, "SYSOUT")
	if err != nil {
		return err
	}
	s.text = upper(strings.TrimSpace(s.text))
	if s.text == "" {
		st.req.Set(TUFlag(DALSYSOU))
		return nil
	}
	if len(s.text) != 1 {
		return op.errf("SYSOUT class must be a single character")
	}
	st.req.Set(TUText(DALSYSOU, s.text))
	return nil
}

func (st *allocParser) opMaxGens(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "MAXGENS")
	if err != nil {
		return err
	}
	n, err := parseUint(s.text, 2000000000, "MAXGENS")
	if err != nil {
		return err
	}
	st.req.Set(TUUint32(DALMAXG, uint32(n)))
	return nil
}

func (st *allocParser) opReuse(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.reuse = true
	return nil
}

func (st *allocParser) opHoldYes(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Set(TUFlag(DALSHOLD))
	return nil
}

func (st *allocParser) opHoldNo(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Remove(DALSHOLD)
	return nil
}

func (st *allocParser) opVolume(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "VOLUME")
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return op.errf("VOLUME requires at least one serial")
	}
	if len(ss) == 1 && strings.HasPrefix(upper(ss[0].text), "REF=") {
		ref := strings.TrimSpace(ss[0].text[4:])
		name := scalar{text: ref, quoted: ss[0].quoted}
		refn, err := st.cfg.parseDSName(name)
		if err != nil {
			return err
		}
		if refn.member != "" {
			return op.errf("VOLUME(REF=) cannot include a member name")
		}
		st.req.Remove(DALVLSER)
		st.req.Set(TUText(DALVLRDS, refn.name))
		return nil
	}
	var vols []string
	for _, s := range ss {
		vol := upper(strings.TrimSpace(s.text))
		if len(vol) < 1 || len(vol) > 6 {
			return op.errf("volume serial %q must be 1 to 6 characters", vol)
		}
		vols = append(vols, vol)
	}
	st.req.Remove(DALVLRDS)
	st.req.Set(TUTexts(DALVLSER, vols...))
	return nil
}

func (st *allocParser) opSpace(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := positionalFields(v, "SPACE")
	if err != nil {
		return err
	}
	if len(ss) == 0 || strings.TrimSpace(ss[0].text) == "" {
		return op.errf("SPACE requires a primary quantity")
	}
	primary, err := parseUint(strings.TrimSpace(ss[0].text), 0xFFFFFF, "SPACE primary")
	if err != nil {
		return err
	}
	st.req.Set(TUUint24(DALPRIME, uint32(primary)))
	if len(ss) > 1 && strings.TrimSpace(ss[1].text) != "" {
		secondary, err := parseUint(strings.TrimSpace(ss[1].text), 0xFFFFFF, "SPACE secondary")
		if err != nil {
			return err
		}
		st.req.Set(TUUint24(DALSECND, uint32(secondary)))
	} else {
		st.req.Remove(DALSECND)
	}
	st.spaceSeen = true
	st.likeOrSpace = true
	return nil
}

func opSpaceKind(key uint16) kwHandler {
	return func(st *allocParser, op operand) error {
		if err := op.requireFlag(); err != nil {
			return err
		}
		if key == DALTRK {
			st.req.Remove(DALCYL)
		} else {
			st.req.Remove(DALTRK)
		}
		st.req.Remove(DALBLKLN)
		st.req.Set(TUFlag(key))
		st.spaceSeen = true
		st.likeOrSpace = true
		return nil
	}
}

func (st *allocParser) opBlock(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, op.kw)
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 0xFFFF, op.kw)
	if err != nil {
		return err
	}
	st.req.Remove(DALTRK)
	st.req.Remove(DALCYL)
	st.req.Set(TUUint24(DALBLKLN, uint32(n)))
	st.spaceSeen = true
	st.likeOrSpace = true
	return nil
}

func (st *allocParser) opAvgRec(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "AVGREC")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"U", "K", "M"}, "AVGREC")
	if err != nil {
		return err
	}
	var val byte
	switch c {
	case "U":
		val = AvgrU
	case "K":
		val = AvgrK
	case "M":
		val = AvgrM
	}
	st.req.Set(TUByte(DALAVGR, val))
	return nil
}

func (st *allocParser) opBlksize(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BLKSIZE")
	if err != nil {
		return err
	}
	val, suffix, err := parseScaled(strings.TrimSpace(s.text), "BLKSIZE")
	if err != nil {
		return err
	}
	st.req.Remove(DALKILO)
	st.req.Remove(DALMEG)
	st.req.Remove(DALGIG)
	switch suffix {
	case 0:
		if val > 0x80000000 {
			return op.errf("BLKSIZE %d exceeds maximum", val)
		}
		if val <= 0x7FF8 {
			st.req.Set(TUUint16(DALBLKSZ, uint16(val)))
		} else {
			st.req.Set(TUUint64(DALBLKSZ, val))
		}
		st.blksizeBytes = val
	case 'K':
		if val > 0x200000 {
			return op.errf("BLKSIZE %dK exceeds maximum", val)
		}
		st.req.Set(TUUint64(DALBLKSZ, val))
		st.req.Set(TUFlag(DALKILO))
		st.blksizeBytes = val * 1024
	case 'M':
		if val > 0x80 {
			return op.errf("BLKSIZE %dM exceeds maximum", val)
		}
		st.req.Set(TUUint64(DALBLKSZ, val))
		st.req.Set(TUFlag(DALMEG))
		st.blksizeBytes = val * 1024 * 1024
	case 'G':
		if val > 2 {
			return op.errf("BLKSIZE %dG exceeds maximum", val)
		}
		st.req.Set(TUUint64(DALBLKSZ, val))
		st.req.Set(TUFlag(DALGIG))
		st.blksizeBytes = val * 1024 * 1024 * 1024
	}
	st.hasBlksize = true
	st.spaceSeen = true
	st.likeOrSpace = true
	return nil
}

func (st *allocParser) opDir(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "DIR")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 0xFFFFFF, "DIR")
	if err != nil {
		return err
	}
	st.req.Set(TUUint24(DALDIR, uint32(n)))
	st.spaceSeen = true
	st.likeOrSpace = true
	return nil
}

func (st *allocParser) opDest(op operand) error {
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
		st.req.Set(TUText(DALSUSER, parts[0]))
		st.req.Set(TUText(DALUSRID, parts[1]))
		return nil
	}
	if len(txt) > 8 {
		return op.errf("DEST %q exceeds 8 characters", txt)
	}
	st.req.Remove(DALUSRID)
	st.req.Set(TUText(DALSUSER, txt))
	return nil
}

func (st *allocParser) opUnit(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "UNIT")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if txt == "" || len(txt) > 8 {
		return op.errf("UNIT must be 1 to 8 characters")
	}
	st.req.Set(TUText(DALUNIT, txt))
	return nil
}

func (st *allocParser) opUCount(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "UCOUNT")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 59, "UCOUNT")
	if err != nil {
		return err
	}
	st.req.Remove(DALPARAL)
	st.req.Set(TUByte(DALUNCNT, byte(n)))
	return nil
}

func (st *allocParser) opParallel(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Remove(DALUNCNT)
	st.req.Set(TUFlag(DALPARAL))
	return nil
}

func (st *allocParser) opLabel(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "LABEL")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"NL", "SL", "NSL", "SUL", "BLP", "LTM", "AL", "AUL"}, "LABEL")
	if err != nil {
		return err
	}
	m := map[string]byte{"NL": LabelNL, "SL": LabelSL, "NSL": LabelNSL, "SUL": LabelSUL,
		"BLP": LabelBLP, "LTM": LabelLTM, "AL": LabelAL, "AUL": LabelAUL}
	st.req.Set(TUByte(DALLABEL, m[c]))
	return nil
}

func (st *allocParser) opACCode(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "ACCODE")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if len(txt) < 1 || len(txt) > 8 {
		return op.errf("ACCODE must be 1 to 8 characters")
	}
	st.req.Set(TUText(DALACODE, txt))
	return nil
}

func (st *allocParser) opPosition(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "POSITION")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 9999, "POSITION")
	if err != nil {
		return err
	}
	st.req.Set(TUUint16(DALDSSEQ, uint16(n)))
	return nil
}

func (st *allocParser) opMaxVol(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "MAXVOL")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 255, "MAXVOL")
	if err != nil {
		return err
	}
	st.req.Set(TUByte(DALVLCNT, byte(n)))
	return nil
}

func (st *allocParser) opPrivate(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Set(TUFlag(DALPRIVT))
	return nil
}

func (st *allocParser) opVSeq(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "VSEQ")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 255, "VSEQ")
	if err != nil {
		return err
	}
	st.req.Set(TUUint16(DALVLSEQ, uint16(n)))
	return nil
}

func (st *allocParser) opLike(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "LIKE")
	if err != nil {
		return err
	}
	ref, err := st.cfg.parseDSName(s)
	if err != nil {
		return err
	}
	if ref.member != "" {
		return op.errf("LIKE cannot include a member name")
	}
	st.req.Remove(DALREFD)
	st.req.Set(TUText(DALLIKE, ref.name))
	st.likeOrSpace = true
	return nil
}

func (st *allocParser) opRefDD(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "REFDD")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if txt == "" || len(txt) > 44 {
		return op.errf("REFDD must be 1 to 44 characters")
	}
	st.req.Remove(DALLIKE)
	st.req.Set(TUText(DALREFD, txt))
	return nil
}

func (st *allocParser) opSecModel(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := positionalFields(v, "SECMODEL")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("SECMODEL requires a profile name and optional GENERIC")
	}
	prof := upper(strings.TrimSpace(ss[0].text))
	if prof == "" || len(prof) > 44 {
		return op.errf("SECMODEL profile must be 1 to 44 characters")
	}
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		c, err := matchChoice(ss[1].text, []string{"GENERIC"}, "SECMODEL")
		if err != nil {
			return err
		}
		if c == "GENERIC" {
			st.req.Set(TUBytes(DALSECM, toEBCDIC(prof), []byte{0x80}))
			return nil
		}
	}
	st.req.Set(TUText(DALSECM, prof))
	return nil
}

func (st *allocParser) opRelease(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Set(TUFlag(DALRLSE))
	return nil
}

func (st *allocParser) opRound(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Set(TUFlag(DALROUND))
	return nil
}
