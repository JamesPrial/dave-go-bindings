package dave

/*
#include <dave/dave.h>
*/
import "C"
import (
	"runtime"
	"unsafe"
)

// Decryptor wraps a DAVEDecryptorHandle for media frame decryption.
// Must be closed when no longer needed.
// Decryptor is NOT safe for concurrent use without external synchronization.
type Decryptor struct {
	h      C.DAVEDecryptorHandle
	closed bool
}

// NewDecryptor creates a new DAVE media frame decryptor.
func NewDecryptor() *Decryptor {
	d := &Decryptor{h: C.daveDecryptorCreate()}
	runtime.SetFinalizer(d, (*Decryptor).Close)
	return d
}

// Close destroys the decryptor and releases associated C resources.
func (d *Decryptor) Close() error {
	if d.closed {
		return nil
	}
	d.closed = true
	runtime.SetFinalizer(d, nil)
	C.daveDecryptorDestroy(d.h)
	return nil
}

// TransitionToKeyRatchet transitions the decryptor to use a new key ratchet.
// The decryptor does not take ownership of the key ratchet;
// the caller must keep it alive for as long as the decryptor uses it.
func (d *Decryptor) TransitionToKeyRatchet(kr *KeyRatchet) {
	C.daveDecryptorTransitionToKeyRatchet(d.h, kr.h)
}

// TransitionToPassthroughMode enables or disables passthrough mode.
// When enabled, frames pass through without decryption.
func (d *Decryptor) TransitionToPassthroughMode(passthrough bool) {
	C.daveDecryptorTransitionToPassthroughMode(d.h, C.bool(passthrough))
}

// Decrypt decrypts an encrypted media frame.
//
// mediaType identifies the stream as audio or video. encryptedFrame is the input.
// frame is the caller-provided output buffer; use GetMaxPlaintextByteSize
// to determine the required capacity.
//
// Returns the number of bytes written to frame, or a *DecryptorError on failure.
func (d *Decryptor) Decrypt(mediaType MediaType, encryptedFrame []byte, frame []byte) (int, error) {
	var cEncFrame *C.uint8_t
	if len(encryptedFrame) > 0 {
		cEncFrame = (*C.uint8_t)(unsafe.Pointer(&encryptedFrame[0]))
	}
	var cFrame *C.uint8_t
	if len(frame) > 0 {
		cFrame = (*C.uint8_t)(unsafe.Pointer(&frame[0]))
	}

	var bytesWritten C.size_t
	rc := C.daveDecryptorDecrypt(
		d.h,
		C.DAVEMediaType(mediaType),
		cEncFrame,
		C.size_t(len(encryptedFrame)),
		cFrame,
		C.size_t(len(frame)),
		&bytesWritten,
	)
	if DecryptorResultCode(rc) != DecryptorSuccess {
		return 0, &DecryptorError{Code: DecryptorResultCode(rc)}
	}
	return int(bytesWritten), nil
}

// GetMaxPlaintextByteSize returns the maximum plaintext size for a given
// encrypted frame size and media type.
func (d *Decryptor) GetMaxPlaintextByteSize(mediaType MediaType, encryptedFrameSize int) int {
	return int(C.daveDecryptorGetMaxPlaintextByteSize(d.h, C.DAVEMediaType(mediaType), C.size_t(encryptedFrameSize)))
}

// GetStats returns decryption statistics for the given media type.
func (d *Decryptor) GetStats(mediaType MediaType) DecryptorStats {
	var cs C.DAVEDecryptorStats
	C.daveDecryptorGetStats(d.h, C.DAVEMediaType(mediaType), &cs)
	return DecryptorStats{
		PassthroughCount:         uint64(cs.passthroughCount),
		DecryptSuccessCount:      uint64(cs.decryptSuccessCount),
		DecryptFailureCount:      uint64(cs.decryptFailureCount),
		DecryptDuration:          uint64(cs.decryptDuration),
		DecryptAttempts:          uint64(cs.decryptAttempts),
		DecryptMissingKeyCount:   uint64(cs.decryptMissingKeyCount),
		DecryptInvalidNonceCount: uint64(cs.decryptInvalidNonceCount),
	}
}
