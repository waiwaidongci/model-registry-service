package domain

import "testing"

func TestCanTransitionRejectsApprovedToRejected(t *testing.T) {
	if CanTransition("approved", "rejected") {
		t.Fatal("approved should not transition directly to rejected")
	}
}

func TestTransitionIncrementsRevision(t *testing.T) {
	v := &Version{Status: "approved", Revision: 1}
	if err := Transition(v, "candidate"); err != nil {
		t.Fatal(err)
	}
	if v.Revision != 2 {
		t.Fatalf("revision = %d", v.Revision)
	}
}
