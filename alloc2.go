package dynalloc

import (
	"fmt"
	"sort"
	"strings"
)

func (st *allocParser) opBufL(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BUFL")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 32760, "BUFL")
	if err != nil {
		return err
	}
	st.req.Set(TUUint16(DALBUFL, uint16(n)))
	return nil
}

func (st *allocParser) opBufNo(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BUFNO")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 255, "BUFNO")
	if err != nil {
		return err
	}
	st.req.Set(TUByte(DALBUFNO, byte(n)))
	return nil
}

func (st *allocParser) opLRecl(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "LRECL")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	st.req.Remove(DALLRECK)
	if txt == "X" {
		st.req.Set(TUUint16(DALLRECL, 0x8000))
		return nil
	}
	val, suffix, err := parseScaled(txt, "LRECL")
	if err != nil {
		return err
	}
	switch suffix {
	case 0:
		if val > 32760 {
			return op.errf("LRECL %d exceeds 32760", val)
		}
		st.req.Set(TUUint16(DALLRECL, uint16(val)))
	case 'K':
		if val < 1 || val > 16383 {
			return op.errf("LRECL %dK must be 1 to 16383", val)
		}
		st.req.Set(TUUint16(DALLRECL, uint16(val)))
		st.req.Set(TUFlag(DALLRECK))
	default:
		return op.errf("LRECL suffix %c is not valid", suffix)
	}
	return nil
}

func (st *allocParser) opNCP(op operand) error {
	val := uint64(1)
	if op.val != nil {
		s, err := singleScalar(op.val, "NCP")
		if err != nil {
			return err
		}
		val, err = parseUint(strings.TrimSpace(s.text), 255, "NCP")
		if err != nil {
			return err
		}
	}
	st.req.Set(TUByte(DALNCP, byte(val)))
	return nil
}

func (st *allocParser) opExpdt(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "EXPDT")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	st.req.Remove(DALEXPDT)
	st.req.Remove(DALEXPDL)
	st.req.Remove(DALRETPD)
	if strings.Contains(txt, "/") {
		parts := strings.Split(txt, "/")
		if len(parts) != 2 || len(parts[0]) != 4 || len(parts[1]) != 3 || !allDigits(parts[0]) || !allDigits(parts[1]) {
			return op.errf("EXPDT %q must be yyddd or yyyy/ddd", txt)
		}
		st.req.Set(TUText(DALEXPDL, parts[0]+parts[1]))
		return nil
	}
	if len(txt) != 5 || !allDigits(txt) {
		return op.errf("EXPDT %q must be yyddd or yyyy/ddd", txt)
	}
	st.req.Set(TUText(DALEXPDT, txt))
	return nil
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (st *allocParser) opRetpd(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "RETPD")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 93000, "RETPD")
	if err != nil {
		return err
	}
	st.req.Remove(DALEXPDT)
	st.req.Remove(DALEXPDL)
	if n <= 0xFFFF {
		st.req.Set(TUUint16(DALRETPD, uint16(n)))
	} else {
		st.req.Set(TUUint24(DALRETPD, uint32(n)))
	}
	return nil
}

func (st *allocParser) opBfaln(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BFALN")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"F", "D"}, "BFALN")
	if err != nil {
		return err
	}
	b := BFAlnFullword
	if c == "D" {
		b = BFAlnDouble
	}
	st.req.Set(TUByte(DALBFALN, b))
	return nil
}

func (st *allocParser) opEropt(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "EROPT")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"ACC", "SKP", "ABE"}, "EROPT")
	if err != nil {
		return err
	}
	m := map[string]byte{"ACC": ErOptACC, "SKP": ErOptSKP, "ABE": ErOptABE}
	st.req.Set(TUByte(DALEROPT, m[c]))
	return nil
}

func (st *allocParser) opOptcd(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "OPTCD")
	if err != nil {
		return err
	}
	var bits byte
	for _, s := range ss {
		for _, c := range upper(s.text) {
			switch c {
			case 'A':
				bits |= 0x08
			case 'B':
				bits |= 0x40
			case 'C':
				bits |= 0x20
			case 'E':
				bits |= 0x10
			case 'F':
				bits |= 0x10
			case 'H':
				bits |= 0x10
			case 'J':
				bits |= 0x01
			case 'Q':
				bits |= 0x08
			case 'R':
				bits |= 0x01
			case 'T':
				bits |= 0x02
			case 'W':
				bits |= 0x80
			case 'Z':
				bits |= 0x04
			default:
				return op.errf("OPTCD value %q contains invalid character %q", s.text, c)
			}
		}
	}
	if bits == 0 {
		return op.errf("OPTCD requires at least one value")
	}
	st.req.Set(TUByte(DALOPTCD, bits))
	return nil
}

