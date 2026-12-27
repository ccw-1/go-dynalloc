package dynalloc

import (
	"encoding/binary"
	"fmt"
)

// TextUnit is one SVC 99 text unit: a 16-bit key plus one or more
// length-prefixed parameters. Character parameters must already be
// EBCDIC; numeric parameters are big-endian binary unless the IBM
// documentation says otherwise (for example DALEXPDT is EBCDIC digits).
type TextUnit struct {
	Key    uint16
	Params [][]byte
}

// TUFlag returns a text unit with no parameters (S99TUNUM = 0).
func TUFlag(key uint16) TextUnit { return TextUnit{Key: key} }

// TUBytes returns a text unit whose parameters are raw byte slices.
func TUBytes(key uint16, params ...[]byte) TextUnit {
	return TextUnit{Key: key, Params: params}
}

// TUText returns a text unit with one EBCDIC character parameter.
func TUText(key uint16, s string) TextUnit {
	return TextUnit{Key: key, Params: [][]byte{toEBCDIC(s)}}
}

// TUTexts returns a text unit with several EBCDIC character parameters.
func TUTexts(key uint16, ss ...string) TextUnit {
	params := make([][]byte, len(ss))
	for i, s := range ss {
		params[i] = toEBCDIC(s)
	}
	return TextUnit{Key: key, Params: params}
}

// TUByte returns a text unit with a one-byte parameter.
func TUByte(key uint16, v byte) TextUnit {
	return TextUnit{Key: key, Params: [][]byte{{v}}}
}

// TUUint16 returns a text unit with a two-byte big-endian parameter.
func TUUint16(key uint16, v uint16) TextUnit {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return TextUnit{Key: key, Params: [][]byte{b[:]}}
}

// TUUint24 returns a text unit with a three-byte big-endian parameter.
func TUUint24(key uint16, v uint32) TextUnit {
	return TextUnit{Key: key, Params: [][]byte{{byte(v >> 16), byte(v >> 8), byte(v)}}}
}

// TUUint32 returns a text unit with a four-byte big-endian parameter.
func TUUint32(key uint16, v uint32) TextUnit {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return TextUnit{Key: key, Params: [][]byte{b[:]}}
}

// TUUint64 returns a text unit with an eight-byte big-endian parameter.
func TUUint64(key uint16, v uint64) TextUnit {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return TextUnit{Key: key, Params: [][]byte{b[:]}}
}

// Bytes returns the first parameter, or nil for a flag text unit.
func (t TextUnit) Bytes() []byte {
	if len(t.Params) == 0 {
		return nil
	}
	return t.Params[0]
}

// Text decodes the first parameter from EBCDIC.
func (t TextUnit) Text() string {
	b := t.Bytes()
	if b == nil {
		return ""
	}
	return fromEBCDIC(b)
}

// Uint returns the first parameter as a big-endian unsigned integer.
func (t TextUnit) Uint() uint64 {
	b := t.Bytes()
	var v uint64
	for _, c := range b {
		v = v<<8 | uint64(c)
	}
	return v
}

func (t TextUnit) encodedSize() int {
	n := 4
	for _, p := range t.Params {
		n += 2 + len(p)
	}
	return n
}

func (t TextUnit) encode(dst []byte) error {
	if len(dst) < t.encodedSize() {
		return fmt.Errorf("text unit key %#04x: buffer too small", t.Key)
	}
	binary.BigEndian.PutUint16(dst[0:2], t.Key)
	if len(t.Params) > 0xFFFF {
		return fmt.Errorf("text unit key %#04x: too many parameters", t.Key)
	}
	binary.BigEndian.PutUint16(dst[2:4], uint16(len(t.Params)))
	off := 4
	for _, p := range t.Params {
		if len(p) > 0xFFFF {
			return fmt.Errorf("text unit key %#04x: parameter too long", t.Key)
		}
		binary.BigEndian.PutUint16(dst[off:off+2], uint16(len(p)))
		copy(dst[off+2:], p)
		off += 2 + len(p)
	}
	return nil
}

// String renders a text unit for debugging.
func (t TextUnit) String() string {
	if len(t.Params) == 0 {
		return fmt.Sprintf("%#04x(flag)", t.Key)
	}
	s := fmt.Sprintf("%#04x(", t.Key)
	for i, p := range t.Params {
		if i > 0 {
			s += ","
		}
		printable := len(p) > 0
		for _, c := range p {
			a := ebcdicToASCII[c]
			if a < 0x20 || a > 0x7e {
				printable = false
				break
			}
		}
		if printable {
			s += fmt.Sprintf("%q", fromEBCDIC(p))
		} else {
			s += fmt.Sprintf("%x", p)
		}
	}
	return s + ")"
}
