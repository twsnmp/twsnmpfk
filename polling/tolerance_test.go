package polling

import (
	"testing"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestFailTolerance(t *testing.T) {
	pe := &datastore.PollingEnt{
		ID:            "p1",
		NodeID:        "n1",
		Name:          "ping",
		Type:          "ping",
		State:         "normal",
		FailTolerance: 60,
		Result:        map[string]interface{}{},
	}

	// First failure should be held as pending
	setPollingState(pe, "high")
	if pe.State != "normal" {
		t.Fatalf("expected state to remain normal during FailTolerance, got %q", pe.State)
	}
	if pe.PendingState != "high" || pe.PendingSince == 0 {
		t.Fatalf("expected PendingState=high and PendingSince!=0, got %q / %d", pe.PendingState, pe.PendingSince)
	}

	// If it recovers before threshold, pending is cleared
	setPollingState(pe, "normal")
	if pe.State != "normal" || pe.PendingState != "" || pe.PendingSince != 0 {
		t.Fatalf("expected pending state to reset on recovery, got state=%q pending=%q", pe.State, pe.PendingState)
	}

	// Simulate failure lasting beyond FailTolerance
	setPollingState(pe, "high")
	pe.PendingSince = time.Now().Add(-65 * time.Second).UnixNano()
	setPollingState(pe, "high")
	if pe.State != "high" {
		t.Fatalf("expected state to transition to high after FailTolerance, got %q", pe.State)
	}
	if pe.PendingState != "" || pe.PendingSince != 0 {
		t.Fatalf("expected pending state cleared after transition, got %q / %d", pe.PendingState, pe.PendingSince)
	}
}

func TestRepairTolerance(t *testing.T) {
	pe := &datastore.PollingEnt{
		ID:              "p2",
		NodeID:          "n1",
		Name:            "ping",
		Type:            "ping",
		State:           "high",
		FailTime:        time.Now().Add(-10 * time.Minute).UnixNano(),
		RepairTolerance: 60,
		Result:          map[string]interface{}{},
	}

	// First normal check should be held as pending
	setPollingState(pe, "normal")
	if pe.State != "high" {
		t.Fatalf("expected state to remain high during RepairTolerance, got %q", pe.State)
	}
	if pe.PendingState != "normal" || pe.PendingSince == 0 {
		t.Fatalf("expected PendingState=normal and PendingSince!=0, got %q / %d", pe.PendingState, pe.PendingSince)
	}

	// Simulate normal lasting beyond RepairTolerance
	pe.PendingSince = time.Now().Add(-65 * time.Second).UnixNano()
	setPollingState(pe, "normal")
	if pe.State != "repair" {
		t.Fatalf("expected state to transition to repair after RepairTolerance, got %q", pe.State)
	}
	if pe.FailTime != 0 {
		t.Fatalf("expected FailTime reset to 0 after repair, got %d", pe.FailTime)
	}
}