func (st *allocParser) opBftek(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BFTEK")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"S", "E", "A", "R"}, "BFTEK")
	if err != nil {
		return err
	}
	m := map[string]byte{"S": BFTekSimple, "E": BFTekExchange, "A": BFTekArea, "R": BFTekRecord}
	st.req.Set(TUByte(DALBFTEK, m[c]))
	return nil
}

func (st *allocParser) opDiagns(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "DIAGNS")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"TRACE"}, "DIAGNS")
	if err != nil {
		return err
	}
	if c == "TRACE" {
		st.req.Set(TUFlag(DALDIAGN))
	}
	return nil
}

func (st *allocParser) opRecfm(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "RECFM")
	if err != nil {
		return err
	}
	var bits byte
	for _, s := range ss {
		for _, c := range upper(s.text) {
			switch c {
			case 'A':
				bits |= RecFM_A
			case 'B':
				bits |= RecFM_B
			case 'D':
				bits |= RecFM_D
			case 'F':
				bits |= RecFM_F
			case 'M':
				bits |= RecFM_M
			case 'S':
				bits |= RecFM_S
			case 'T':
				bits |= RecFM_D
			case 'U':
				bits |= RecFM_U
			case 'V':
				bits |= RecFM_V
			default:
				return op.errf("RECFM value %q contains invalid character %q", s.text, c)
			}
		}
	}
	if bits == 0 {
		return op.errf("RECFM requires at least one value")
	}
	st.req.Remove(DALRECO)
	st.req.Set(TUByte(DALRECFM, bits))
	return nil
}

func (st *allocParser) opLimct(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "LIMCT")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 32760, "LIMCT")
	if err != nil {
		return err
	}
	st.req.Set(TUUint24(DALLIMCT, uint32(n)))
	return nil
}

func (st *allocParser) opBufoff(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BUFOFF")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if txt == "L" {
		st.req.Set(TUByte(DALBUFOF, 0x80))
		return nil
	}
	n, err := parseUint(txt, 99, "BUFOFF")
	if err != nil {
		return err
	}
	st.req.Set(TUByte(DALBUFOF, byte(n)))
	return nil
}

func (st *allocParser) opDsorg(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "DSORG")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"DA", "DAU", "PO", "POU", "PS", "PSU"}, "DSORG")
	if err != nil {
		return err
	}
	m := map[string]uint16{
		"DA": DSOrgDA16, "DAU": DSOrgDAU16, "PO": DSOrgPO16,
		"POU": DSOrgPOU16, "PS": DSOrgPS16, "PSU": DSOrgPSU16,
	}
	st.req.Set(TUUint16(DALDSORG, m[c]))
	return nil
}

func (st *allocParser) opDen(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "DEN")
	if err != nil {
		return err
	}
	txt := strings.TrimSpace(s.text)
	n, err := parseUint(txt, 4, "DEN")
	if err != nil {
		return err
	}
	m := []byte{Den200, Den556, Den800, Den1600, Den6250}
	st.req.Set(TUByte(DALDEN, m[n]))
	return nil
}

func (st *allocParser) opTrtch(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "TRTCH")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("TRTCH requires a technique and optional COMP/NOCOMP")
	}
	c, err := matchChoice(ss[0].text, []string{"C", "E", "T", "ET"}, "TRTCH")
	if err != nil {
		return err
	}
	m := map[string]byte{"C": TRTCHC, "E": TRTCHE, "T": TRTCHT, "ET": TRTCHET}
	val := m[c]
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		if _, err := matchChoice(ss[1].text, []string{"COMP", "NOCOMP"}, "TRTCH"); err != nil {
			return err
		}
	}
	st.req.Set(TUByte(DALTRTCH, val))
	return nil
}

func (st *allocParser) opKeyLen(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "KEYLEN")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 255, "KEYLEN")
	if err != nil {
		return err
	}
	st.req.Set(TUByte(DALKYLEN, byte(n)))
	return nil
}

func (st *allocParser) opKeyOff(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "KEYOFF")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 65535, "KEYOFF")
	if err != nil {
		return err
	}
	st.req.Set(TUUint32(DALKEYO, uint32(n)))
	return nil
}

func (st *allocParser) opRecorg(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "RECORG")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"ES", "KS", "LS", "RR"}, "RECORG")
	if err != nil {
		return err
	}
	m := map[string]byte{"ES": RecOrgES, "KS": RecOrgKS, "LS": RecOrgLS, "RR": RecOrgRR}
	st.req.Remove(DALRECFM)
	st.req.Set(TUByte(DALRECO, m[c]))
	return nil
}

