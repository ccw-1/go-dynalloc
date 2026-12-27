package dynalloc

import (
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	s99rbLen  = 20
	s99rbxLen = 36
	dsaLen    = 72 // 18-fullword OS save area for the SVC 99 routine
)

// imageMeta describes the offsets inside the below-the-bar SVC 99 image.
type imageMeta struct {
	base      uint32
	rbOff     int
	rbxOff    int
	tuplOff   int
	dsaOff    int
	tuOffsets []int
	size      int
}

func align4(n int) int { return (n + 3) &^ 3 }

// layoutSize returns the total image size, including the save area.
func layoutSize(req *Request) int {
	off := 0
	off += 4         // S99RBP
	off += s99rbLen  // S99RB
	off += s99rbxLen // S99RBX
	off = align4(off)
	off += 4 * len(req.TextUnits) // S99TUPL
	for _, tu := range req.TextUnits {
		off = align4(off)
		off += tu.encodedSize()
	}
	off = align4(off)
	off += dsaLen
	return align4(off)
}

func putU16(b []byte, off int, v uint16) { binary.BigEndian.PutUint16(b[off:off+2], v) }
func putU32(b []byte, off int, v uint32) { binary.BigEndian.PutUint32(b[off:off+4], v) }
func getU16(b []byte, off int) uint16    { return binary.BigEndian.Uint16(b[off : off+2]) }
func getU32(b []byte, off int) uint32    { return binary.BigEndian.Uint32(b[off : off+4]) }

func addr31(base uint32, off int) (uint32, error) {
	if base >= 0x80000000 {
		return 0, fmt.Errorf("dynalloc: base address %#08x is not below 2 GB", base)
	}
	a := uint64(base) + uint64(off)
	if a >= 0x80000000 {
		return 0, fmt.Errorf("dynalloc: SVC 99 image offset %#x lands at %#x, not below 2 GB", off, a)
	}
	return uint32(a), nil
}

// buildImage lays out the SVC 99 request block, request block extension,
// text unit pointer list, text units, and save area for the given base
// address. Every pointer field is a four-byte big-endian 31-bit address.
func buildImage(req *Request, base uint32) ([]byte, *imageMeta, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, err
	}
	meta := &imageMeta{
		base:      base,
		tuOffsets: make([]int, len(req.TextUnits)),
		size:      layoutSize(req),
	}
	img := make([]byte, meta.size)

	off := 0
	rbpOff := off
	off += 4
	meta.rbOff = off
	off += s99rbLen
	meta.rbxOff = off
	off += s99rbxLen
	off = align4(off)
	meta.tuplOff = off
	off += 4 * len(req.TextUnits)
	for i, tu := range req.TextUnits {
		off = align4(off)
		meta.tuOffsets[i] = off
		if err := tu.encode(img[off : off+tu.encodedSize()]); err != nil {
			return nil, nil, err
		}
		off += tu.encodedSize()
	}
	off = align4(off)
	meta.dsaOff = off
	off += dsaLen
	if off != meta.size {
		return nil, nil, fmt.Errorf("dynalloc: internal layout size mismatch (%d != %d)", off, meta.size)
	}

	// S99RBP: fullword containing the S99RB address with the high bit on.
	rbAddr, err := addr31(base, meta.rbOff)
	if err != nil {
		return nil, nil, err
	}
	putU32(img, rbpOff, rbAddr|0x80000000)

	// S99RB.
	img[meta.rbOff] = s99rbLen
	img[meta.rbOff+1] = byte(req.Verb)
	putU16(img, meta.rbOff+2, req.Flags1)
	// S99ERROR (4:6) and S99INFO (6:8) are outputs, left zero.
	tuplAddr, err := addr31(base, meta.tuplOff)
	if err != nil {
		return nil, nil, err
	}
	rboAddr, err := addr31(base, meta.rbxOff)
	if err != nil {
		return nil, nil, err
	}
	putU32(img, meta.rbOff+8, tuplAddr)
	putU32(img, meta.rbOff+12, rboAddr)
	putU32(img, meta.rbOff+16, req.Flags2)

	// S99RBX: identifier, version, no message-processing options.
	copy(img[meta.rbxOff:meta.rbxOff+6], toEBCDIC("S99RBX"))
	img[meta.rbxOff+6] = 0x01 // S99RBXVR

	// S99TUPL: text unit pointer list, high bit on the last pointer.
	for i := range req.TextUnits {
		tuAddr, err := addr31(base, meta.tuOffsets[i])
		if err != nil {
			return nil, nil, err
		}
		if i == len(req.TextUnits)-1 {
			tuAddr |= 0x80000000
		}
		putU32(img, meta.tuplOff+4*i, tuAddr)
	}

	// The save area at meta.dsaOff is already zeroed.
	return img, meta, nil
}

