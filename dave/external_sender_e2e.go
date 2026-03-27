//go:build e2e

package dave

/*
#cgo CFLAGS: -I${SRCDIR}/../libdave/cpp/includes -I${SRCDIR}/../libdave/cpp/test/capi -I${SRCDIR}/../libdave/cpp/test -I${SRCDIR}/../libdave/cpp/src
#cgo LDFLAGS: ${SRCDIR}/../build/test/capi/external_sender.a
#include <stdlib.h>
#include "external_sender_wrapper.h"
*/
import "C"
import "unsafe"

// testExternalSender wraps the test-only ExternalSender C helper
// for orchestrating MLS group setup in e2e tests.
type testExternalSender struct {
	h C.DAVEExternalSenderHandle
}

func newTestExternalSender(groupID uint64) *testExternalSender {
	h := C.daveExternalSenderCreate(C.uint64_t(groupID))
	if h == nil {
		return nil
	}
	return &testExternalSender{h: h}
}

func (es *testExternalSender) Close() {
	if es.h != nil {
		C.daveExternalSenderDestroy(es.h)
		es.h = nil
	}
}

func (es *testExternalSender) GetMarshalledExternalSender() []byte {
	var cData *C.uint8_t
	var cLen C.size_t
	C.daveExternalSenderGetMarshalledExternalSender(es.h, &cData, &cLen)
	if cData == nil {
		return nil
	}
	result := C.GoBytes(unsafe.Pointer(cData), C.int(cLen))
	C.free(unsafe.Pointer(cData))
	return result
}

func (es *testExternalSender) ProposeAdd(epoch uint32, keyPackage []byte) []byte {
	var cProposal *C.uint8_t
	var cLen C.size_t
	C.daveExternalSenderProposeAdd(
		es.h,
		C.uint32_t(epoch),
		(*C.uint8_t)(unsafe.Pointer(&keyPackage[0])),
		C.size_t(len(keyPackage)),
		&cProposal,
		&cLen,
	)
	if cProposal == nil {
		return nil
	}
	result := C.GoBytes(unsafe.Pointer(cProposal), C.int(cLen))
	C.free(unsafe.Pointer(cProposal))
	return result
}

func (es *testExternalSender) SplitCommitWelcome(commitWelcome []byte) (commit, welcome []byte) {
	var cCommit, cWelcome *C.uint8_t
	var cCommitLen, cWelcomeLen C.size_t
	C.daveExternalSenderSplitCommitWelcome(
		es.h,
		(*C.uint8_t)(unsafe.Pointer(&commitWelcome[0])),
		C.size_t(len(commitWelcome)),
		&cCommit,
		&cCommitLen,
		&cWelcome,
		&cWelcomeLen,
	)
	if cCommit != nil {
		commit = C.GoBytes(unsafe.Pointer(cCommit), C.int(cCommitLen))
		C.free(unsafe.Pointer(cCommit))
	}
	if cWelcome != nil {
		welcome = C.GoBytes(unsafe.Pointer(cWelcome), C.int(cWelcomeLen))
		C.free(unsafe.Pointer(cWelcome))
	}
	return
}
