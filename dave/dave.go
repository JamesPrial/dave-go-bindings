// Package dave provides Go bindings for Discord's DAVE
// (Discord Audio/Video Encryption) protocol library.
//
// DAVE enables end-to-end encryption for audio and video streams
// using the MLS (Messaging Layer Security) protocol for group key
// management and AES-128-GCM for media frame encryption.
//
// All handle types (Session, Encryptor, Decryptor, etc.) implement
// io.Closer. Callers must call Close() when done to release C resources.
// A runtime finalizer is set as a safety net but should not be relied upon.
//
// Handle types are NOT safe for concurrent use. The caller must synchronize
// access if sharing a handle across goroutines.
package dave

/*
#include <dave/dave.h>

// Forward declarations for Go callback trampolines
extern void goDAVEMLSFailureCallback(const char* source, const char* reason, void* userData);
extern void goDAVEPairwiseFingerprintCallback(const uint8_t* fingerprint, size_t length, void* userData);
extern void goDAVEEncryptorProtocolVersionChangedCallback(void* userData);
extern void goDAVELogSinkCallback(DAVELoggingSeverity severity, const char* file, int line, const char* message);

// C wrapper functions to bridge Go exports to C function pointer types
static DAVEMLSFailureCallback getMLSFailureCallback() {
    return (DAVEMLSFailureCallback)goDAVEMLSFailureCallback;
}

static DAVEPairwiseFingerprintCallback getPairwiseFingerprintCallback() {
    return (DAVEPairwiseFingerprintCallback)goDAVEPairwiseFingerprintCallback;
}

static DAVEEncryptorProtocolVersionChangedCallback getProtocolVersionChangedCallback() {
    return (DAVEEncryptorProtocolVersionChangedCallback)goDAVEEncryptorProtocolVersionChangedCallback;
}

static DAVELogSinkCallback getLogSinkCallback() {
    return (DAVELogSinkCallback)goDAVELogSinkCallback;
}
*/
import "C"
import "unsafe"

// MaxSupportedProtocolVersion returns the maximum DAVE protocol version
// supported by the linked library.
func MaxSupportedProtocolVersion() uint16 {
	return uint16(C.daveMaxSupportedProtocolVersion())
}

// SetLogSinkCallback sets a global log callback for receiving library log messages.
// Pass nil to clear the callback.
func SetLogSinkCallback(cb func(severity LoggingSeverity, file string, line int, message string)) {
	globalLogMu.Lock()
	globalLogCallback = cb
	globalLogMu.Unlock()

	if cb != nil {
		C.daveSetLogSinkCallback(C.getLogSinkCallback())
	} else {
		C.daveSetLogSinkCallback(nil)
	}
}

// Free releases memory allocated by the DAVE C library.
// This is generally not needed — handle Close() methods handle cleanup automatically.
// Use this only for byte slices returned by C functions that allocate via the library.
func Free(ptr unsafe.Pointer) {
	C.daveFree(ptr)
}
