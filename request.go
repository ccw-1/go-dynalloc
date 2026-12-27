package dynalloc

import (
	"errors"
	"fmt"
)

// Request is one SVC 99 request block request.
type Request struct {
	Verb      Verb
	Flags1    uint16
	Flags2    uint32
	TextUnits []TextUnit
}

// Add appends text units to the request.
func (r *Request) Add(tus ...TextUnit) {
	r.TextUnits = append(r.TextUnits, tus...)
}

// Remove deletes every text unit with the given key.
func (r *Request) Remove(key uint16) {
	out := r.TextUnits[:0]
	for _, tu := range r.TextUnits {
		if tu.Key != key {
			out = append(out, tu)
		}
	}
	r.TextUnits = out
}

// Set replaces the text unit with the same key, or appends it when absent.
func (r *Request) Set(tu TextUnit) {
	for i := range r.TextUnits {
		if r.TextUnits[i].Key == tu.Key {
			r.TextUnits[i] = tu
			return
		}
	}
	r.TextUnits = append(r.TextUnits, tu)
}

// Find returns the text unit with the given key.
func (r *Request) Find(key uint16) (TextUnit, bool) {
	for _, tu := range r.TextUnits {
		if tu.Key == key {
			return tu, true
		}
	}
	return TextUnit{}, false
}

// Validate checks the parts of a request we can check before SVC 99.
func (r *Request) Validate() error {
	switch r.Verb {
	case VerbAlloc, VerbUnalloc, VerbConcat, VerbDeconcat,
		VerbRemoveInUse, VerbDDNameAlloc, VerbInfoRetrieval:
	default:
		return fmt.Errorf("dynalloc: invalid SVC 99 verb %#02x", uint8(r.Verb))
	}
	if len(r.TextUnits) == 0 {
		return errors.New("dynalloc: SVC 99 request has no text units")
	}
	for _, tu := range r.TextUnits {
		for _, p := range tu.Params {
			if len(p) > 0xFFFF {
				return fmt.Errorf("dynalloc: text unit %#04x parameter too long", tu.Key)
			}
		}
	}
	return nil
}

// Result holds the values returned by SVC 99.
type Result struct {
	ReturnCode uint8  // register 15: 0 ok, 4 environment error, 8 denied, 12 invalid parameter list
	Error      uint16 // S99ERROR error reason code
	Info       uint16 // S99INFO information reason code
	SMSError   uint32 // S99ERSN SMS reason code (from S99RBX)
	InfoError  uint16 // S99EERR information retrieval error code (from S99RBX)
	InfoKey    uint16 // S99EINFO text unit key in error (from S99RBX)

	DDName     string // returned ddname
	DSName     string // returned data set name
	Member     string // returned member name (info retrieval)
	Volume     string // returned volume serial
	DSOrg      uint16 // returned DSORG
	Status     byte   // returned data set status (info retrieval)
	NormalDisp byte   // returned normal disposition (info retrieval)
	CondDisp   byte   // returned conditional disposition (info retrieval)
	Attributes byte   // returned allocation attributes (info retrieval)
	EntryType  byte   // returned data set type (info retrieval)
	LastEntry  bool   // returned last-relative-entry indicator (info retrieval)

	// Sub holds the per-target results for a FREE command with several
	// targets, in command order.
	Sub []*Result
}

// OK reports whether SVC 99 completed with return code zero and no error code.
func (r *Result) OK() bool {
	return r != nil && r.ReturnCode == 0 && r.Error == 0
}

// SVC99Error reports a nonzero SVC 99 return code or error reason code.
type SVC99Error struct {
	Op         string
	ReturnCode uint8
	ErrorCode  uint16
	Info       uint16
	SMSError   uint32
}

func (e *SVC99Error) Error() string {
	s := fmt.Sprintf("dynalloc: %s failed: SVC 99 rc=%d error=%#04x info=%#04x",
		e.Op, e.ReturnCode, e.ErrorCode, e.Info)
	if e.SMSError != 0 {
		s += fmt.Sprintf(" sms=%#08x", e.SMSError)
	}
	return s
}

// ErrUnsupported is returned by Execute on non-z/OS platforms.
var ErrUnsupported = errors.New("dynalloc: SVC 99 is only available on z/OS")
