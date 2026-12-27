package dynalloc

import (
	"strings"
	"testing"
)

func fixedName(prefix string) Option {
	n := 0
	return WithDDNameGenerator(func() string {
		n++
		return prefix + strings.Repeat("X", 0) + string(rune('0'+n))
	})
}

func parseTest(t *testing.T, input string, opts ...Option) *Command {
	t.Helper()
	cmd, err := Parse(input, opts...)
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", input, err)
	}
	return cmd
}

func reqTU(t *testing.T, req *Request, key uint16) TextUnit {
	t.Helper()
	tu, ok := req.Find(key)
	if !ok {
		t.Fatalf("request has no text unit %#04x; units: %v", key, req.TextUnits)
	}
	return tu
}

func wantText(t *testing.T, req *Request, key uint16, want string) {
	t.Helper()
	tu := reqTU(t, req, key)
	if got := tu.Text(); got != want {
		t.Errorf("TU %#04x text = %q, want %q", key, got, want)
	}
}

func wantByte(t *testing.T, req *Request, key uint16, want byte) {
	t.Helper()
	tu := reqTU(t, req, key)
	if len(tu.Params) != 1 || len(tu.Params[0]) != 1 {
		t.Fatalf("TU %#04x = %v, want single byte", key, tu)
	}
	if got := tu.Params[0][0]; got != want {
		t.Errorf("TU %#04x = %#02x, want %#02x", key, got, want)
	}
}

func wantUint(t *testing.T, req *Request, key uint16, want uint64) {
	t.Helper()
	tu := reqTU(t, req, key)
	if got := tu.Uint(); got != want {
		t.Errorf("TU %#04x = %d (%x), want %d (%x)", key, got, got, want, want)
	}
}

func wantFlag(t *testing.T, req *Request, key uint16) {
	t.Helper()
	tu := reqTU(t, req, key)
	if len(tu.Params) != 0 {
		t.Errorf("TU %#04x = %v, want flag with no parameters", key, tu)
	}
}

func TestUserExample(t *testing.T) {
	cmd := parseTest(t, "allocate da('ccw999.dumps') space(1200,50) cyl RECFM(F,B,S) lrecl(4160) blksize(4160) storclas(DUMPS) new", fixedName("TMPDD00"))
	if len(cmd.Requests) != 1 {
		t.Fatalf("got %d requests, want 1", len(cmd.Requests))
	}
	req := cmd.Requests[0]
	if req.Verb != VerbAlloc {
		t.Fatalf("verb = %#x, want alloc", req.Verb)
	}
	if cmd.plan.ddName != "TMPDD001" {
		t.Errorf("ddName = %q", cmd.plan.ddName)
	}
	wantText(t, req, DALDDNAM, "TMPDD001")
	wantText(t, req, DALDSNAM, "CCW999.DUMPS")
	wantUint(t, req, DALPRIME, 1200)
	wantUint(t, req, DALSECND, 50)
	wantFlag(t, req, DALCYL)
	wantByte(t, req, DALRECFM, 0x98) // F|B|S
	wantUint(t, req, DALLRECL, 4160)
	wantUint(t, req, DALBLKSZ, 4160)
	wantText(t, req, DALSTCL, "DUMPS")
	wantByte(t, req, DALSTATS, StatusNew)
	wantByte(t, req, DALNDISP, DispCatlg)
	wantByte(t, req, DALCDISP, DispCatlg)
	for _, key := range []uint16{DALRTDDN, DALRTDSN, DALRTVOL, DALRTORG} {
		if _, ok := req.Find(key); !ok {
			t.Errorf("missing return text unit %#04x", key)
		}
	}
	if _, ok := req.Find(DALBLKLN); ok {
		t.Errorf("unexpected DALBLKLN with CYL")
	}
}

func TestAliasesReuseAndAbbrev(t *testing.T) {
	cmd := parseTest(t, "alloc f(x) da(sys1.maclib) shr reuse")
	req := cmd.Requests[0]
	wantText(t, req, DALDDNAM, "X")
	wantText(t, req, DALDSNAM, "SYS1.MACLIB")
	wantByte(t, req, DALSTATS, StatusShr)
	wantByte(t, req, DALNDISP, DispKeep)
	if !cmd.plan.reuse {
		t.Error("plan.reuse is false")
	}
	if cmd.plan.reuseFree == nil {
		t.Fatal("reuseFree is nil")
	}
	wantText(t, cmd.plan.reuseFree, DUNDDNAM, "X")
	wantFlag(t, cmd.plan.reuseFree, DUNUNALC)
}

func TestPrefixAndQuoting(t *testing.T) {
	cmd := parseTest(t, "alloc fi(*) da(my.data) new", WithPrefix("USER1"))
	wantText(t, cmd.Requests[0], DALDSNAM, "USER1.MY.DATA")
	cmd = parseTest(t, "alloc fi(*) da('my.data') new", WithPrefix("USER1"))
	wantText(t, cmd.Requests[0], DALDSNAM, "MY.DATA")
}

