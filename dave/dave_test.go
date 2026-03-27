package dave

import (
	"sync"
	"testing"
	"unsafe"
)

func TestMaxSupportedProtocolVersion(t *testing.T) {
	v := MaxSupportedProtocolVersion()
	if v != 1 {
		t.Fatalf("MaxSupportedProtocolVersion() = %d, want 1", v)
	}
}

func TestSetLogSinkCallback(t *testing.T) {
	t.Cleanup(func() { SetLogSinkCallback(nil) })

	type logEntry struct {
		severity LoggingSeverity
		file     string
		line     int
		message  string
	}

	var mu sync.Mutex
	var entries []logEntry

	SetLogSinkCallback(func(severity LoggingSeverity, file string, line int, message string) {
		mu.Lock()
		entries = append(entries, logEntry{severity, file, line, message})
		mu.Unlock()
	})

	// Perform library operations that should generate log output.
	s, err := NewSession("", nil)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	s.Init(1, testGroupID, testUserA)
	_ = s.Close()

	mu.Lock()
	count := len(entries)
	mu.Unlock()

	if count == 0 {
		t.Log("no log entries captured (library may not emit logs for this operation)")
	}

	// Clear callback and do more work — should not add entries.
	SetLogSinkCallback(nil)

	s2, err := NewSession("", nil)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	_ = s2.Close()

	mu.Lock()
	countAfter := len(entries)
	mu.Unlock()

	if countAfter != count {
		t.Errorf("entries grew after clearing callback: %d -> %d", count, countAfter)
	}
}

func TestSetLogSinkCallback_Nil(t *testing.T) {
	// Should not panic when called with nil, even repeatedly.
	SetLogSinkCallback(nil)
	SetLogSinkCallback(nil)
}

func TestFree_Nil(t *testing.T) {
	// Should not panic.
	Free(unsafe.Pointer(nil))
}