func (st *allocParser) opProtect(op operand) error {
	if err := op.requireFlag(); err != nil {
		return err
	}
	st.req.Set(TUFlag(DALPROT))
	return nil
}

func flattenElemTree(es []elem, name string) ([]scalar, error) {
	var out []scalar
	for _, e := range es {
		if e.kind == elemGroup {
			for _, f := range e.fields {
				ss, err := flattenElemTree(f, name)
				if err != nil {
					return nil, err
				}
				out = append(out, ss...)
			}
			continue
		}
		out = append(out, scalar{text: e.text, quoted: e.kind == elemQuoted})
	}
	return out, nil
}

func flattenValueTree(v *operandValue, name string) ([]scalar, error) {
	var out []scalar
	for _, f := range v.fields {
		ss, err := flattenElemTree(f, name)
		if err != nil {
			return nil, err
		}
		out = append(out, ss...)
	}
	return out, nil
}

func (st *allocParser) opCopies(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "COPIES")
	if err != nil {
		return err
	}
	if len(ss) < 1 || strings.TrimSpace(ss[0].text) == "" {
		return op.errf("COPIES requires a number")
	}
	n, err := parseUint(strings.TrimSpace(ss[0].text), 255, "COPIES")
	if err != nil {
		return err
	}
	st.req.Set(TUByte(DALCOPYS, byte(n)))
	st.copiesSeen = true
	if len(ss) > 1 {
		var groups []string
		for _, s := range ss[1:] {
			if strings.TrimSpace(s.text) == "" {
				continue
			}
			g, err := parseUint(strings.TrimSpace(s.text), 255, "COPIES group value")
			if err != nil {
				return err
			}
			groups = append(groups, fmt.Sprintf("%d", g))
		}
		if len(groups) > 8 {
			return op.errf("COPIES accepts at most 8 group values")
		}
		if len(groups) > 0 {
			params := make([][]byte, len(groups))
			for i, g := range groups {
				n, _ := parseUint(g, 255, "group")
				params[i] = []byte{byte(n)}
			}
			st.req.Set(TUBytes(DALCOPYG, params...))
		}
	}
	return nil
}

func (st *allocParser) opChars(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "CHARS")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 4 {
		return op.errf("CHARS requires 1 to 4 table names")
	}
	names := make([]string, len(ss))
	for i, s := range ss {
		t := upper(strings.TrimSpace(s.text))
		if len(t) < 1 || len(t) > 4 {
			return op.errf("CHARS table name %q must be 1 to 4 characters", t)
		}
		names[i] = t
	}
	st.req.Set(TUTexts(DALCHARS, names...))
	return nil
}

func (st *allocParser) opFlash(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "FLASH")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("FLASH requires an overlay name and optional copy count")
	}
	ov := upper(strings.TrimSpace(ss[0].text))
	if len(ov) < 1 || len(ov) > 4 {
		return op.errf("FLASH overlay must be 1 to 4 characters")
	}
	st.req.Set(TUText(DALFFORM, ov))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		n, err := parseUint(strings.TrimSpace(ss[1].text), 255, "FLASH copies")
		if err != nil {
			return err
		}
		st.req.Set(TUByte(DALFCNT, byte(n)))
	} else {
		st.req.Remove(DALFCNT)
	}
	return nil
}

func (st *allocParser) opModify(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "MODIFY")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("MODIFY requires a module name and optional table reference")
	}
	mod := upper(strings.TrimSpace(ss[0].text))
	trc := ""
	if i := strings.IndexByte(mod, ':'); i >= 0 {
		trc = mod[i+1:]
		mod = mod[:i]
	}
	if len(mod) < 1 || len(mod) > 4 {
		return op.errf("MODIFY module name must be 1 to 4 characters")
	}
	st.req.Set(TUText(DALMMOD, mod))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		trc = strings.TrimSpace(ss[1].text)
	}
	if trc != "" {
		n, err := parseUint(trc, 3, "MODIFY trc")
		if err != nil {
			return err
		}
		st.req.Set(TUByte(DALMTRC, byte(n)))
	} else {
		st.req.Remove(DALMTRC)
	}
	return nil
}

