package dynalloc

import "testing"

func TestManualExamplesParse(t *testing.T) {
	cmds := []string{
		"alloc da(*) file(ft01f001)",
		"alloc da(input.data) old",
		"alloc dataset('sys1.ptimac.am') file(syslib) volume(b99rs2) shr",
		"alloc da(new.data) like(model.data)",
		"alloc da(new2.data) space(10,5) tracks like(model.data)",
		"alloc da(ex1.data) dsorg(ps) space(2,0) tracks lrecl(80) blksize(8000) recfm(f,b) new",
		"alloc da(ex2.data) dsorg(po) block(200) space(10,10) lrecl(100) blksize(200) dir(2) recfm(f,b) new",
		"alloc da(ex3.data) block(800) lrecl(80) dsorg(ps) recfm(f,b) new",
		"alloc file(output) sysout fcb(std1) copies(10)",
		"alloc da(tape2.data) unit(3490) label(sl) position(1) volume(tapev2) protect new",
		"alloc da(disk.data) dsorg(ps) space(2,0) tracks lrecl(80) blksize(8000) recfm(f,b) protect new",
		"alloc file(sysproc) dataset(a.clist,b.clist,c.clist) shr reuse",
		"alloc f(payroll) sysout forms(chek) outdes(printer1)",
		"alloc f(reporta) sysout writer(ourwrit) outdes(descript)",
		"alloc f(reportb) sysout ucs(goth) outdes(descript)",
		"alloc f(sysprint) sysout spin(unalloc)",
		"alloc f(sysprint) sysout da(*) segment(500)",
		"alloc f(freedom) sysout dest(newyork.liberty)",
		"alloc da('sms.pds.obj') new dataclas(obj) storclas(standard) mgmtclas(tso)",
		"alloc ds('k9345p.report2') new dsorg(ps) recfm(f,b,a) lrecl(133) avblock(133) avgrec(u) space(5000,500) release",
		"alloc path('/u/userid/file.dbp') pathdisp(keep,keep) pathmode(sirusr,siwusr,sixusr) pathopts(ordwr,ocreat) filedata(binary)",
		"alloc f(sysin) altfile(inputdd2) reuse", // unsupported operand should still be rejected; excluded below
	}
	// altfile is intentionally rejected; drop it from the parse-success list.
	cmds = cmds[:len(cmds)-1]
	for _, c := range cmds {
		if _, err := Parse(c); err != nil {
			t.Errorf("Parse(%q) failed: %v", c, err)
		}
	}
	// Unsupported TSO-only operands fail clearly.
	if _, err := Parse("alloc f(sysin) altfile(inputdd2) reuse"); err == nil {
		t.Error("ALTFILE should be rejected")
	}
}

func TestTempNew(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) lrecl(80) blksize(800) recfm(f,b) space(1,1) trk new")
	req := cmd.Requests[0]
	wantByte(t, req, DALSTATS, StatusNew)
	wantByte(t, req, DALNDISP, DispDelete)
	wantByte(t, req, DALCDISP, DispDelete)
	if _, ok := req.Find(DALDSNAM); ok {
		t.Error("temporary allocation must not have DALDSNAM")
	}
}

func TestVolumesAndUnits(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) unit(sysda) vol(vol001,vol002) vseq(2) maxvol(5) ucount(2) private label(sl) accode(z) position(3) protect new")
	req := cmd.Requests[0]
	wantText(t, req, DALUNIT, "SYSDA")
	tu := reqTU(t, req, DALVLSER)
	if len(tu.Params) != 2 {
		t.Fatalf("DALVLSER params = %d", len(tu.Params))
	}
	if fromEBCDIC(tu.Params[0]) != "VOL001" || fromEBCDIC(tu.Params[1]) != "VOL002" {
		t.Errorf("volumes = %q %q", fromEBCDIC(tu.Params[0]), fromEBCDIC(tu.Params[1]))
	}
	wantUint(t, req, DALVLSEQ, 2)
	wantByte(t, req, DALVLCNT, 5)
	wantByte(t, req, DALUNCNT, 2)
	wantFlag(t, req, DALPRIVT)
	wantByte(t, req, DALLABEL, LabelSL)
	wantText(t, req, DALACODE, "Z")
	wantUint(t, req, DALDSSEQ, 3)
	wantFlag(t, req, DALPROT)
}

func TestVolumeRef(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) vol(ref=model.dsn) new")
	wantText(t, cmd.Requests[0], DALVLRDS, "MODEL.DSN")
}

