package dynalloc

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestBuildImageLayout(t *testing.T) {
	req := &Request{Verb: VerbAlloc, Flags1: FlagNOCNV}
	req.Add(TUText(DALDDNAM, "MYDD"), TUText(DALDSNAM, "A.B"), TUFlag(DALCYL))
	base := uint32(0x10000000)
	img, meta, err := buildImage(req, base)
	if err != nil {
		t.Fatal(err)
	}
	if len(img) != meta.size {
		t.Fatalf("len(img)=%d meta.size=%d", len(img), meta.size)
	}
	if meta.rbOff%4 != 0 || meta.rbxOff%4 != 0 || meta.tuplOff%4 != 0 || meta.dsaOff%4 != 0 {
		t.Errorf("misaligned offsets: rb=%d rbx=%d tupl=%d dsa=%d", meta.rbOff, meta.rbxOff, meta.tuplOff, meta.dsaOff)
	}
	for i, off := range meta.tuOffsets {
		if off%4 != 0 {
			t.Errorf("TU %d offset %d not 4-byte aligned", i, off)
		}
	}
	// S99RBP
	rbp := binary.BigEndian.Uint32(img[0:4])
	if rbp != 0x80000000|(base+uint32(meta.rbOff)) {
		t.Errorf("S99RBPTR = %#08x", rbp)
	}
	// S99RB
	rb := img[meta.rbOff : meta.rbOff+s99rbLen]
	if rb[0] != 20 || rb[1] != byte(VerbAlloc) {
		t.Errorf("RB len/verb = %d/%#x", rb[0], rb[1])
	}
	if flags := binary.BigEndian.Uint16(rb[2:4]); flags != FlagNOCNV {
		t.Errorf("flags1 = %#04x", flags)
	}
	if errc := binary.BigEndian.Uint16(rb[4:6]); errc != 0 {
		t.Errorf("error field pre-set %#x", errc)
	}
	if tupl := binary.BigEndian.Uint32(rb[8:12]); tupl != base+uint32(meta.tuplOff) {
		t.Errorf("S99TXTPP = %#08x", tupl)
	}
	if rbx := binary.BigEndian.Uint32(rb[12:16]); rbx != base+uint32(meta.rbxOff) {
		t.Errorf("S99S99X = %#08x", rbx)
	}
	// S99RBX
	rbx := img[meta.rbxOff : meta.rbxOff+s99rbxLen]
	if string(rbx[0:6]) != string(toEBCDIC("S99RBX")) {
		t.Errorf("S99EID = %x", rbx[0:6])
	}
	if rbx[6] != 1 {
		t.Errorf("S99EVER = %d", rbx[6])
	}
	// S99TUPL
	for i := range req.TextUnits {
		ptr := binary.BigEndian.Uint32(img[meta.tuplOff+4*i : meta.tuplOff+4*i+4])
		want := base + uint32(meta.tuOffsets[i])
		if i == len(req.TextUnits)-1 {
			want |= 0x80000000
		}
		if ptr != want {
			t.Errorf("TUPL[%d] = %#08x, want %#08x", i, ptr, want)
		}
	}
	// Encoded text unit 0: key 0001, num 1, len 4, MYDD in EBCDIC
	tuOff := meta.tuOffsets[0]
	if got := binary.BigEndian.Uint16(img[tuOff : tuOff+2]); got != DALDDNAM {
		t.Errorf("TU0 key = %#04x", got)
	}
	if got := binary.BigEndian.Uint16(img[tuOff+2 : tuOff+4]); got != 1 {
		t.Errorf("TU0 num = %d", got)
	}
	if got := binary.BigEndian.Uint16(img[tuOff+4 : tuOff+6]); got != 4 {
		t.Errorf("TU0 len = %d", got)
	}
	if got := fromEBCDIC(img[tuOff+6 : tuOff+10]); got != "MYDD" {
		t.Errorf("TU0 parm = %q", got)
	}
	// Flag TU has num 0 and only 4 bytes.
	flagOff := meta.tuOffsets[2]
	if got := binary.BigEndian.Uint16(img[flagOff+2 : flagOff+4]); got != 0 {
		t.Errorf("flag TU num = %d", got)
	}
}

