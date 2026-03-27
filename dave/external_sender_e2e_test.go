//go:build e2e

package dave

import (
	"bytes"
	"testing"
)

func TestSessionE2E_FullMLSFlow(t *testing.T) {
	// Direct port of the C TestSession from basic_tests.c.
	// Exercises the full MLS group lifecycle: session setup, proposal,
	// commit/welcome, authenticator/fingerprint verification, and
	// encrypt/decrypt roundtrip with real keys.

	// --- Setup external sender ---
	es := newTestExternalSender(testGroupID)
	if es == nil {
		t.Fatal("failed to create external sender")
	}
	t.Cleanup(es.Close)

	marshalledES := es.GetMarshalledExternalSender()
	if marshalledES == nil {
		t.Fatal("failed to get marshalled external sender")
	}

	// --- Create two sessions ---
	sessionA := mustNewSession(t, "", func(source, reason string) {
		t.Logf("session A MLS failure: %s: %s", source, reason)
	})
	sessionB := mustNewSession(t, "", func(source, reason string) {
		t.Logf("session B MLS failure: %s: %s", source, reason)
	})

	sessionA.SetExternalSender(marshalledES)
	sessionB.SetExternalSender(marshalledES)

	sessionA.Init(1, testGroupID, testUserA)
	sessionB.Init(1, testGroupID, testUserB)

	if v := sessionA.GetProtocolVersion(); v != 1 {
		t.Fatalf("sessionA protocol version = %d, want 1", v)
	}
	if v := sessionB.GetProtocolVersion(); v != 1 {
		t.Fatalf("sessionB protocol version = %d, want 1", v)
	}

	// --- Get key packages ---
	keyPackageA := sessionA.GetMarshalledKeyPackage()
	if keyPackageA == nil {
		t.Fatal("failed to get key package A")
	}
	keyPackageB := sessionB.GetMarshalledKeyPackage()
	if keyPackageB == nil {
		t.Fatal("failed to get key package B")
	}

	// --- Propose add user B ---
	proposal := es.ProposeAdd(0, keyPackageB)
	if proposal == nil {
		t.Fatal("failed to propose add user B")
	}

	// --- Process proposals (sessionA generates commit/welcome) ---
	recognizedUsers := []string{testUserA, testUserB}
	commitWelcome := sessionA.ProcessProposals(proposal, recognizedUsers)
	if commitWelcome == nil {
		t.Fatal("ProcessProposals returned nil")
	}

	// --- Split commit/welcome ---
	commit, welcome := es.SplitCommitWelcome(commitWelcome)
	if commit == nil {
		t.Fatal("SplitCommitWelcome: commit is nil")
	}
	if welcome == nil {
		t.Fatal("SplitCommitWelcome: welcome is nil")
	}

	// --- Process commit (sessionA) and welcome (sessionB) ---
	commitResult := sessionA.ProcessCommit(commit)
	if commitResult == nil {
		t.Fatal("ProcessCommit returned nil")
	}
	t.Cleanup(func() { commitResult.Close() })

	welcomeResult := sessionB.ProcessWelcome(welcome, recognizedUsers)
	if welcomeResult == nil {
		t.Fatal("ProcessWelcome returned nil")
	}
	t.Cleanup(func() { welcomeResult.Close() })

	// --- Validate commit result ---
	if commitResult.IsFailed() {
		t.Error("commit result is failed")
	}
	if commitResult.IsIgnored() {
		t.Error("commit result is ignored")
	}

	commitRosterIDs := commitResult.GetRosterMemberIDs()
	if len(commitRosterIDs) != 2 {
		t.Fatalf("commit roster has %d members, want 2", len(commitRosterIDs))
	}
	if commitRosterIDs[0] != 1234123412341234 {
		t.Errorf("commit roster[0] = %d, want 1234123412341234", commitRosterIDs[0])
	}
	if commitRosterIDs[1] != 5678567856785678 {
		t.Errorf("commit roster[1] = %d, want 5678567856785678", commitRosterIDs[1])
	}

	for _, rosterID := range commitRosterIDs {
		sig := commitResult.GetRosterMemberSignature(rosterID)
		if sig == nil || len(sig) == 0 {
			t.Errorf("commit: missing signature for roster member %d", rosterID)
		}
	}

	// --- Validate welcome result ---
	welcomeRosterIDs := welcomeResult.GetRosterMemberIDs()
	if len(welcomeRosterIDs) != 2 {
		t.Fatalf("welcome roster has %d members, want 2", len(welcomeRosterIDs))
	}
	if welcomeRosterIDs[0] != 1234123412341234 {
		t.Errorf("welcome roster[0] = %d, want 1234123412341234", welcomeRosterIDs[0])
	}
	if welcomeRosterIDs[1] != 5678567856785678 {
		t.Errorf("welcome roster[1] = %d, want 5678567856785678", welcomeRosterIDs[1])
	}

	for _, rosterID := range welcomeRosterIDs {
		sig := welcomeResult.GetRosterMemberSignature(rosterID)
		if sig == nil || len(sig) == 0 {
			t.Errorf("welcome: missing signature for roster member %d", rosterID)
		}
	}

	// --- Match authenticators ---
	authA := sessionA.GetLastEpochAuthenticator()
	if authA == nil {
		t.Fatal("sessionA authenticator is nil")
	}
	authB := sessionB.GetLastEpochAuthenticator()
	if authB == nil {
		t.Fatal("sessionB authenticator is nil")
	}
	if !bytes.Equal(authA, authB) {
		t.Errorf("authenticators don't match:\n  A: %x\n  B: %x", authA, authB)
	}

	// --- Match pairwise fingerprints ---
	fpAB := sessionA.GetPairwiseFingerprint(1, testUserB)
	fpBA := sessionB.GetPairwiseFingerprint(1, testUserA)
	if len(fpAB) == 0 {
		t.Fatal("pairwise fingerprint A→B is empty")
	}
	if !bytes.Equal(fpAB, fpBA) {
		t.Errorf("pairwise fingerprints don't match:\n  A→B: %x\n  B→A: %x", fpAB, fpBA)
	}

	// --- Get key ratchets ---
	// Both sessions get the ratchet for userA (the sender).
	krSender := sessionA.GetKeyRatchet(testUserA)
	if krSender == nil {
		t.Fatal("failed to get sender key ratchet from sessionA")
	}
	t.Cleanup(func() { krSender.Close() })

	krReceiver := sessionB.GetKeyRatchet(testUserA)
	if krReceiver == nil {
		t.Fatal("failed to get receiver key ratchet from sessionB")
	}
	t.Cleanup(func() { krReceiver.Close() })

	// --- Setup encryptor ---
	enc := NewEncryptor()
	t.Cleanup(func() { enc.Close() })
	enc.AssignSsrcToCodec(0, CodecOpus)
	enc.SetPassthroughMode(false)
	enc.SetKeyRatchet(krSender)

	if !enc.HasKeyRatchet() {
		t.Error("encryptor should have key ratchet")
	}
	if enc.IsPassthroughMode() {
		t.Error("encryptor should not be in passthrough mode")
	}

	// --- Setup decryptor ---
	dec := NewDecryptor()
	t.Cleanup(func() { dec.Close() })
	dec.TransitionToPassthroughMode(false)
	dec.TransitionToKeyRatchet(krReceiver)

	// --- Encrypt ---
	inputData := hexToBytes(testHexShort)
	encSize := enc.GetMaxCiphertextByteSize(MediaTypeAudio, len(inputData))
	encrypted := make([]byte, encSize)
	nEnc, err := enc.Encrypt(MediaTypeAudio, 0, inputData, encrypted)
	assertNoError(t, err)
	encrypted = encrypted[:nEnc]

	if nEnc <= len(inputData) {
		t.Errorf("encrypted length %d should be greater than input length %d", nEnc, len(inputData))
	}
	if bytes.Equal(inputData, encrypted[:len(inputData)]) {
		t.Error("encrypted data should differ from input")
	}

	// --- Decrypt ---
	decSize := dec.GetMaxPlaintextByteSize(MediaTypeAudio, nEnc)
	decrypted := make([]byte, decSize)
	nDec, err := dec.Decrypt(MediaTypeAudio, encrypted, decrypted)
	assertNoError(t, err)
	decrypted = decrypted[:nDec]

	if nDec != len(inputData) {
		t.Fatalf("decrypted length %d != input length %d", nDec, len(inputData))
	}
	assertBytesEqual(t, decrypted, inputData)

	// --- Verify encryptor stats ---
	encStats := enc.GetStats(MediaTypeAudio)
	if encStats.EncryptSuccessCount != 1 {
		t.Errorf("EncryptSuccessCount = %d, want 1", encStats.EncryptSuccessCount)
	}
	if encStats.EncryptFailureCount != 0 {
		t.Errorf("EncryptFailureCount = %d, want 0", encStats.EncryptFailureCount)
	}
	if encStats.EncryptDuration == 0 {
		t.Error("EncryptDuration should be > 0")
	}
	if encStats.EncryptAttempts != 1 {
		t.Errorf("EncryptAttempts = %d, want 1", encStats.EncryptAttempts)
	}
	if encStats.EncryptMaxAttempts != 1 {
		t.Errorf("EncryptMaxAttempts = %d, want 1", encStats.EncryptMaxAttempts)
	}
	if encStats.EncryptMissingKeyCount != 0 {
		t.Errorf("EncryptMissingKeyCount = %d, want 0", encStats.EncryptMissingKeyCount)
	}

	// --- Verify decryptor stats ---
	decStats := dec.GetStats(MediaTypeAudio)
	if decStats.DecryptSuccessCount != 1 {
		t.Errorf("DecryptSuccessCount = %d, want 1", decStats.DecryptSuccessCount)
	}
	if decStats.DecryptFailureCount != 0 {
		t.Errorf("DecryptFailureCount = %d, want 0", decStats.DecryptFailureCount)
	}
	if decStats.DecryptDuration == 0 {
		t.Error("DecryptDuration should be > 0")
	}
	if decStats.DecryptAttempts != 1 {
		t.Errorf("DecryptAttempts = %d, want 1", decStats.DecryptAttempts)
	}
	if decStats.DecryptMissingKeyCount != 0 {
		t.Errorf("DecryptMissingKeyCount = %d, want 0", decStats.DecryptMissingKeyCount)
	}
	if decStats.DecryptInvalidNonceCount != 0 {
		t.Errorf("DecryptInvalidNonceCount = %d, want 0", decStats.DecryptInvalidNonceCount)
	}
}