func (st *allocParser) opFcb(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "FCB")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("FCB requires an image id and optional ALIGN/VERIFY")
	}
	img := upper(strings.TrimSpace(ss[0].text))
	if len(img) < 1 || len(img) > 4 {
		return op.errf("FCB image id must be 1 to 4 characters")
	}
	st.req.Set(TUText(DALFCBIM, img))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		c, err := matchChoice(ss[1].text, []string{"ALIGN", "VERIFY"}, "FCB")
		if err != nil {
			return err
		}
		b := byte(0x08)
		if c == "VERIFY" {
			b = 0x04
		}
		st.req.Set(TUByte(DALFCBAV, b))
	} else {
		st.req.Remove(DALFCBAV)
	}
	return nil
}

func (st *allocParser) opForms(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "FORMS")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if len(txt) < 1 || len(txt) > 4 {
		return op.errf("FORMS name must be 1 to 4 characters")
	}
	st.req.Set(TUText(DALSFMNO, txt))
	return nil
}

func (st *allocParser) opOutdes(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "OUTDES")
	if err != nil {
		return err
	}
	if len(ss) < 1 {
		return op.errf("OUTDES requires at least one output descriptor name")
	}
	names := make([]string, len(ss))
	for i, s := range ss {
		t := upper(strings.TrimSpace(s.text))
		if len(t) < 1 || len(t) > 26 {
			return op.errf("OUTDES name %q must be 1 to 26 characters", t)
		}
		names[i] = t
	}
	st.req.Set(TUTexts(DALOUTPT, names...))
	return nil
}

func (st *allocParser) opSpin(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "SPIN")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("SPIN requires UNALLOC or NO and an optional interval")
	}
	c, err := matchChoice(ss[0].text, []string{"UNALLOC", "NO"}, "SPIN")
	if err != nil {
		return err
	}
	b := SpinNo
	if c == "UNALLOC" {
		b = SpinUnalloc
	}
	st.req.Set(TUByte(DALSPIN, b))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		interval := upper(strings.TrimSpace(ss[1].text))
		if len(interval) < 3 || len(interval) > 8 {
			return op.errf("SPIN interval must be 3 to 8 characters")
		}
		st.req.Set(TUText(DALSPI2, interval))
	} else {
		st.req.Remove(DALSPI2)
	}
	return nil
}

func (st *allocParser) opSegment(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "SEGMENT")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 99999, "SEGMENT")
	if err != nil {
		return err
	}
	if n < 1 {
		return op.errf("SEGMENT must be at least 1")
	}
	st.req.Set(TUUint32(DALSEGM, uint32(n)))
	return nil
}

func (st *allocParser) opDsntype(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "DSNTYPE")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("DSNTYPE requires a type and optional version")
	}
	choices := []string{"LIBRARY", "PDS", "HFS", "PIPE", "EXTREQ", "EXTPREF", "LARGE", "BASIC"}
	c, err := matchChoice(ss[0].text, choices, "DSNTYPE")
	if err != nil {
		return err
	}
	m := map[string]byte{
		"LIBRARY": DSNTypeLibrary, "PDS": DSNTypePDS, "HFS": DSNTypeHFS,
		"PIPE": DSNTypePipe, "EXTREQ": DSNTypeExtReq, "EXTPREF": DSNTypeExtPref,
		"LARGE": DSNTypeLarge, "BASIC": DSNTypeBasic,
	}
	st.req.Remove(DALDSNV)
	st.req.Set(TUByte(DALDSNT, m[c]))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		ver, err := parseUint(strings.TrimSpace(ss[1].text), 2, "DSNTYPE version")
		if err != nil {
			return err
		}
		if ver < 1 {
			return op.errf("DSNTYPE version must be 1 or 2")
		}
		st.req.Set(TUByte(DALDSNV, byte(ver)))
	}
	return nil
}

func (st *allocParser) opUcs(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "UCS")
	if err != nil {
		return err
	}
	if len(ss) < 1 {
		return op.errf("UCS requires a character set name")
	}
	first := upper(strings.TrimSpace(ss[0].text))
	if first != "FOLD" && first != "VERIFY" {
		if len(first) < 1 || len(first) > 4 {
			return op.errf("UCS name must be 1 to 4 characters")
		}
		st.req.Set(TUText(DALUCS, first))
		ss = ss[1:]
	}
	for _, s := range ss {
		c, err := matchChoice(s.text, []string{"FOLD", "VERIFY"}, "UCS")
		if err != nil {
			return err
		}
		if c == "FOLD" {
			st.req.Set(TUFlag(DALUFOLD))
		} else {
			st.req.Set(TUFlag(DALUVRFY))
		}
	}
	return nil
}

