package lobby

import "testing"

// The client tells these two 401s from a dead session by their text
// (client/src/lib/session.ts, INVITE_REFUSALS). Reworded on one side only, a
// mistyped invite code signs a person out again (#8908).
func TestInviteRefusalWording(t *testing.T) {
	if got, want := ErrInvalidInvite.Error(), "lobby: invalid invite token"; got != want {
		t.Errorf("ErrInvalidInvite = %q, want %q", got, want)
	}
	if got, want := ErrInvalidReclaim.Error(), "lobby: invalid or expired reclaim link"; got != want {
		t.Errorf("ErrInvalidReclaim = %q, want %q", got, want)
	}
}