func TestBuildImageRejectsHighBase(t *testing.T) {
	req := &Request{Verb: VerbAlloc}
	req.Add(TUFlag(DALDUMMY))
	if _, _, err := buildImage(req, 0x80000000); err == nil {
		t.Fatal("expected error for base >= 2GB")
	}
}

func TestParseResultReadback(t *testing.T) {
	req := &Request{Verb: VerbAlloc}
	req.Add(TUText(DALDDNAM, "MYDD"))
	req.Add(TUBytes(DALRTDDN, ebcSpaces(8)))
	req.Add(TUBytes(DALRTDSN, ebcSpaces(44)))
	req.Add(TUBytes(DALRTVOL, ebcSpaces(6)))
	req.Add(TUUint16(DALRTORG, 0))
	base := uint32(0x20000000)
	img, meta, err := buildImage(req, base)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate SVC output: rc=0, info=0x0010, SMS=0, InfoError 0.
	binary.BigEndian.PutUint16(img[meta.rbOff+6:meta.rbOff+8], 0x0010)
	// ddname copy "NEWDD" length 5
	ddOff := meta.tuOffsets[1]
	binary.BigEndian.PutUint16(img[ddOff+4:ddOff+6], 5)
	copy(img[ddOff+6:ddOff+11], toEBCDIC("NEWDD"))
	dsOff := meta.tuOffsets[2]
	binary.BigEndian.PutUint16(img[dsOff+4:dsOff+6], 9)
	copy(img[dsOff+6:dsOff+15], toEBCDIC("USER1.DSN"))
	volOff := meta.tuOffsets[3]
	binary.BigEndian.PutUint16(img[volOff+4:volOff+6], 6)
	copy(img[volOff+6:volOff+12], toEBCDIC("VOL123"))
	orgOff := meta.tuOffsets[4]
	copy(img[orgOff+6:orgOff+8], []byte{0x40, 0x00})

	res := parseResult(req, img, meta, 0)
	if res.ReturnCode != 0 || res.Info != 0x0010 || res.Error != 0 {
		t.Errorf("rc/info/error = %d/%#x/%#x", res.ReturnCode, res.Info, res.Error)
	}
	if res.DDName != "NEWDD" || res.DSName != "USER1.DSN" || res.Volume != "VOL123" || res.DSOrg != 0x4000 {
		t.Errorf("return values: %+v", res)
	}
}

func TestParseResultError(t *testing.T) {
	req := &Request{Verb: VerbUnalloc}
	req.Add(TUText(DUNDDNAM, "X"))
	img, meta, err := buildImage(req, 0x30000000)
	if err != nil {
		t.Fatal(err)
	}
	binary.BigEndian.PutUint16(img[meta.rbOff+4:meta.rbOff+6], 0x0210)
	binary.BigEndian.PutUint16(img[meta.rbOff+6:meta.rbOff+8], 0x0001)
	binary.BigEndian.PutUint32(img[meta.rbxOff+32:meta.rbxOff+36], 0x00001234)
	res := parseResult(req, img, meta, 4)
	if res.ReturnCode != 4 || res.Error != 0x0210 || res.Info != 1 || res.SMSError != 0x1234 {
		t.Errorf("result = %+v", res)
	}
	if res.OK() {
		t.Error("OK() must be false")
	}
	se := &SVC99Error{ReturnCode: res.ReturnCode, ErrorCode: res.Error, Info: res.Info, SMSError: res.SMSError}
	if se.Error() == "" {
		t.Error("empty error string")
	}
	if !errors.Is(ErrUnsupported, ErrUnsupported) {
		t.Error("sanity")
	}
}
