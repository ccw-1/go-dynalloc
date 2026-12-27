//go:build zos

package dynalloc

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestSVC99DummyAllocFree(t *testing.T) {
	res, err := DD("alloc fi(SVC99T1) dummy")
	if err != nil {
		t.Fatalf("alloc dummy failed: %v (result %+v)", err, res)
	}
	t.Logf("alloc dummy result: %+v", res)
	if !res.OK() {
		t.Fatalf("alloc dummy result not OK: %+v", res)
	}
	if res.DDName != "SVC99T1" {
		t.Errorf("returned ddname = %q, want SVC99T1", res.DDName)
	}
	res2, err := DD("free fi(SVC99T1)")
	if err != nil {
		t.Fatalf("free dummy failed: %v (result %+v)", err, res2)
	}
	t.Logf("free dummy result: %+v", res2)
}

func TestSVC99RealAllocFree(t *testing.T) {
	name := fmt.Sprintf("CCW.SVC99T.T%05d", time.Now().Unix()%100000)
	cmd := fmt.Sprintf("alloc fi(SVC99T2) da('%s') space(1,1) trk recfm(f,b) lrecl(80) blksize(800) new", name)
	res, err := DD(cmd)
	if err != nil {
		t.Fatalf("alloc %s failed: %v (result %+v)", name, err, res)
	}
	t.Logf("alloc result: %+v", res)
	if res.DDName != "SVC99T2" {
		t.Errorf("returned ddname = %q", res.DDName)
	}
	fres, err := DD("free fi(SVC99T2) delete")
	if err != nil {
		t.Fatalf("free failed: %v (result %+v)", err, fres)
	}
	t.Logf("free result: %+v", fres)
}

func TestSVC99Failure(t *testing.T) {
	res, err := DD("alloc fi(SVC99T3) da('CCW.SVC99T.NOSUCH') old")
	if err == nil {
		t.Fatalf("expected error allocating missing data set, got %+v", res)
	}
	t.Logf("expected failure: %v (result %+v)", err, res)
	if res == nil {
		t.Fatalf("expected a result with error codes")
	}
	if res.Error == 0 && res.ReturnCode == 0 {
		t.Errorf("expected nonzero error or return code: %+v", res)
	}
}

func uniqueDSN(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("CCW.SVC99T.T%06d", time.Now().UnixNano()%1000000)
}

func deleteDSN(t *testing.T, name string) {
	t.Helper()
	if res, err := DD(fmt.Sprintf("alloc fi(DELDD) da('%s') old", name)); err == nil && res != nil {
		_, _ = DD("free fi(DELDD) delete")
	}
}

func TestSVC99TempNew(t *testing.T) {
	res, err := DD("alloc fi(SVC99T4) lrecl(80) blksize(800) recfm(f,b) space(1,1) trk new")
	if err != nil {
		t.Fatalf("temp new failed: %v (%+v)", err, res)
	}
	t.Logf("temp new result: %+v", res)
	if _, err := DD("free fi(SVC99T4)"); err != nil {
		t.Fatalf("temp free failed: %v", err)
	}
}

func TestSVC99AutoDDName(t *testing.T) {
	name := uniqueDSN(t)
	defer deleteDSN(t, name)
	cmd := fmt.Sprintf("alloc da('%s') new space(1,1) trk recfm(f,b) lrecl(80) blksize(800)", name)
	res, err := DD(cmd)
	if err != nil {
		t.Fatalf("auto dd alloc failed: %v (%+v)", err, res)
	}
	t.Logf("auto dd alloc result: %+v", res)
	if res.DDName == "" {
		t.Fatalf("no auto ddname returned")
	}
	if _, err := DD(fmt.Sprintf("free fi(%s) delete", res.DDName)); err != nil {
		t.Fatalf("auto dd free failed: %v", err)
	}
}

func TestSVC99MultiConcat(t *testing.T) {
	a := uniqueDSN(t)
	b := uniqueDSN(t)
	defer deleteDSN(t, a)
	defer deleteDSN(t, b)
	for i, name := range []string{a, b} {
		dd := fmt.Sprintf("QA%d", i)
		cmd := fmt.Sprintf("alloc fi(%s) da('%s') new space(1,1) trk recfm(f,b) lrecl(80) blksize(800)", dd, name)
		if res, err := DD(cmd); err != nil {
			t.Fatalf("create %s failed: %v (%+v)", name, err, res)
		}
		if _, err := DD("free fi(" + dd + ")"); err != nil {
			t.Fatalf("free %s failed: %v", dd, err)
		}
	}
	cmd := fmt.Sprintf("alloc fi(QC) da('%s','%s') shr", a, b)
	res, err := DD(cmd)
	if err != nil {
		t.Fatalf("concat alloc failed: %v (%+v)", err, res)
	}
	t.Logf("concat alloc result: %+v", res)
	if res.DDName != "QC" {
		t.Errorf("concat ddname = %q, want QC", res.DDName)
	}
	if _, err := DD("free fi(QC)"); err != nil {
		t.Fatalf("free concat failed: %v", err)
	}
}