func (st *allocParser) opWriter(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "WRITER")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if len(txt) < 1 || len(txt) > 8 {
		return op.errf("WRITER name must be 1 to 8 characters")
	}
	st.req.Set(TUText(DALSPGNM, txt))
	return nil
}

func (st *allocParser) opPath(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "PATH")
	if err != nil {
		return err
	}
	p := s.text
	if len(p) < 2 || len(p) > 255 || p[0] != '/' {
		return op.errf("PATH %q must start with / and be 2 to 255 characters", p)
	}
	st.req.Set(TUText(DALPATH, p))
	return nil
}

func (st *allocParser) opPathdisp(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := positionalFields(v, "PATHDISP")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("PATHDISP requires KEEP or DELETE and an optional abnormal disposition")
	}
	parse := func(s scalar) (byte, bool, error) {
		if strings.TrimSpace(s.text) == "" {
			return 0, false, nil
		}
		c, err := matchChoice(s.text, []string{"KEEP", "DELETE"}, "PATHDISP")
		if err != nil {
			return 0, false, err
		}
		if c == "KEEP" {
			return DispKeep, true, nil
		}
		return DispDelete, true, nil
	}
	if b, ok, err := parse(ss[0]); err != nil {
		return err
	} else if ok {
		st.req.Set(TUByte(DALPNDS, b))
	} else {
		st.req.Remove(DALPNDS)
	}
	if len(ss) == 2 {
		if b, ok, err := parse(ss[1]); err != nil {
			return err
		} else if ok {
			st.req.Set(TUByte(DALPCDS, b))
		} else {
			st.req.Remove(DALPCDS)
		}
	} else {
		st.req.Remove(DALPCDS)
	}
	return nil
}

func (st *allocParser) opPathmode(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "PATHMODE")
	if err != nil {
		return err
	}
	if len(ss) < 1 {
		return op.errf("PATHMODE requires at least one attribute")
	}
	choices := []string{
		"SIRUSR", "SIWUSR", "SIXUSR", "SIRWXU",
		"SIRGRP", "SIWGRP", "SIXGRP", "SIRWXG",
		"SIROTH", "SIWOTH", "SIXOTH", "SIRWXO",
		"SISUID", "SISGID",
	}
	vals := map[string]uint32{
		"SIRUSR": PathModeSIRUSR, "SIWUSR": PathModeSIWUSR, "SIXUSR": PathModeSIXUSR,
		"SIRWXU": PathModeSIRWXU, "SIRGRP": PathModeSIRGRP, "SIWGRP": PathModeSIWGRP,
		"SIXGRP": PathModeSIXGRP, "SIRWXG": PathModeSIRWXG, "SIROTH": PathModeSIROTH,
		"SIWOTH": PathModeSIWOTH, "SIXOTH": PathModeSIXOTH, "SIRWXO": PathModeSIRWXO,
		"SISUID": PathModeSISUID, "SISGID": PathModeSISGID,
	}
	var bits uint32
	for _, s := range ss {
		c, err := matchChoice(s.text, choices, "PATHMODE")
		if err != nil {
			return err
		}
		bits |= vals[c]
	}
	st.req.Set(TUUint32(DALPMDE, bits))
	return nil
}

func (st *allocParser) opPathopts(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenScalars(v, "PATHOPTS")
	if err != nil {
		return err
	}
	if len(ss) < 1 {
		return op.errf("PATHOPTS requires at least one option")
	}
	choices := []string{"ORDONLY", "OWRONLY", "ORDWR", "OAPPEND", "OCREAT", "OEXCL", "ONOCTTY", "ONONBLOCK", "OTRUNC", "OSYNC"}
	vals := map[string]uint32{
		"ORDONLY": PathOptORdonly, "OWRONLY": PathOptOWronly, "ORDWR": PathOptORdwr,
		"OAPPEND": PathOptOAppend, "OCREAT": PathOptOCreat, "OEXCL": PathOptOExcl,
		"ONOCTTY": PathOptONoctty, "ONONBLOCK": PathOptONonblock,
		"OTRUNC": PathOptOTrunc, "OSYNC": PathOptOSync,
	}
	var bits uint32
	for _, s := range ss {
		c, err := matchChoice(s.text, choices, "PATHOPTS")
		if err != nil {
			return err
		}
		bits |= vals[c]
	}
	st.req.Set(TUUint32(DALPOPT, bits))
	return nil
}

func (st *allocParser) opFiledata(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "FILEDATA")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"BINARY", "TEXT", "RECORD"}, "FILEDATA")
	if err != nil {
		return err
	}
	m := map[string]byte{"BINARY": FileDataBinary, "TEXT": FileDataText, "RECORD": FileDataRecord}
	st.req.Set(TUByte(DALFDAT, m[c]))
	return nil
}

