package dave

import (
	"errors"
	"fmt"
)

// ErrSessionCreateFailed is returned when the C library fails to create a session.
var ErrSessionCreateFailed = errors.New("dave: failed to create session")

// EncryptorError is returned when encryption fails.
type EncryptorError struct {
	Code EncryptorResultCode
}

func (e *EncryptorError) Error() string {
	switch e.Code {
	case EncryptorEncryptionFailure:
		return "dave: encryption failure"
	case EncryptorMissingKeyRatchet:
		return "dave: missing key ratchet"
	case EncryptorMissingCryptor:
		return "dave: missing cryptographic context"
	case EncryptorTooManyAttempts:
		return "dave: too many encryption attempts"
	default:
		return fmt.Sprintf("dave: encryption error (code %d)", e.Code)
	}
}

// DecryptorError is returned when decryption fails.
type DecryptorError struct {
	Code DecryptorResultCode
}

func (e *DecryptorError) Error() string {
	switch e.Code {
	case DecryptorDecryptionFailure:
		return "dave: decryption failure"
	case DecryptorMissingKeyRatchet:
		return "dave: missing key ratchet"
	case DecryptorInvalidNonce:
		return "dave: invalid nonce"
	case DecryptorMissingCryptor:
		return "dave: missing cryptographic context"
	default:
		return fmt.Sprintf("dave: decryption error (code %d)", e.Code)
	}
}
