package dave

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"testing"
)

const (
	testHexShort = "0dc5aedd5bdc3f20be5697e54dd1f437"
	testHexLong  = "0dc5aedd5bdc3f20be5697e54dd1f437b896a36f858c6f20bbd69e2a493ca170" +
		"c4f0c1b9acd49d324b92afa788d09b12b29115a2feb3552b60fff983234a6c96" +
		"08af3933683efc6b0f5579a9"
	testGroupID uint64 = 1234567890
	testUserA          = "1234123412341234"
	testUserB          = "5678567856785678"
)

func hexToBytes(h string) []byte {
	b, err := hex.DecodeString(h)
	if err != nil {
		panic(fmt.Sprintf("hexToBytes: invalid hex %q: %v", h, err))
	}
	return b
}

func mustNewSession(t *testing.T, authID string, cb func(string, string)) *Session {
	t.Helper()
	s, err := NewSession(authID, cb)
	if err != nil {
		t.Fatalf("NewSession(%q) failed: %v", authID, err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func mustNewEncryptor(t *testing.T) *Encryptor {
	t.Helper()
	e := NewEncryptor()
	if e == nil {
		t.Fatal("NewEncryptor returned nil")
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

func mustNewDecryptor(t *testing.T) *Decryptor {
	t.Helper()
	d := NewDecryptor()
	if d == nil {
		t.Fatal("NewDecryptor returned nil")
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func assertBytesEqual(t *testing.T, got, want []byte) {
	t.Helper()
	if !bytes.Equal(got, want) {
		t.Errorf("bytes mismatch:\n  got:  %x\n  want: %x", got, want)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