func (st *allocParser) opRLS(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "RLS")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"NRI", "CR", "CRE"}, "RLS")
	if err != nil {
		return err
	}
	m := map[string]byte{"NRI": RLSNRI, "CR": RLSCR, "CRE": RLSCRE}
	st.req.Set(TUByte(DALRLS, m[c]))
	return nil
}

func (st *allocParser) opEattr(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "EATTR")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"NO", "OPT"}, "EATTR")
	if err != nil {
		return err
	}
	b := EAttrNo
	if c == "OPT" {
		b = EAttrOpt
	}
	st.req.Set(TUByte(DALEATT, b))
	return nil
}

func (st *allocParser) opCcsid(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "CCSID")
	if err != nil {
		return err
	}
	n, err := parseUint(strings.TrimSpace(s.text), 65535, "CCSID")
	if err != nil {
		return err
	}
	if n < 1 {
		return op.errf("CCSID must be 1 to 65535")
	}
	st.req.Set(TUUint32(DALDCCS, uint32(n)))
	return nil
}

func (st *allocParser) opLgstream(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "LGSTREAM")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if len(txt) < 1 || len(txt) > 26 {
		return op.errf("LGSTREAM must be 1 to 26 characters")
	}
	st.req.Set(TUText(DALLGST, txt))
	return nil
}

func (st *allocParser) opBlkszlim(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "BLKSZLIM")
	if err != nil {
		return err
	}
	txt := upper(strings.TrimSpace(s.text))
	if _, _, err := parseScaled(txt, "BLKSZLIM"); err != nil {
		return err
	}
	st.req.Set(TUText(DALBSLM, txt))
	return nil
}

func (st *allocParser) opFreevol(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "FREEVOL")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"END", "EOV"}, "FREEVOL")
	if err != nil {
		return err
	}
	b := FreeVolEnd
	if c == "EOV" {
		b = FreeVolEOV
	}
	st.req.Set(TUByte(DALFRVL, b))
	return nil
}

func (st *allocParser) opGDGOrder(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	s, err := singleScalar(v, "GDGORDER")
	if err != nil {
		return err
	}
	c, err := matchChoice(s.text, []string{"USECATLG", "LIFO", "FIFO"}, "GDGORDER")
	if err != nil {
		return err
	}
	m := map[string]byte{"USECATLG": GDGUseCatlg, "LIFO": GDGLIFO, "FIFO": GDGFIFO}
	st.req.Set(TUByte(DALGDGO, m[c]))
	return nil
}

func (st *allocParser) opROAccess(op operand) error {
	v, err := op.requireValue()
	if err != nil {
		return err
	}
	ss, err := flattenValueTree(v, "ROACCESS")
	if err != nil {
		return err
	}
	if len(ss) < 1 || len(ss) > 2 {
		return op.errf("ROACCESS requires ALLOW or DISALLOW and optional EXTLOCK/TRKLOCK")
	}
	c, err := matchChoice(ss[0].text, []string{"ALLOW", "DISALLOW"}, "ROACCESS")
	if err != nil {
		return err
	}
	b := ROAccessAllow
	if c == "DISALLOW" {
		b = ROAccessDisallow
	}
	st.req.Set(TUByte(DALROAC, b))
	if len(ss) == 2 && strings.TrimSpace(ss[1].text) != "" {
		c2, err := matchChoice(ss[1].text, []string{"EXTLOCK", "TRKLOCK"}, "ROACCESS")
		if err != nil {
			return err
		}
		b2 := ROA2ExtLock
		if c2 == "TRKLOCK" {
			b2 = ROA2TrkLock
		}
		st.req.Set(TUByte(DALROA2, b2))
	} else {
		st.req.Remove(DALROA2)
	}
	return nil
}

func ebcSpaces(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 0x40
	}
	return b
}

func sortRequest(req *Request) {
	sort.SliceStable(req.TextUnits, func(i, j int) bool {
		return req.TextUnits[i].Key < req.TextUnits[j].Key
	})
}

func addAllocReturnTUs(req *Request) {
	req.Set(TUBytes(DALRTDDN, ebcSpaces(8)))
	req.Set(TUBytes(DALRTDSN, ebcSpaces(44)))
	req.Set(TUBytes(DALRTVOL, ebcSpaces(6)))
	req.Set(TUUint16(DALRTORG, 0))
}

func makeReuseFree(dd string) *Request {
	r := &Request{Verb: VerbUnalloc}
	r.Add(TUText(DUNDDNAM, dd), TUFlag(DUNUNALC))
	sortRequest(r)
	return r
}

