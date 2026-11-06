package collaboration

import (
	"strings"
	"testing"
)

func TestResultUsesLatestDecisionPerRequiredPerson(t *testing.T) {
	people := []Participant{{ID: "ana", Required: true, Active: true}, {ID: "bruno", Required: true, Active: true}, {ID: "observer"}}
	history := []Decision{{Sequence: 1, UserID: "ana", Decision: "approved"}, {Sequence: 2, UserID: "bruno", Decision: "approved"}, {Sequence: 3, UserID: "ana", Decision: "changes_requested"}, {Sequence: 4, UserID: "ana", Decision: "approved"}}
	want := []string{"pending", "pending", "approved", "changes_requested", "approved"}
	for n := 0; n <= len(history); n++ {
		if got := Result(people, history[:n]); got != want[n] {
			t.Fatalf("step %d: %s want %s", n, got, want[n])
		}
	}
	people[1].Active = false
	if got := Result(people, history[:1]); got != "pending" {
		t.Fatal("removing pending approver silently approved the round")
	}
	if got := Result(people, []Decision{history[3], history[2], history[1]}); got != "approved" {
		t.Fatal("result depends on input iteration order")
	}
}
func TestInvitationEscapesUntrustedTeamName(t *testing.T) {
	msg, err := InvitationMail("ana@example.com", "<script>alert(1)</script>\r\nBcc: other@example.com", "https://example.com/convite#token")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(msg.HTML, "<script>") || strings.Contains(msg.Subject, "\n") {
		t.Fatal("unescaped invitation content")
	}
}
