package dave

import (
	"errors"
	"testing"
)

// --- Encryptor lifecycle ---

func TestEncryptorCreateClose(t *testing.T) {
	t.Parallel()
	e := NewEncryptor()
	if e == nil {
		t.Fatal("NewEncryptor returned nil")
	}
	assertNoError(t, e.Close())
	assertNoError(t, e.Close()) // idempotent
}

func TestDecryptorCreateClose(t *testing.T) {
	t.Parallel()
	d := NewDecryptor()
	if d == nil {
		t.Fatal("NewDecryptor returned nil")
	}
	assertNoError(t, d.Close())
	assertNoError(t, d.Close()) // idempotent
}

// --- Encryptor initial state ---

func TestEncryptorInitialState(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)
	if e.HasKeyRatchet() {
		t.Error("new encryptor should not have key ratchet")
	}
	if e.IsPassthroughMode() {
		t.Error("new encryptor should not be in passthrough mode")
	}
}

// --- Passthrough mode ---

func TestEncryptorPassthroughMode(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)

	e.SetPassthroughMode(true)
	if !e.IsPassthroughMode() {
		t.Fatal("expected passthrough mode after SetPassthroughMode(true)")
	}
	if e.HasKeyRatchet() {
		t.Error("passthrough encryptor should not have key ratchet")
	}

	e.AssignSsrcToCodec(0, CodecOpus)

	input := hexToBytes(testHexShort)
	outSize := e.GetMaxCiphertextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)

	n, err := e.Encrypt(MediaTypeAudio, 0, input, output)
	assertNoError(t, err)
	if n != len(input) {
		t.Fatalf("Encrypt wrote %d bytes, want %d", n, len(input))
	}
	assertBytesEqual(t, output[:n], input)
}

func TestDecryptorPassthroughMode(t *testing.T) {
	t.Parallel()
	d := mustNewDecryptor(t)

	d.TransitionToPassthroughMode(true)

	input := hexToBytes(testHexShort)
	outSize := d.GetMaxPlaintextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)

	n, err := d.Decrypt(MediaTypeAudio, input, output)
	assertNoError(t, err)
	if n != len(input) {
		t.Fatalf("Decrypt wrote %d bytes, want %d", n, len(input))
	}
	assertBytesEqual(t, output[:n], input)
}

func TestPassthroughRoundtrip_SeparateBuffers(t *testing.T) {
	t.Parallel()
	input := hexToBytes(testHexLong)

	// Encrypt
	e := mustNewEncryptor(t)
	e.AssignSsrcToCodec(0, CodecOpus)
	e.SetPassthroughMode(true)

	encSize := e.GetMaxCiphertextByteSize(MediaTypeAudio, len(input))
	encrypted := make([]byte, encSize)
	nEnc, err := e.Encrypt(MediaTypeAudio, 0, input, encrypted)
	assertNoError(t, err)
	if nEnc != len(input) {
		t.Fatalf("Encrypt wrote %d bytes, want %d", nEnc, len(input))
	}

	// Decrypt
	d := mustNewDecryptor(t)
	d.TransitionToPassthroughMode(true)

	decSize := d.GetMaxPlaintextByteSize(MediaTypeAudio, nEnc)
	decrypted := make([]byte, decSize)
	nDec, err := d.Decrypt(MediaTypeAudio, encrypted[:nEnc], decrypted)
	assertNoError(t, err)
	if nDec != len(input) {
		t.Fatalf("Decrypt wrote %d bytes, want %d", nDec, len(input))
	}
	assertBytesEqual(t, decrypted[:nDec], input)
}

// --- Error paths ---

func TestEncryptWithoutKeyRatchet(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)
	e.AssignSsrcToCodec(0, CodecOpus)
	// Not in passthrough, no key ratchet set.

	input := hexToBytes(testHexShort)
	outSize := e.GetMaxCiphertextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)

	_, err := e.Encrypt(MediaTypeAudio, 0, input, output)
	assertError(t, err)

	var encErr *EncryptorError
	if !errors.As(err, &encErr) {
		t.Fatalf("expected *EncryptorError, got %T", err)
	}
	if encErr.Code != EncryptorMissingKeyRatchet {
		t.Errorf("expected EncryptorMissingKeyRatchet (%d), got %d", EncryptorMissingKeyRatchet, encErr.Code)
	}
}

func TestDecryptWithoutKeyRatchet(t *testing.T) {
	t.Parallel()
	d := mustNewDecryptor(t)
	// Not in passthrough, no key ratchet set.

	input := hexToBytes(testHexShort)
	outSize := d.GetMaxPlaintextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)

	_, err := d.Decrypt(MediaTypeAudio, input, output)
	assertError(t, err)

	var decErr *DecryptorError
	if !errors.As(err, &decErr) {
		t.Fatalf("expected *DecryptorError, got %T", err)
	}
}