func cloneRequestTUs(src *Request) *Request {
	r := &Request{Verb: src.Verb, Flags1: src.Flags1, Flags2: src.Flags2}
	r.TextUnits = make([]TextUnit, len(src.TextUnits))
	for i, tu := range src.TextUnits {
		cp := TextUnit{Key: tu.Key, Params: make([][]byte, len(tu.Params))}
		for j, p := range tu.Params {
			cp.Params[j] = append([]byte(nil), p...)
		}
		r.TextUnits[i] = cp
	}
	return r
}

func (st *allocParser) finish(input string) (*Command, error) {
	req := st.req

	// PATH only allows a small set of accompanying allocation text units.
	if _, hasPath := req.Find(DALPATH); hasPath {
		if len(st.dsRefs) > 0 || st.dsKwSet {
			return nil, &ParseError{Pos: 0, Msg: "DATASET cannot be used with PATH"}
		}
		allowed := map[uint16]bool{
			DALPATH: true, DALDDNAM: true, DALDUMMY: true, DALTERM: true,
			DALPOPT: true, DALPMDE: true, DALPNDS: true, DALPCDS: true,
			DALBLKSZ: true, DALBUFNO: true, DALLRECL: true, DALNCP: true,
			DALRECFM: true, DALLRECK: true, DALFDAT: true, DALDSNT: true,
			DALDSNV: true,
		}
		for _, tu := range req.TextUnits {
			if !allowed[tu.Key] {
				return nil, &ParseError{Pos: 0, Msg: fmt.Sprintf("text unit key %#04x is not valid with PATH", tu.Key)}
			}
		}
	}

	// Default status per TSO/E ALLOCATE rules.
	_, hasStats := req.Find(DALSTATS)
	_, hasSysout := req.Find(DALSYSOU)
	_, hasPath := req.Find(DALPATH)
	_, hasTerm := req.Find(DALTERM)
	_, hasDummy := req.Find(DALDUMMY)
	if !hasStats && !hasSysout {
		switch {
		case hasPath || hasTerm || hasDummy:
			// No status text unit needed.
		case st.likeOrSpace:
			req.Set(TUByte(DALSTATS, StatusNew))
			hasStats = true
		case st.copiesSeen:
			req.Set(TUFlag(DALSYSOU))
			hasSysout = true
		case st.dsKwSet || len(st.dsRefs) > 0:
			req.Set(TUByte(DALSTATS, StatusOld))
			hasStats = true
		default:
			return nil, &ParseError{Pos: 0, Msg: "cannot determine data set status; specify NEW, OLD, MOD, SHR, or SYSOUT"}
		}
	}

	// SYSOUT generates its own data set name and cannot be combined with DUMMY/TERM.
	if hasSysout {
		if hasDummy {
			return nil, &ParseError{Pos: 0, Msg: "DUMMY cannot be combined with SYSOUT"}
		}
		st.dsRefs = nil
		st.dsKwSet = false
		req.Remove(DALDSNAM)
		req.Remove(DALMEMBR)
		req.Remove(DALTERM)
		hasTerm = false
	}

	// Default normal/conditional disposition.
	_, hasNDisp := req.Find(DALNDISP)
	_, hasCDisp := req.Find(DALCDISP)
	if !hasNDisp && !hasCDisp && !hasSysout && !hasPath && !hasTerm && !hasDummy {
		if hasStats {
			tu, _ := req.Find(DALSTATS)
			switch tu.Bytes()[0] {
			case StatusNew:
				if len(st.dsRefs) > 0 {
					req.Set(TUByte(DALNDISP, DispCatlg))
					req.Set(TUByte(DALCDISP, DispCatlg))
				} else {
					req.Set(TUByte(DALNDISP, DispDelete))
					req.Set(TUByte(DALCDISP, DispDelete))
				}
			case StatusOld, StatusMod, StatusShr:
				req.Set(TUByte(DALNDISP, DispKeep))
				req.Set(TUByte(DALCDISP, DispKeep))
			}
		}
	}

	// SPACE needs a unit when no TRACKS/CYLINDERS/BLOCK/AVBLOCK was given.
	_, hasPrime := req.Find(DALPRIME)
	_, hasSecnd := req.Find(DALSECND)
	_, hasTrk := req.Find(DALTRK)
	_, hasCyl := req.Find(DALCYL)
	_, hasBlkln := req.Find(DALBLKLN)
	if (hasPrime || hasSecnd) && !hasTrk && !hasCyl && !hasBlkln {
		if st.hasBlksize && st.blksizeBytes > 0 && st.blksizeBytes <= 0xFFFF {
			req.Set(TUUint24(DALBLKLN, uint32(st.blksizeBytes)))
		} else {
			return nil, &ParseError{Pos: 0, Msg: "SPACE requires TRACKS, CYLINDERS, BLOCK, AVBLOCK, or BLKSIZE"}
		}
	}

	if !hasPath && !hasSysout && !hasTerm && !hasDummy && len(st.dsRefs) == 0 {
		// A NEW allocation without a data set name is a temporary data set.
		isTempNew := false
		if hasStats {
			if tu, ok := req.Find(DALSTATS); ok && len(tu.Bytes()) == 1 && tu.Bytes()[0] == StatusNew {
				isTempNew = true
			}
		}
		if !isTempNew {
			return nil, &ParseError{Pos: 0, Msg: "ALLOCATE requires DATASET, PATH, DUMMY, SYSOUT, or DATASET(*)"}
		}
	}

	// Choose or generate the ddname.
	if !st.ddSet || st.ddAuto || st.ddName == "" {
		name, err := st.cfg.newDDName()
		if err != nil {
			return nil, err
		}
		st.ddName = name
	}

	if !hasPath {
		// TSO/E ALLOCATE requests the permanently allocated attribute; the
		// in-use attribute is removed after a successful allocation.
		req.Set(TUFlag(DALPERMA))
	}

	cmd := &Command{Input: input, Verb: VerbAlloc}
	if len(st.dsRefs) > 1 {
		if _, isSysout := req.Find(DALSYSOU); isSysout {
			return nil, &ParseError{Pos: 0, Msg: "multiple data set names cannot be used with SYSOUT"}
		}
		prim := cloneRequestTUs(req)
		prim.Set(TUText(DALDDNAM, st.ddName))
		prim.Set(TUText(DALDSNAM, st.dsRefs[0].name))
		if st.dsRefs[0].member != "" {
			prim.Set(TUText(DALMEMBR, st.dsRefs[0].member))
		}
		addAllocReturnTUs(prim)
		sortRequest(prim)

		extras := make([]*Request, 0, len(st.dsRefs)-1)
		concatNames := []string{st.ddName}
		for _, ref := range st.dsRefs[1:] {
			tmp, err := st.cfg.newDDName()
			if err != nil {
				return nil, err
			}
			ex := cloneRequestTUs(req)
			ex.Set(TUText(DALDDNAM, tmp))
			ex.Set(TUText(DALDSNAM, ref.name))
			if ref.member != "" {
				ex.Set(TUText(DALMEMBR, ref.member))
			} else {
				ex.Remove(DALMEMBR)
			}
			ex.Remove(DALRTDDN)
			ex.Remove(DALRTDSN)
			ex.Remove(DALRTVOL)
			ex.Remove(DALRTORG)
			sortRequest(ex)
			extras = append(extras, ex)
			concatNames = append(concatNames, tmp)
		}
		concat := &Request{Verb: VerbConcat}
		concat.Add(TUTexts(DCCDDNAM, concatNames...))
		sortRequest(concat)

		cmd.Requests = append([]*Request{prim}, extras...)
		cmd.Requests = append(cmd.Requests, concat)
		plan := &execPlan{
			kind:    planAllocConcat,
			primary: prim,
			extras:  extras,
			concat:  concat,
			reuse:   st.reuse,
			ddName:  st.ddName,
		}
		if st.reuse {
			plan.reuseFree = makeReuseFree(st.ddName)
		}
		cmd.plan = plan
		return cmd, nil
	}

	// Single request allocation (one data set, PATH, DUMMY, TERM, or SYSOUT).
	req.Set(TUText(DALDDNAM, st.ddName))
	if len(st.dsRefs) == 1 {
		req.Set(TUText(DALDSNAM, st.dsRefs[0].name))
		if st.dsRefs[0].member != "" {
			req.Set(TUText(DALMEMBR, st.dsRefs[0].member))
		}
	}
	if hasPath {
		req.Set(TUBytes(DALRTDDN, ebcSpaces(8)))
	} else {
		addAllocReturnTUs(req)
	}
	sortRequest(req)
	cmd.Requests = []*Request{req}
	plan := &execPlan{
		kind:    planSingle,
		primary: req,
		reuse:   st.reuse,
		ddName:  st.ddName,
	}
	if st.reuse {
		plan.reuseFree = makeReuseFree(st.ddName)
	}
	cmd.plan = plan
	return cmd, nil
}
