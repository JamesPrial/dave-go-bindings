package dave

/*
#include <dave/dave.h>
*/
import "C"
import (
	"runtime"
	"unsafe"
)

// CommitResult wraps a DAVECommitResultHandle returned by Session.ProcessCommit.
// Must be closed when no longer needed.
type CommitResult struct {
	h      C.DAVECommitResultHandle
	closed bool
}

func newCommitResult(h C.DAVECommitResultHandle) *CommitResult {
	cr := &CommitResult{h: h}
	runtime.SetFinalizer(cr, (*CommitResult).Close)
	return cr
}

// Close destroys the commit result and releases associated C resources.
// It is safe to call Close multiple times; subsequent calls are no-ops.
func (r *CommitResult) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	runtime.SetFinalizer(r, nil)
	C.daveCommitResultDestroy(r.h)
	return nil
}

// IsFailed reports whether processing the commit failed.
func (r *CommitResult) IsFailed() bool {
	return bool(C.daveCommitResultIsFailed(r.h))
}

// IsIgnored reports whether the commit should be ignored.
func (r *CommitResult) IsIgnored() bool {
	return bool(C.daveCommitResultIsIgnored(r.h))
}

// GetRosterMemberIDs returns the list of member IDs in the roster after the commit.
// The returned slice is nil if there are no members.
func (r *CommitResult) GetRosterMemberIDs() []uint64 {
	var cIds *C.uint64_t
	var cLen C.size_t
	C.daveCommitResultGetRosterMemberIds(r.h, &cIds, &cLen)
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
func (r *CommitResult) GetRosterMemberSignature(rosterID uint64) []byte {
	var cSig *C.uint8_t
	var cLen C.size_t
	C.daveCommitResultGetRosterMemberSignature(r.h, C.uint64_t(rosterID), &cSig, &cLen)
	if cSig == nil || cLen == 0 {
		return nil
	}
	defer C.daveFree(unsafe.Pointer(cSig))
	return C.GoBytes(unsafe.Pointer(cSig), C.int(cLen))
}