func TestMemberAndOld(t *testing.T) {
	cmd := parseTest(t, "alloc da('user1.data(mem1)') old")
	req := cmd.Requests[0]
	wantText(t, req, DALDSNAM, "USER1.DATA")
	wantText(t, req, DALMEMBR, "MEM1")
	wantByte(t, req, DALSTATS, StatusOld)
	wantByte(t, req, DALNDISP, DispKeep)
}

func TestPDSAllocation(t *testing.T) {
	cmd := parseTest(t, "alloc da(ex2.data) dsorg(po) block(200) space(10,10) lrecl(100) blksize(200) dir(2) recfm(f,b) new")
	req := cmd.Requests[0]
	wantUint(t, req, DALDSORG, uint64(DSOrgPO16))
	wantUint(t, req, DALBLKLN, 200)
	wantUint(t, req, DALPRIME, 10)
	wantUint(t, req, DALSECND, 10)
	wantUint(t, req, DALLRECL, 100)
	wantUint(t, req, DALBLKSZ, 200)
	wantUint(t, req, DALDIR, 2)
	wantByte(t, req, DALRECFM, RecFM_F|RecFM_B)
	wantByte(t, req, DALSTATS, StatusNew)
}

func TestReport2Example(t *testing.T) {
	cmd := parseTest(t, "alloc ds('k9345p.report2') new dsorg(ps) recfm(f,b,a) lrecl(133) avblock(133) avgrec(u) space(5000,500) release")
	req := cmd.Requests[0]
	wantText(t, req, DALDSNAM, "K9345P.REPORT2")
	wantUint(t, req, DALDSORG, uint64(DSOrgPS16))
	wantByte(t, req, DALRECFM, RecFM_F|RecFM_B|RecFM_A)
	wantUint(t, req, DALLRECL, 133)
	wantUint(t, req, DALBLKLN, 133)
	wantByte(t, req, DALAVGR, AvgrU)
	wantUint(t, req, DALPRIME, 5000)
	wantUint(t, req, DALSECND, 500)
	wantFlag(t, req, DALRLSE)
}

func TestSysout(t *testing.T) {
	cmd := parseTest(t, "alloc f(sysprint) sysout(a) dest(newyork.liberty) hold spin(unalloc) segment(500) copies(2)")
	req := cmd.Requests[0]
	wantText(t, req, DALSYSOU, "A")
	wantText(t, req, DALSUSER, "NEWYORK")
	wantText(t, req, DALUSRID, "LIBERTY")
	wantFlag(t, req, DALSHOLD)
	wantByte(t, req, DALSPIN, SpinUnalloc)
	wantUint(t, req, DALSEGM, 500)
	wantByte(t, req, DALCOPYS, 2)
	if _, ok := req.Find(DALSTATS); ok {
		t.Error("SYSOUT must not carry DALSTATS")
	}
	if _, ok := req.Find(DALNDISP); ok {
		t.Error("SYSOUT must not carry DALNDISP")
	}
}

func TestDefaultSysoutFromCopies(t *testing.T) {
	cmd := parseTest(t, "alloc fi(out) copies(3)")
	req := cmd.Requests[0]
	wantFlag(t, req, DALSYSOU)
	wantByte(t, req, DALCOPYS, 3)
	if _, ok := req.Find(DALSTATS); ok {
		t.Error("default SYSOUT should not carry DALSTATS")
	}
}

func TestTerminal(t *testing.T) {
	cmd := parseTest(t, "allocate da(*) file(ft01f001)")
	req := cmd.Requests[0]
	wantFlag(t, req, DALTERM)
	wantText(t, req, DALDDNAM, "FT01F001")
	if _, ok := req.Find(DALSTATS); ok {
		t.Error("terminal allocation should not carry DALSTATS")
	}
	if _, ok := req.Find(DALNDISP); ok {
		t.Error("terminal allocation should not carry DALNDISP")
	}
}

func TestDummy(t *testing.T) {
	cmd := parseTest(t, "alloc fi(dd1) dummy")
	req := cmd.Requests[0]
	wantFlag(t, req, DALDUMMY)
	wantText(t, req, DALDDNAM, "DD1")
}

func TestPath(t *testing.T) {
	cmd := parseTest(t, "alloc fi(f) path('/u/User/file.dbp') pathdisp(keep,delete) pathmode(sirusr,siwusr) pathopts(ordwr,ocreat) filedata(text)")
	req := cmd.Requests[0]
	wantText(t, req, DALPATH, "/u/User/file.dbp")
	wantByte(t, req, DALPNDS, DispKeep)
	wantByte(t, req, DALPCDS, DispDelete)
	wantUint(t, req, DALPMDE, uint64(PathModeSIRUSR|PathModeSIWUSR))
	wantUint(t, req, DALPOPT, uint64(PathOptORdwr|PathOptOCreat))
	wantByte(t, req, DALFDAT, FileDataText)
	if _, ok := req.Find(DALSTATS); ok {
		t.Error("PATH should not carry DALSTATS")
	}
}