// --- Buffer size helpers ---

func TestEncryptorGetMaxCiphertextByteSize(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)
	size := e.GetMaxCiphertextByteSize(MediaTypeAudio, 16)
	if size < 16 {
		t.Errorf("GetMaxCiphertextByteSize(Audio, 16) = %d, want >= 16", size)
	}
}

func TestDecryptorGetMaxPlaintextByteSize(t *testing.T) {
	t.Parallel()
	d := mustNewDecryptor(t)
	size := d.GetMaxPlaintextByteSize(MediaTypeAudio, 32)
	if size <= 0 {
		t.Errorf("GetMaxPlaintextByteSize(Audio, 32) = %d, want > 0", size)
	}
}

// --- Stats ---

func TestEncryptorStats_Passthrough(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)
	e.SetPassthroughMode(true)
	e.AssignSsrcToCodec(0, CodecOpus)

	input := hexToBytes(testHexShort)
	outSize := e.GetMaxCiphertextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)
	_, err := e.Encrypt(MediaTypeAudio, 0, input, output)
	assertNoError(t, err)

	stats := e.GetStats(MediaTypeAudio)
	if stats.PassthroughCount != 1 {
		t.Errorf("PassthroughCount = %d, want 1", stats.PassthroughCount)
	}
	if stats.EncryptSuccessCount != 0 {
		t.Errorf("EncryptSuccessCount = %d, want 0", stats.EncryptSuccessCount)
	}
	if stats.EncryptFailureCount != 0 {
		t.Errorf("EncryptFailureCount = %d, want 0", stats.EncryptFailureCount)
	}
}

func TestDecryptorStats_Passthrough(t *testing.T) {
	t.Parallel()
	d := mustNewDecryptor(t)
	d.TransitionToPassthroughMode(true)

	input := hexToBytes(testHexShort)
	outSize := d.GetMaxPlaintextByteSize(MediaTypeAudio, len(input))
	output := make([]byte, outSize)
	_, err := d.Decrypt(MediaTypeAudio, input, output)
	assertNoError(t, err)

	stats := d.GetStats(MediaTypeAudio)
	if stats.PassthroughCount != 1 {
		t.Errorf("PassthroughCount = %d, want 1", stats.PassthroughCount)
	}
	if stats.DecryptSuccessCount != 0 {
		t.Errorf("DecryptSuccessCount = %d, want 0", stats.DecryptSuccessCount)
	}
}

// --- Callbacks ---

func TestEncryptorSetProtocolVersionChangedCallback(t *testing.T) {
	t.Parallel()
	e := mustNewEncryptor(t)

	// Set callback — should not panic.
	e.SetProtocolVersionChangedCallback(func() {})
	// Replace with nil — should not panic.
	e.SetProtocolVersionChangedCallback(nil)
	// Set again and let cleanup handle it.
	e.SetProtocolVersionChangedCallback(func() {})
}

// --- Error type strings ---

func TestEncryptorError_ErrorStrings(t *testing.T) {
	t.Parallel()
	codes := []EncryptorResultCode{
		EncryptorEncryptionFailure,
		EncryptorMissingKeyRatchet,
		EncryptorMissingCryptor,
		EncryptorTooManyAttempts,
	}
	seen := make(map[string]bool)
	for _, code := range codes {
		msg := (&EncryptorError{Code: code}).Error()
		if msg == "" {
			t.Errorf("EncryptorError{Code: %d}.Error() returned empty string", code)
		}
		if seen[msg] {
			t.Errorf("duplicate error message for code %d: %q", code, msg)
		}
		seen[msg] = true
	}
}

func TestDecryptorError_ErrorStrings(t *testing.T) {
	t.Parallel()
	codes := []DecryptorResultCode{
		DecryptorDecryptionFailure,
		DecryptorMissingKeyRatchet,
		DecryptorInvalidNonce,
		DecryptorMissingCryptor,
	}
	seen := make(map[string]bool)
	for _, code := range codes {
		msg := (&DecryptorError{Code: code}).Error()
		if msg == "" {
			t.Errorf("DecryptorError{Code: %d}.Error() returned empty string", code)
		}
		if seen[msg] {
			t.Errorf("duplicate error message for code %d: %q", code, msg)
		}
		seen[msg] = true
	}
}

func TestEncryptorError_ErrorsAs(t *testing.T) {
	t.Parallel()
	original := &EncryptorError{Code: EncryptorMissingKeyRatchet}
	var target *EncryptorError
	if !errors.As(original, &target) {
		t.Fatal("errors.As failed to extract *EncryptorError")
	}
	if target.Code != EncryptorMissingKeyRatchet {
		t.Errorf("Code = %d, want %d", target.Code, EncryptorMissingKeyRatchet)
	}
}
