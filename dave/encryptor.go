package dave

/*
#include <dave/dave.h>
#include <stdint.h>

extern void goDAVEEncryptorProtocolVersionChangedCallback(void* userData);

static DAVEEncryptorProtocolVersionChangedCallback getProtocolVersionChangedCallback() {
    return (DAVEEncryptorProtocolVersionChangedCallback)goDAVEEncryptorProtocolVersionChangedCallback;
}

static void* encHandleToPtr(uintptr_t h) { return (void*)h; }
*/
import "C"
import (
	"runtime"
	"runtime/cgo"
	"unsafe"
)

// Encryptor wraps a DAVEEncryptorHandle for media frame encryption.
// Must be closed when no longer needed.
// Encryptor is NOT safe for concurrent use without external synchronization.
type Encryptor struct {
	h            C.DAVEEncryptorHandle
	versionCbH   cgo.Handle
	hasVersionCb bool
	closed       bool
}

// NewEncryptor creates a new DAVE media frame encryptor.
func NewEncryptor() *Encryptor {
	e := &Encryptor{h: C.daveEncryptorCreate()}
	runtime.SetFinalizer(e, (*Encryptor).Close)
	return e
}

// Close destroys the encryptor and releases associated C resources.
func (e *Encryptor) Close() error {
	if e.closed {
		return nil
	}
	e.closed = true
	runtime.SetFinalizer(e, nil)
	C.daveEncryptorDestroy(e.h)
	if e.hasVersionCb {
		e.versionCbH.Delete()
		e.hasVersionCb = false
	}
	return nil
}

// SetKeyRatchet sets the key ratchet used for encryption.
// The encryptor does not take ownership of the key ratchet;
// the caller must keep it alive for as long as the encryptor uses it.
func (e *Encryptor) SetKeyRatchet(kr *KeyRatchet) {
	C.daveEncryptorSetKeyRatchet(e.h, kr.h)
}

// SetPassthroughMode enables or disables passthrough mode.
// When enabled, frames pass through unencrypted.
func (e *Encryptor) SetPassthroughMode(passthrough bool) {
	C.daveEncryptorSetPassthroughMode(e.h, C.bool(passthrough))
}

// AssignSsrcToCodec maps an SSRC (Synchronization Source) to a codec type.
func (e *Encryptor) AssignSsrcToCodec(ssrc uint32, codec Codec) {
	C.daveEncryptorAssignSsrcToCodec(e.h, C.uint32_t(ssrc), C.DAVECodec(codec))
}

// GetProtocolVersion returns the current protocol version used by the encryptor.
func (e *Encryptor) GetProtocolVersion() uint16 {
	return uint16(C.daveEncryptorGetProtocolVersion(e.h))
}

// GetMaxCiphertextByteSize returns the maximum ciphertext size for a given
// plaintext frame size and media type.
func (e *Encryptor) GetMaxCiphertextByteSize(mediaType MediaType, frameSize int) int {
	return int(C.daveEncryptorGetMaxCiphertextByteSize(e.h, C.DAVEMediaType(mediaType), C.size_t(frameSize)))
}

// HasKeyRatchet reports whether a key ratchet is currently set.
func (e *Encryptor) HasKeyRatchet() bool {
	return bool(C.daveEncryptorHasKeyRatchet(e.h))
}

// IsPassthroughMode reports whether the encryptor is in passthrough mode.
func (e *Encryptor) IsPassthroughMode() bool {
	return bool(C.daveEncryptorIsPassthroughMode(e.h))
}

// Encrypt encrypts a media frame.
//
// mediaType identifies the stream as audio or video. ssrc is the stream's
// synchronization source identifier. frame is the plaintext input.
// encryptedFrame is the caller-provided output buffer; use GetMaxCiphertextByteSize
// to determine the required capacity.
//
// Returns the number of bytes written to encryptedFrame, or an *EncryptorError on failure.
func (e *Encryptor) Encrypt(mediaType MediaType, ssrc uint32, frame []byte, encryptedFrame []byte) (int, error) {
	var cFrame *C.uint8_t
	if len(frame) > 0 {
		cFrame = (*C.uint8_t)(unsafe.Pointer(&frame[0]))
	}
	var cOut *C.uint8_t
	if len(encryptedFrame) > 0 {
		cOut = (*C.uint8_t)(unsafe.Pointer(&encryptedFrame[0]))
	}

	var bytesWritten C.size_t
	rc := C.daveEncryptorEncrypt(
		e.h,
		C.DAVEMediaType(mediaType),
		C.uint32_t(ssrc),
		cFrame,
		C.size_t(len(frame)),
		cOut,
		C.size_t(len(encryptedFrame)),
		&bytesWritten,
	)
	if EncryptorResultCode(rc) != EncryptorSuccess {
		return 0, &EncryptorError{Code: EncryptorResultCode(rc)}
	}
	return int(bytesWritten), nil
}

// SetProtocolVersionChangedCallback sets a callback to be notified when the
// protocol version changes. Pass nil to clear the callback.
func (e *Encryptor) SetProtocolVersionChangedCallback(cb func()) {
	if e.hasVersionCb {
		e.versionCbH.Delete()
		e.hasVersionCb = false
	}

	if cb != nil {
		e.versionCbH = cgo.NewHandle(cb)
		e.hasVersionCb = true
		C.daveEncryptorSetProtocolVersionChangedCallback(
			e.h,
			C.getProtocolVersionChangedCallback(),
			C.encHandleToPtr(C.uintptr_t(e.versionCbH)),
		)
	} else {
		C.daveEncryptorSetProtocolVersionChangedCallback(e.h, nil, nil)
	}
}

// GetStats returns encryption statistics for the given media type.
func (e *Encryptor) GetStats(mediaType MediaType) EncryptorStats {
	var cs C.DAVEEncryptorStats
	C.daveEncryptorGetStats(e.h, C.DAVEMediaType(mediaType), &cs)
	return EncryptorStats{
		PassthroughCount:       uint64(cs.passthroughCount),
		EncryptSuccessCount:    uint64(cs.encryptSuccessCount),
		EncryptFailureCount:    uint64(cs.encryptFailureCount),
		EncryptDuration:        uint64(cs.encryptDuration),
		EncryptAttempts:        uint64(cs.encryptAttempts),
		EncryptMaxAttempts:     uint64(cs.encryptMaxAttempts),
		EncryptMissingKeyCount: uint64(cs.encryptMissingKeyCount),
	}
}