func TestSVC99Reuse(t *testing.T) {
	a := uniqueDSN(t)
	b := uniqueDSN(t)
	defer deleteDSN(t, a)
	defer deleteDSN(t, b)
	for i, name := range []string{a, b} {
		dd := fmt.Sprintf("QR%d", i)
		cmd := fmt.Sprintf("alloc fi(%s) da('%s') new space(1,1) trk recfm(f,b) lrecl(80) blksize(800)", dd, name)
		if res, err := DD(cmd); err != nil {
			t.Fatalf("create %s failed: %v (%+v)", name, err, res)
		}
		if _, err := DD("free fi(" + dd + ")"); err != nil {
			t.Fatalf("free %s failed: %v", dd, err)
		}
	}
	if res, err := DD(fmt.Sprintf("alloc fi(RQ) da('%s') shr", a)); err != nil {
		t.Fatalf("first reuse alloc failed: %v (%+v)", err, res)
	}
	res, err := DD(fmt.Sprintf("alloc fi(RQ) da('%s') shr reuse", b))
	if err != nil {
		t.Fatalf("second reuse alloc failed: %v (%+v)", err, res)
	}
	t.Logf("reuse result: %+v", res)
	if _, err := DD("free fi(RQ)"); err != nil {
		t.Fatalf("free reuse dd failed: %v", err)
	}
}

func TestSVC99FreeByDSN(t *testing.T) {
	name := uniqueDSN(t)
	defer deleteDSN(t, name)
	cmd := fmt.Sprintf("alloc fi(QF) da('%s') new space(1,1) trk recfm(f,b) lrecl(80) blksize(800)", name)
	if res, err := DD(cmd); err != nil {
		t.Fatalf("alloc failed: %v (%+v)", err, res)
	}
	res, err := DD(fmt.Sprintf("free dataset('%s')", name))
	if err != nil {
		t.Fatalf("free by dsname failed: %v (%+v)", err, res)
	}
}

func TestSVC99FreeAll(t *testing.T) {
	for _, dd := range []string{"SVC99FA1", "SVC99FA2"} {
		if res, err := DD("alloc fi(" + dd + ") dummy"); err != nil {
			t.Fatalf("alloc %s failed: %v (%+v)", dd, err, res)
		}
	}
	res, err := DD("free all")
	if err != nil {
		t.Fatalf("free all failed: %v (%+v)", err, res)
	}
	t.Logf("free all result: %+v", res)
	if len(res.Sub) < 2 {
		t.Errorf("free all freed %d entries, want at least 2", len(res.Sub))
	}
	for i, r := range res.Sub {
		if !r.OK() {
			t.Errorf("free all sub[%d] not OK: %+v", i, r)
		}
	}
	if _, err := DD("free fi(SVC99FA1)"); err == nil {
		t.Error("SVC99FA1 still allocated after FREE ALL")
	}
}

func TestSVC99Path(t *testing.T) {
	path := fmt.Sprintf("/tmp/dynalloc%d", time.Now().UnixNano()%1000000)
	defer os.Remove(path)
	cmd := fmt.Sprintf("alloc fi(SVC99P) path('%s') pathopts(owronly,ocreat,oexcl,otrunc) pathmode(sirusr,siwus) pathdisp(keep,delete) filedata(binary)", path)
	res, err := DD(cmd)
	if err != nil {
		t.Fatalf("path alloc failed: %v (%+v)", err, res)
	}
	t.Logf("path alloc result: %+v", res)
	if res.DDName != "SVC99P" {
		t.Errorf("path ddname = %q", res.DDName)
	}
	if st, serr := os.Stat(path); serr != nil {
		t.Errorf("path %s does not exist after allocation: %v", path, serr)
	} else {
		t.Logf("created file mode %v size %d", st.Mode(), st.Size())
	}
	fres, err := DD("free fi(SVC99P) pathdisp(delete)")
	if err != nil {
		t.Fatalf("path free failed: %v (%+v)", err, fres)
	}
	if _, err := os.Stat(path); err == nil {
		os.Remove(path)
		t.Errorf("file %s still exists after FREE with PATHDISP(DELETE)", path)
	}
}
