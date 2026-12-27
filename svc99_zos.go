//go:build zos

package dynalloc

import (
	"fmt"
	"runtime"
	"unsafe"
)

// XPLINK libvec offsets used to obtain below-the-bar storage.
const (
	sysMalloc31 = 0x7FD
	sysFree     = 0x59
)

// svc99 issues SVC 99 with R1 = pptr and R13 = dsa, returning R15.
//
//go:nosplit
//go:noescape
func svc99(pptr uintptr, dsa uintptr) uintptr

func malloc31(size uintptr) unsafe.Pointer {
	if size == 0 {
		size = 1
	}
	p := runtime.CallLeFuncByPtr(runtime.XplinkLibvec+sysMalloc31<<4, []uintptr{size})
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func free31(p unsafe.Pointer) {
	if p != nil {
		runtime.CallLeFuncByPtr(runtime.XplinkLibvec+sysFree<<4, []uintptr{uintptr(p)})
	}
}

// executeRequest builds the SVC 99 image in below-the-bar storage and
// issues SVC 99.
func executeRequest(req *Request, op string) (*Result, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	total := layoutSize(req)
	raw := malloc31(uintptr(total + 4))
	if raw == nil {
		return nil, fmt.Errorf("dynalloc: __malloc31(%d) failed", total+4)
	}
	defer free31(raw)

	delta := uintptr(0)
	if m := uintptr(raw) & 3; m != 0 {
		delta = 4 - m
	}
	p := unsafe.Add(raw, delta)
	baseAddr := uint64(uintptr(p))
	if baseAddr >= 0x80000000 || baseAddr+uint64(total) >= 0x80000000 {
		return nil, fmt.Errorf("dynalloc: SVC 99 image at %#x (+%d) is not below 2 GB", baseAddr, total)
	}
	base := uint32(baseAddr)
	img, meta, err := buildImage(req, base)
	if err != nil {
		return nil, err
	}
	if len(img) != total {
		return nil, fmt.Errorf("dynalloc: internal image size mismatch (%d != %d)", len(img), total)
	}

	mem := unsafe.Slice((*byte)(p), len(img))
	copy(mem, img)

	pptr := uintptr(base) + 0 // S99RBP is at offset zero
	dsa := uintptr(base) + uintptr(meta.dsaOff)
	rc := svc99(pptr, dsa)

	// Copy SVC output fields back into a Go slice for parsing.
	copy(img, mem)
	res := parseResult(req, img, meta, rc)
	if res.ReturnCode != 0 || res.Error != 0 {
		return res, &SVC99Error{
			Op:         op,
			ReturnCode: res.ReturnCode,
			ErrorCode:  res.Error,
			Info:       res.Info,
			SMSError:   res.SMSError,
		}
	}
	return res, nil
}