func TestTapeAndDCB(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl expdt(2025/123) bfaln(d) bftek(s) eropt(skp) optcd(b,z) bufno(2) bufl(800) ncp(2) diagNs(trace) limct(100) bufoff(l) den(3) keylen(8) keyoff(12)")
	req := cmd.Requests[0]
	wantText(t, req, DALEXPDL, "2025123")
	wantByte(t, req, DALBFALN, BFAlnDouble)
	wantByte(t, req, DALBFTEK, BFTekSimple)
	wantByte(t, req, DALEROPT, ErOptSKP)
	wantByte(t, req, DALOPTCD, 0x44) // B(0x40)|Z(0x04)
	wantByte(t, req, DALBUFNO, 2)
	wantUint(t, req, DALBUFL, 800)
	wantByte(t, req, DALNCP, 2)
	wantFlag(t, req, DALDIAGN)
	wantUint(t, req, DALLIMCT, 100)
	wantByte(t, req, DALBUFOF, 0x80)
	wantByte(t, req, DALDEN, Den1600)
	wantByte(t, req, DALKYLEN, 8)
	wantUint(t, req, DALKEYO, 12)
}

func TestExpdtRetpd(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl expdt(25001)")
	wantText(t, cmd.Requests[0], DALEXPDT, "25001")
	cmd = parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl retpd(10)")
	req := cmd.Requests[0]
	tu := reqTU(t, req, DALRETPD)
	if len(tu.Params[0]) != 2 || tu.Uint() != 10 {
		t.Errorf("RETPD = %x", tu.Params[0])
	}
	cmd = parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl retpd(93000)")
	tu = reqTU(t, cmd.Requests[0], DALRETPD)
	if len(tu.Params[0]) != 3 || tu.Uint() != 93000 {
		t.Errorf("RETPD large = %x", tu.Params[0])
	}
}

func TestSizeSuffixes(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl lrecl(80K)")
	req := cmd.Requests[0]
	wantUint(t, req, DALLRECL, 80)
	wantFlag(t, req, DALLRECK)
	cmd = parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl blksize(2M)")
	req = cmd.Requests[0]
	wantUint(t, req, DALBLKSZ, 2)
	wantFlag(t, req, DALMEG)
	cmd = parseTest(t, "alloc fi(x) da(a.b) new space(1,1) cyl lrecl(X)")
	wantUint(t, cmd.Requests[0], DALLRECL, 0x8000)
}

func TestDSNTypes(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) new dsnType((library,2))")
	req := cmd.Requests[0]
	wantByte(t, req, DALDSNT, DSNTypeLibrary)
	wantByte(t, req, DALDSNV, 2)
	cmd = parseTest(t, "alloc fi(x) da(a.b) new dsnType(extreq,1)")
	req = cmd.Requests[0]
	wantByte(t, req, DALDSNT, DSNTypeExtReq)
	wantByte(t, req, DALDSNV, 1)
}

func TestLikeAndSecmodelAndMisc(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) da(a.b) like(model.dsn)")
	wantText(t, cmd.Requests[0], DALLIKE, "MODEL.DSN")
	wantByte(t, cmd.Requests[0], DALSTATS, StatusNew)

	cmd = parseTest(t, "alloc fi(x) da(a.b) new secmodel(profile,generic)")
	tu := reqTU(t, cmd.Requests[0], DALSECM)
	if len(tu.Params) != 2 || fromEBCDIC(tu.Params[0]) != "PROFILE" || tu.Params[1][0] != 0x80 {
		t.Errorf("SECMODEL = %v", tu)
	}
	cmd = parseTest(t, "alloc fi(x) da(a.b) new secmodel(profile)")
	tu = reqTU(t, cmd.Requests[0], DALSECM)
	if len(tu.Params) != 1 || fromEBCDIC(tu.Params[0]) != "PROFILE" {
		t.Errorf("SECMODEL = %v", tu)
	}
}

func TestPathKeywords(t *testing.T) {
	cmd := parseTest(t, "alloc fi(x) path('/tmp/Abc') pathopts(owronly,ocreat,oexcl,otrunc) pathmode(sirwxu,sirgrp) pathdisp(,delete) dsnType(pipe)")
	req := cmd.Requests[0]
	wantUint(t, req, DALPOPT, uint64(PathOptOWronly|PathOptOCreat|PathOptOExcl|PathOptOTrunc))
	wantUint(t, req, DALPMDE, uint64(PathModeSIRWXU|PathModeSIRGRP))
	wantByte(t, req, DALPCDS, DispDelete)
	if _, ok := req.Find(DALPNDS); ok {
		t.Error("empty PATHDISP normal should not be emitted")
	}
	wantByte(t, req, DALDSNT, DSNTypePipe)
}
