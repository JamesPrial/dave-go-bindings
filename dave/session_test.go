package dave

import "testing"

// Session tests do NOT use t.Parallel() because the underlying C library
// has global state (OpenSSL, MLS) that is not safe for concurrent access.

func TestSessionCreateClose(t *testing.T) {
	s, err := NewSession("", nil)
	assertNoError(t, err)
	if s == nil {
		t.Fatal("NewSession returned nil session")
	}
	assertNoError(t, s.Close())
	assertNoError(t, s.Close()) // idempotent
}

func TestSessionCreateWithCallback(t *testing.T) {
	called := false
	s := mustNewSession(t, "", func(source, reason string) {
		called = true
		_ = source
		_ = reason
	})
	_ = s
	_ = called
}

func TestSessionCreateWithAuthID(t *testing.T) {
	s := mustNewSession(t, "test-auth-session-id", nil)
	_ = s
}

func TestSessionInitAndProtocolVersion(t *testing.T) {
	s := mustNewSession(t, "", nil)
	s.Init(1, testGroupID, testUserA)

	if v := s.GetProtocolVersion(); v != 1 {
		t.Fatalf("GetProtocolVersion() = %d, want 1", v)
	}

	s.SetProtocolVersion(0)
	if v := s.GetProtocolVersion(); v != 0 {
		t.Fatalf("GetProtocolVersion() after SetProtocolVersion(0) = %d, want 0", v)
	}
}

func TestSessionReset(t *testing.T) {
	s := mustNewSession(t, "", nil)
	s.Init(1, testGroupID, testUserA)
	s.Reset() // should not panic
}

func TestSessionGetLastEpochAuthenticator_BeforeInit(t *testing.T) {
	s := mustNewSession(t, "", nil)
	auth := s.GetLastEpochAuthenticator()
	if auth != nil {
		t.Errorf("expected nil authenticator before init, got %x", auth)
	}
}

func TestSessionGetMarshalledKeyPackage_BeforeInit(t *testing.T) {
	s := mustNewSession(t, "", nil)
	kp := s.GetMarshalledKeyPackage()
	if kp != nil {
		t.Errorf("expected nil key package before init, got %d bytes", len(kp))
	}
}

func TestSessionGetKeyRatchet_BeforeInit(t *testing.T) {
	s := mustNewSession(t, "", nil)
	kr := s.GetKeyRatchet("nonexistent-user")
	if kr != nil {
		_ = kr.Close()
		t.Error("expected nil key ratchet for unknown user")
	}
}

func TestSessionGetPairwiseFingerprint_BeforeInit(t *testing.T) {
	// Mirrors C TestExceptions: calling on an uninitialized session
	// should return an empty fingerprint (C lib catches the exception).
	s := mustNewSession(t, "", nil)
	fp := s.GetPairwiseFingerprint(1, testUserA)
	if len(fp) != 0 {
		t.Errorf("expected empty fingerprint before init, got %d bytes: %x", len(fp), fp)
	}
}

func TestSessionGetMarshalledKeyPackage_AfterInit(t *testing.T) {
	s := mustNewSession(t, "", nil)
	s.Init(1, testGroupID, testUserA)
	kp := s.GetMarshalledKeyPackage()
	if kp == nil {
		t.Fatal("expected non-nil key package after init")
	}
	if len(kp) == 0 {
		t.Error("expected non-empty key package after init")
	}
}
