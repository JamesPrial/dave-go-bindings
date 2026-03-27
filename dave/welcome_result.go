package dave

/*
#include <dave/dave.h>
*/
import "C"
import (
	"runtime"
	"unsafe"
)

// WelcomeResult wraps a DAVEWelcomeResultHandle returned by Session.ProcessWelcome.
// Must be closed when no longer needed.
type WelcomeResult struct {
	h      C.DAVEWelcomeResultHandle
	closed bool
}

func newWelcomeResult(h C.DAVEWelcomeResultHandle) *WelcomeResult {
	wr := &WelcomeResult{h: h}
	runtime.SetFinalizer(wr, (*WelcomeResult).Close)
	return wr
}

// Close destroys the welcome result and releases associated C resources.
// It is safe to call Close multiple times; subsequent calls are no-ops.
func (r *WelcomeResult) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	runtime.SetFinalizer(r, nil)
	C.daveWelcomeResultDestroy(r.h)
	return nil
}

// GetRosterMemberIDs returns the list of member IDs in the roster from the welcome message.
// The returned slice is nil if there are no members.
func (r *WelcomeResult) GetRosterMemberIDs() []uint64 {
	var cIds *C.uint64_t
	var cLen C.size_t
	C.daveWelcomeResultGetRosterMemberIds(r.h, &cIds, &cLen)
	if cIds == nil || cLen == 0 {
		return nil
	}
	defer C.daveFree(unsafe.Pointer(cIds))
	length := int(cLen)
	ids := make([]uint64, length)
	cSlice := unsafe.Slice((*C.uint64_t)(cIds), length)
	for i, id := range cSlice {
		ids[i] = uint64(id)
	}
	return ids
}

// GetRosterMemberSignature returns the signature bytes for the given roster member ID.
// Returns nil if no signature is available for that member.
func (r *WelcomeResult) GetRosterMemberSignature(rosterID uint64) []byte {
	var cSig *C.uint8_t
	var cLen C.size_t
	C.daveWelcomeResultGetRosterMemberSignature(r.h, C.uint64_t(rosterID), &cSig, &cLen)
	if cSig == nil || cLen == 0 {
		return nil
	}
	defer C.daveFree(unsafe.Pointer(cSig))
	return C.GoBytes(unsafe.Pointer(cSig), C.int(cLen))
}