// parseResult reads S99RB, S99RBX, and return-variable text units back from
// the completed image.
func parseResult(req *Request, img []byte, meta *imageMeta, rc uintptr) *Result {
	res := &Result{
		ReturnCode: uint8(rc),
		Error:      getU16(img, meta.rbOff+4),
		Info:       getU16(img, meta.rbOff+6),
		SMSError:   getU32(img, meta.rbxOff+32),
		InfoError:  getU16(img, meta.rbxOff+28),
		InfoKey:    getU16(img, meta.rbxOff+30),
	}
	readRaw := func(key uint16) ([]byte, bool) {
		if res.InfoError != 0 && (res.InfoKey == 0 || res.InfoKey == key) {
			return nil, false
		}
		idx := -1
		for i := range req.TextUnits {
			if req.TextUnits[i].Key == key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, false
		}
		tuOff := meta.tuOffsets[idx]
		if getU16(img, tuOff) != key || getU16(img, tuOff+2) < 1 {
			return nil, false
		}
		n := int(getU16(img, tuOff+4))
		capLen := 0
		if len(req.TextUnits[idx].Params) > 0 {
			capLen = len(req.TextUnits[idx].Params[0])
		}
		if n > capLen {
			n = capLen
		}
		if n < 0 {
			return nil, false
		}
		return img[tuOff+6 : tuOff+6+n], true
	}
	readText := func(key uint16) string {
		b, ok := readRaw(key)
		if !ok || len(b) == 0 {
			return ""
		}
		return strings.TrimRight(fromEBCDIC(b), " ")
	}
	readByte := func(key uint16) (byte, bool) {
		b, ok := readRaw(key)
		if !ok || len(b) < 1 {
			return 0, false
		}
		return b[0], true
	}

	if req.Verb == VerbInfoRetrieval {
		res.DDName = readText(DINRTDDN)
		res.DSName = readText(DINRTDSN)
		res.Member = readText(DINRTMEM)
		res.Volume = readText(DINRTVOL)
		if b, ok := readByte(DINRTSTA); ok {
			res.Status = b
		}
		if b, ok := readByte(DINRTNDP); ok {
			res.NormalDisp = b
		}
		if b, ok := readByte(DINRTCDP); ok {
			res.CondDisp = b
		}
		if b, ok := readByte(DINRTATT); ok {
			res.Attributes = b
		}
		if b, ok := readByte(DINRTTYP); ok {
			res.EntryType = b
		}
		if b, ok := readByte(DINRTLST); ok {
			res.LastEntry = b&0x80 != 0
		}
		if b, ok := readRaw(DINRTORG); ok && len(b) >= 2 {
			res.DSOrg = getU16(b, 0)
		}
		return res
	}

	res.DDName = readText(DALRTDDN)
	res.DSName = readText(DALRTDSN)
	res.Volume = readText(DALRTVOL)
	if b, ok := readRaw(DALRTORG); ok && len(b) >= 2 {
		res.DSOrg = getU16(b, 0)
	}
	return res
}
