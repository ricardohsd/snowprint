package buffer

import (
	"testing"
	"time"
)

func TestCircularBuffer_Add(t *testing.T) {
	buffer := NewCircularBuffer(3)

	req1 := Request{Fingerprint: "user1", Path: "/a", Timestamp: time.Now()}
	req2 := Request{Fingerprint: "user1", Path: "/b", Timestamp: time.Now()}
	req3 := Request{Fingerprint: "user1", Path: "/c", Timestamp: time.Now()}

	buffer.Add(req1)
	buffer.Add(req2)
	buffer.Add(req3)

	all := buffer.GetAll()
	if len(all) != 3 {
		t.Errorf("Expected 3 requests, got %d", len(all))
	}
}

func TestCircularBuffer_Overflow(t *testing.T) {
	buffer := NewCircularBuffer(3)

	req1 := Request{Fingerprint: "user1", Path: "/a", Timestamp: time.Now()}
	req2 := Request{Fingerprint: "user1", Path: "/b", Timestamp: time.Now()}
	req3 := Request{Fingerprint: "user1", Path: "/c", Timestamp: time.Now()}
	req4 := Request{Fingerprint: "user1", Path: "/d", Timestamp: time.Now()}

	buffer.Add(req1)
	buffer.Add(req2)
	buffer.Add(req3)
	buffer.Add(req4) // This should overwrite req1

	all := buffer.GetAll()
	if len(all) != 3 {
		t.Errorf("Expected 3 requests after overflow, got %d", len(all))
	}

	// The oldest should be req2 now
	if all[0].Path != "/b" {
		t.Errorf("Expected oldest request to be /b, got %s", all[0].Path)
	}

	if all[2].Path != "/d" {
		t.Errorf("Expected newest request to be /d, got %s", all[2].Path)
	}
}

func TestCircularBuffer_GetAllEmpty(t *testing.T) {
	buffer := NewCircularBuffer(5)

	all := buffer.GetAll()
	if len(all) != 0 {
		t.Errorf("Expected 0 requests from empty buffer, got %d", len(all))
	}
}

func TestCircularBuffer_GetAllOrder(t *testing.T) {
	buffer := NewCircularBuffer(5)

	baseTime := time.Now()
	req1 := Request{Fingerprint: "user1", Path: "/a", Timestamp: baseTime}
	req2 := Request{Fingerprint: "user1", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)}
	req3 := Request{Fingerprint: "user1", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)}

	buffer.Add(req1)
	buffer.Add(req2)
	buffer.Add(req3)

	all := buffer.GetAll()

	if len(all) != 3 {
		t.Errorf("Expected 3 requests, got %d", len(all))
	}

	// Check chronological order
	if all[0].Path != "/a" || all[1].Path != "/b" || all[2].Path != "/c" {
		t.Errorf("Expected requests in order /a, /b, /c, got %s, %s, %s",
			all[0].Path, all[1].Path, all[2].Path)
	}
}

func TestStore_AddAndGetHistory(t *testing.T) {
	store := NewStore(5)

	req1 := Request{Fingerprint: "user1", Path: "/a", Timestamp: time.Now()}
	req2 := Request{Fingerprint: "user1", Path: "/b", Timestamp: time.Now()}
	req3 := Request{Fingerprint: "user2", Path: "/x", Timestamp: time.Now()}

	store.Add(req1)
	store.Add(req2)
	store.Add(req3)

	history1 := store.GetHistory("user1")
	if len(history1) != 2 {
		t.Errorf("Expected 2 requests for user1, got %d", len(history1))
	}

	history2 := store.GetHistory("user2")
	if len(history2) != 1 {
		t.Errorf("Expected 1 request for user2, got %d", len(history2))
	}
}

func TestStore_GetHistoryNonExistent(t *testing.T) {
	store := NewStore(5)

	history := store.GetHistory("nonexistent")
	if len(history) != 0 {
		t.Errorf("Expected 0 requests for nonexistent fingerprint, got %d", len(history))
	}
}

func TestStore_MultipleFingerprints(t *testing.T) {
	store := NewStore(3)

	baseTime := time.Now()

	// Add requests for user1
	store.Add(Request{Fingerprint: "user1", Path: "/a", Timestamp: baseTime})
	store.Add(Request{Fingerprint: "user1", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)})

	// Add requests for user2
	store.Add(Request{Fingerprint: "user2", Path: "/x", Timestamp: baseTime})
	store.Add(Request{Fingerprint: "user2", Path: "/y", Timestamp: baseTime.Add(1 * time.Second)})

	// Add more requests for user1
	store.Add(Request{Fingerprint: "user1", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)})

	history1 := store.GetHistory("user1")
	history2 := store.GetHistory("user2")

	if len(history1) != 3 {
		t.Errorf("Expected 3 requests for user1, got %d", len(history1))
	}

	if len(history2) != 2 {
		t.Errorf("Expected 2 requests for user2, got %d", len(history2))
	}

	// Verify order for user1
	if history1[0].Path != "/a" || history1[1].Path != "/b" || history1[2].Path != "/c" {
		t.Errorf("Expected user1 history in order /a, /b, /c")
	}
}

func TestStore_BufferOverflow(t *testing.T) {
	store := NewStore(2) // Small buffer

	baseTime := time.Now()

	// Add 3 requests for user1 (will overflow)
	store.Add(Request{Fingerprint: "user1", Path: "/a", Timestamp: baseTime})
	store.Add(Request{Fingerprint: "user1", Path: "/b", Timestamp: baseTime.Add(1 * time.Second)})
	store.Add(Request{Fingerprint: "user1", Path: "/c", Timestamp: baseTime.Add(2 * time.Second)})

	history := store.GetHistory("user1")

	if len(history) != 2 {
		t.Errorf("Expected 2 requests (buffer size), got %d", len(history))
	}

	// Should have /b and /c (oldest /a was dropped)
	if history[0].Path != "/b" || history[1].Path != "/c" {
		t.Errorf("Expected /b and /c after overflow, got %s and %s",
			history[0].Path, history[1].Path)
	}
}
