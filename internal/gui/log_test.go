package gui

import "testing"

func TestEventLogBoundedOrdering(t *testing.T) {
	log := NewEventLog(3)
	for i := 1; i <= 5; i++ {
		log.Add(LogEntry{Type: "event", Message: string(rune('0' + i))})
	}
	if got := log.Len(); got != 3 {
		t.Fatalf("Len() = %d, want 3", got)
	}
	got := log.Snapshot()
	want := []string{"3", "4", "5"}
	for i, w := range want {
		if got[i].Message != w {
			t.Fatalf("entry %d = %q, want %q", i, got[i].Message, w)
		}
		if got[i].Time == "" {
			t.Fatalf("entry %d has empty timestamp", i)
		}
	}
}

func TestEventLogSnapshotIsCopy(t *testing.T) {
	log := NewEventLog(2)
	log.Add(LogEntry{Time: "t1", Message: "one"})
	snap := log.Snapshot()
	snap[0].Message = "changed"
	if got := log.Snapshot()[0].Message; got != "one" {
		t.Fatalf("log mutated through snapshot: %q", got)
	}
}

func TestEventLogMinimumCapacity(t *testing.T) {
	log := NewEventLog(0)
	log.Add(LogEntry{Message: "a"})
	log.Add(LogEntry{Message: "b"})
	if got := log.Snapshot(); len(got) != 1 || got[0].Message != "b" {
		t.Fatalf("snapshot = %+v, want only b", got)
	}
}
