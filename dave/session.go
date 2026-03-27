package dave

/*
#include <dave/dave.h>
#include <stdlib.h>
#include <stdint.h>

extern void goDAVEMLSFailureCallback(const char* source, const char* reason, void* userData);
extern void goDAVEPairwiseFingerprintCallback(const uint8_t* fingerprint, size_t length, void* userData);

static DAVEMLSFailureCallback getMLSFailureCallback() {
    return (DAVEMLSFailureCallback)goDAVEMLSFailureCallback;
}

static DAVEPairwiseFingerprintCallback getPairwiseFingerprintCallback() {
    return (DAVEPairwiseFingerprintCallback)goDAVEPairwiseFingerprintCallback;
}

// handleToPtr converts a Go cgo.Handle (uintptr_t) to void* in C space,
// avoiding go vet's unsafe.Pointer(uintptr) warning.
static void* handleToPtr(uintptr_t h) { return (void*)h; }
*/
import "C"
import (
	"runtime"
	"runtime/cgo"
	"unsafe"
)

// Session wraps a DAVESessionHandle for managing MLS group encryption state.
// Must be closed when no longer needed.
// Session is NOT safe for concurrent use without external synchronization.
type Session struct {
	h        C.DAVESessionHandle
	mlsCbH   cgo.Handle
	hasMlsCb bool
	closed   bool
}

// NewSession creates a new DAVE session.
//
// authSessionID is used to manage persistent key lifetimes; it may be empty.
// mlsFailureCallback is invoked when an MLS protocol failure occurs. It may be nil.
func NewSession(authSessionID string, mlsFailureCallback func(source, reason string)) (*Session, error) {
	var cAuthID *C.char
	if authSessionID != "" {
		cAuthID = C.CString(authSessionID)
		defer C.free(unsafe.Pointer(cAuthID))
	}

	s := &Session{}

	if mlsFailureCallback != nil {
		s.mlsCbH = cgo.NewHandle(mlsFailureCallback)
		s.hasMlsCb = true
		s.h = C.daveSessionCreate(
			nil,
			cAuthID,
			C.getMLSFailureCallback(),
			C.handleToPtr(C.uintptr_t(s.mlsCbH)),
		)
	} else {
		s.h = C.daveSessionCreate(nil, cAuthID, nil, nil)
	}

	if s.h == nil {
		if s.hasMlsCb {
			s.mlsCbH.Delete()
		}
		return nil, ErrSessionCreateFailed
	}

	runtime.SetFinalizer(s, (*Session).Close)
	return s, nil
}

// Close destroys the session and releases associated C resources.
// It is safe to call Close multiple times; subsequent calls are no-ops.
func (s *Session) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	runtime.SetFinalizer(s, nil)
	C.daveSessionDestroy(s.h)
	if s.hasMlsCb {
		s.mlsCbH.Delete()
		s.hasMlsCb = false
	}
	return nil
}

// Init initializes the session with protocol version, group ID, and local user ID.
func (s *Session) Init(version uint16, groupID uint64, selfUserID string) {
	cSelfUserID := C.CString(selfUserID)
	defer C.free(unsafe.Pointer(cSelfUserID))
	C.daveSessionInit(s.h, C.uint16_t(version), C.uint64_t(groupID), cSelfUserID)
}

// Reset resets the session state.
func (s *Session) Reset() {
	C.daveSessionReset(s.h)
}

// SetProtocolVersion sets the protocol version for the session.
func (s *Session) SetProtocolVersion(version uint16) {
	C.daveSessionSetProtocolVersion(s.h, C.uint16_t(version))
}

// GetProtocolVersion returns the current protocol version of the session.
func (s *Session) GetProtocolVersion() uint16 {
	return uint16(C.daveSessionGetProtocolVersion(s.h))
}

// GetLastEpochAuthenticator returns the authenticator from the last MLS epoch.
// Returns nil if no authenticator is available.
func (s *Session) GetLastEpochAuthenticator() []byte {
	var cData *C.uint8_t
	var cLen C.size_t
	C.daveSessionGetLastEpochAuthenticator(s.h, &cData, &cLen)
	if cData == nil {
		return nil
	}
	result := C.GoBytes(unsafe.Pointer(cData), C.int(cLen))
	C.daveFree(unsafe.Pointer(cData))
	return result
}

// SetExternalSender sets the external sender credentials for the session.
func (s *Session) SetExternalSender(externalSender []byte) {
	if len(externalSender) == 0 {
		C.daveSessionSetExternalSender(s.h, nil, 0)
		return
	}
	C.daveSessionSetExternalSender(s.h,
		(*C.uint8_t)(unsafe.Pointer(&externalSender[0])),
		C.size_t(len(externalSender)),
	)
}

