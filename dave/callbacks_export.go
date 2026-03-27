package dave

/*
#include <dave/dave.h>
*/
import "C"
import (
	"runtime/cgo"
	"unsafe"
)

//export goDAVEMLSFailureCallback
func goDAVEMLSFailureCallback(source *C.char, reason *C.char, userData unsafe.Pointer) {
	h := cgo.Handle(uintptr(userData))
	if cb, ok := h.Value().(func(string, string)); ok {
		cb(C.GoString(source), C.GoString(reason))
	}
}

//export goDAVEPairwiseFingerprintCallback
func goDAVEPairwiseFingerprintCallback(fingerprint *C.uint8_t, length C.size_t, userData unsafe.Pointer) {
	h := cgo.Handle(uintptr(userData))
	if cb, ok := h.Value().(func([]byte)); ok {
		goData := C.GoBytes(unsafe.Pointer(fingerprint), C.int(length))
		cb(goData)
	}
}

//export goDAVEEncryptorProtocolVersionChangedCallback
func goDAVEEncryptorProtocolVersionChangedCallback(userData unsafe.Pointer) {
	h := cgo.Handle(uintptr(userData))
	if cb, ok := h.Value().(func()); ok {
		cb()
	}
}

//export goDAVELogSinkCallback
func goDAVELogSinkCallback(severity C.DAVELoggingSeverity, file *C.char, line C.int, message *C.char) {
	globalLogMu.Lock()
	cb := globalLogCallback
	globalLogMu.Unlock()
	if cb != nil {
		cb(LoggingSeverity(severity), C.GoString(file), int(line), C.GoString(message))
	}
}