func TestLastStatusWins(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) old new")
	wantByte(t, cmd.Requests[0], DALSTATS, StatusNew)
	cmd = parseTest(t, "alloc fi(x) da(a.b) new shr")
	wantByte(t, cmd.Requests[0], DALSTATS, StatusShr)
}

func TestMultiDataSetConcat(t *testing.T) {
	cmd := parseTest(t, "alloc file(sysproc) dataset(a.clist,b.clist,c.clist) shr reuse", fixedName("TMPDD00"))
	if len(cmd.Requests) != 4 {
		t.Fatalf("got %d requests, want 4", len(cmd.Requests))
	}
	if cmd.Requests[0].Verb != VerbAlloc || cmd.Requests[1].Verb != VerbAlloc || cmd.Requests[2].Verb != VerbAlloc || cmd.Requests[3].Verb != VerbConcat {
		t.Fatalf("unexpected verbs: %v %v %v %v", cmd.Requests[0].Verb, cmd.Requests[1].Verb, cmd.Requests[2].Verb, cmd.Requests[3].Verb)
	}
	wantText(t, cmd.Requests[0], DALDDNAM, "SYSPROC")
	wantText(t, cmd.Requests[0], DALDSNAM, "A.CLIST")
	wantText(t, cmd.Requests[1], DALDDNAM, "TMPDD001")
	wantText(t, cmd.Requests[1], DALDSNAM, "B.CLIST")
	wantText(t, cmd.Requests[2], DALDDNAM, "TMPDD002")
	wantText(t, cmd.Requests[2], DALDSNAM, "C.CLIST")
	concat := cmd.Requests[3]
	tu := reqTU(t, concat, DCCDDNAM)
	if len(tu.Params) != 3 {
		t.Fatalf("concat got %d ddnames, want 3", len(tu.Params))
	}
	for i, want := range []string{"SYSPROC", "TMPDD001", "TMPDD002"} {
		if got := fromEBCDIC(tu.Params[i]); got != want {
			t.Errorf("concat[%d] = %q, want %q", i, got, want)
		}
	}
}

func TestFree(t *testing.T) {
	cmd := parseTest(t, "free file(sysut1,sysut3) delete sysout(b)")
	if len(cmd.Requests) != 2 {
		t.Fatalf("got %d free requests, want 2", len(cmd.Requests))
	}
	for i, want := range []string{"SYSUT1", "SYSUT3"} {
		req := cmd.Requests[i]
		if req.Verb != VerbUnalloc {
			t.Errorf("verb = %#x", req.Verb)
		}
		wantText(t, req, DUNDDNAM, want)
		wantByte(t, req, DUNOVDSP, DispDelete)
		wantText(t, req, DUNOVCLS, "B")
		wantFlag(t, req, DUNUNALC)
	}
}

func TestFreeDatasetList(t *testing.T) {
	cmd := parseTest(t, "free dataset(pb99cy.asm,firstqtr.data,'may.desk.msg')", WithPrefix("USER1"))
	if len(cmd.Requests) != 3 {
		t.Fatalf("got %d requests, want 3", len(cmd.Requests))
	}
	wantText(t, cmd.Requests[0], DUNDSNAM, "USER1.PB99CY.ASM")
	wantText(t, cmd.Requests[1], DUNDSNAM, "USER1.FIRSTQTR.DATA")
	wantText(t, cmd.Requests[2], DUNDSNAM, "MAY.DESK.MSG")
}

func TestFreeAllPlan(t *testing.T) {
	cmd := parseTest(t, "free all")
	if cmd.plan == nil || cmd.plan.kind != planFreeAll {
		t.Fatalf("FREE ALL plan = %+v", cmd.plan)
	}
	if _, err := Parse("free all fi(x)"); err == nil {
		t.Error("FREE ALL with FILE should fail")
	}
}

func TestCommentsAndSpacing(t *testing.T) {
	cmd := parseTest(t, " alloc /* hi */ fi( x ) da( 'a.b' ) /* tail", fixedName("TMPDD00"))
	wantText(t, cmd.Requests[0], DALDDNAM, "X")
	wantText(t, cmd.Requests[0], DALDSNAM, "A.B")
}

func TestParseErrors(t *testing.T) {
	cases := []string{
		"alloc fi(x) bogus(1)",
		"alloc d(x)",
		"alloc fi(x) da('unterminated) new",
		"alloc fi(x) da(a.b) recfm(Z) new",
		"alloc fi(x) path('/x') new",
		"alloc fi(x) space(1,2)",
		"free file(x) unknown",
	}
	for _, c := range cases {
		if _, err := Parse(c); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", c)
		}
	}
}
