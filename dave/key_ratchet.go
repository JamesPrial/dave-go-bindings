package dave

/*
#include <dave/dave.h>
*/
import "C"
import "runtime"

// KeyRatchet wraps a DAVEKeyRatchetHandle for key derivation.
// Obtained from Session.GetKeyRatchet(). Must be closed when no longer needed.
// KeyRatchet always manages its own lifetime; passing it to Encryptor or Decryptor
// does not transfer ownership.
type KeyRatchet struct {
	h      C.DAVEKeyRatchetHandle
	closed bool
}

func newKeyRatchet(h C.DAVEKeyRatchetHandle) *KeyRatchet {
	kr := &KeyRatchet{h: h}
	runtime.SetFinalizer(kr, (*KeyRatchet).Close)
	return kr
}

// Close destroys the key ratchet and releases associated C resources.
// It is safe to call Close multiple times; subsequent calls are no-ops.
func (kr *KeyRatchet) Close() error {
	if kr.closed {
		return nil
	}
	kr.closed = true
	runtime.SetFinalizer(kr, nil)
	C.daveKeyRatchetDestroy(kr.h)
	return nil
}