// ProcessProposals processes MLS proposals and generates commit/welcome message bytes.
// recognizedUserIDs is the list of user IDs recognized in the group.
// Returns the serialized commit/welcome bytes, or nil if none were generated.
func (s *Session) ProcessProposals(proposals []byte, recognizedUserIDs []string) []byte {
	var cProposals *C.uint8_t
	if len(proposals) > 0 {
		cProposals = (*C.uint8_t)(unsafe.Pointer(&proposals[0]))
	}

	cIds := make([]*C.char, len(recognizedUserIDs))
	for i, id := range recognizedUserIDs {
		cIds[i] = C.CString(id)
	}
	defer func() {
		for _, p := range cIds {
			C.free(unsafe.Pointer(p))
		}
	}()
	var cIdsPtr **C.char
	if len(cIds) > 0 {
		cIdsPtr = &cIds[0]
	}

	var cOut *C.uint8_t
	var cOutLen C.size_t
	C.daveSessionProcessProposals(
		s.h,
		cProposals,
		C.size_t(len(proposals)),
		cIdsPtr,
		C.size_t(len(recognizedUserIDs)),
		&cOut,
		&cOutLen,
	)
	if cOut == nil {
		return nil
	}
	result := C.GoBytes(unsafe.Pointer(cOut), C.int(cOutLen))
	C.daveFree(unsafe.Pointer(cOut))
	return result
}

// ProcessCommit processes an incoming MLS commit message.
// Returns a *CommitResult that must be closed by the caller.
func (s *Session) ProcessCommit(commit []byte) *CommitResult {
	var cCommit *C.uint8_t
	if len(commit) > 0 {
		cCommit = (*C.uint8_t)(unsafe.Pointer(&commit[0]))
	}
	h := C.daveSessionProcessCommit(s.h, cCommit, C.size_t(len(commit)))
	if h == nil {
		return nil
	}
	return newCommitResult(h)
}

// ProcessWelcome processes an incoming MLS welcome message to join a group.
// recognizedUserIDs is the list of user IDs recognized in the group.
// Returns a *WelcomeResult that must be closed by the caller.
func (s *Session) ProcessWelcome(welcome []byte, recognizedUserIDs []string) *WelcomeResult {
	var cWelcome *C.uint8_t
	if len(welcome) > 0 {
		cWelcome = (*C.uint8_t)(unsafe.Pointer(&welcome[0]))
	}

	cIds := make([]*C.char, len(recognizedUserIDs))
	for i, id := range recognizedUserIDs {
		cIds[i] = C.CString(id)
	}
	defer func() {
		for _, p := range cIds {
			C.free(unsafe.Pointer(p))
		}
	}()
	var cIdsPtr **C.char
	if len(cIds) > 0 {
		cIdsPtr = &cIds[0]
	}

	h := C.daveSessionProcessWelcome(
		s.h,
		cWelcome,
		C.size_t(len(welcome)),
		cIdsPtr,
		C.size_t(len(recognizedUserIDs)),
	)
	if h == nil {
		return nil
	}
	return newWelcomeResult(h)
}

// GetMarshalledKeyPackage returns the marshalled MLS key package for this session.
// Returns nil if no key package is available.
func (s *Session) GetMarshalledKeyPackage() []byte {
	var cData *C.uint8_t
	var cLen C.size_t
	C.daveSessionGetMarshalledKeyPackage(s.h, &cData, &cLen)
	if cData == nil {
		return nil
	}
	result := C.GoBytes(unsafe.Pointer(cData), C.int(cLen))
	C.daveFree(unsafe.Pointer(cData))
	return result
}

// GetKeyRatchet returns a KeyRatchet for the given user ID.
// Returns nil if no key ratchet is available for that user.
// The caller must close the returned KeyRatchet when done.
func (s *Session) GetKeyRatchet(userID string) *KeyRatchet {
	cUserID := C.CString(userID)
	defer C.free(unsafe.Pointer(cUserID))
	h := C.daveSessionGetKeyRatchet(s.h, cUserID)
	if h == nil {
		return nil
	}
	return newKeyRatchet(h)
}

// GetPairwiseFingerprint computes and returns the pairwise fingerprint for identity
// verification with the given user. The call blocks until the C library invokes the
// callback. version is the protocol version currently in use.
func (s *Session) GetPairwiseFingerprint(version uint16, userID string) []byte {
	ch := make(chan []byte, 1)
	handle := cgo.NewHandle(func(data []byte) {
		ch <- data
	})
	defer handle.Delete()

	cUserID := C.CString(userID)
	defer C.free(unsafe.Pointer(cUserID))

	C.daveSessionGetPairwiseFingerprint(
		s.h,
		C.uint16_t(version),
		cUserID,
		C.getPairwiseFingerprintCallback(),
		C.handleToPtr(C.uintptr_t(handle)),
	)
	return <-ch
}
