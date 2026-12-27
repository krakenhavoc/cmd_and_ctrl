package lobby

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
)

// TestRemovedSeatGivesTheSignInBack: POST /me/session answers a removed
// seat's session with the person's sign-in and no seat (#8859), and with
// nothing else changed about what that credential can do.
func TestRemovedSeatGivesTheSignInBack(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, _ := s.table(t)

	user := uuid.New()
	tok, _, err := s.a.Issue(t.Context(), auth.Principal{
		Role: auth.RoleIdentified, UserID: user, Name: "Dana", DiscordID: "900000000000000001", DiscordUsername: "dana",
	}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	resp := doJSON(t, s.srv, http.MethodPost, "/games/"+meta.ID.String()+"/join", tok, joinRequest{InviteToken: meta.InviteToken})
	seat := decodeSession(t, resp, http.StatusOK)
	if seat.PlayerID == uuid.Nil || seat.Principal.UserID != user {
		t.Fatalf("join = %+v, want a seat held by the user", seat.Principal)
	}

	s.wantStatus(t, s.del(t, meta.ID, seat.PlayerID, alice.Token), http.StatusOK)
	s.wantStatus(t, doJSON(t, s.srv, http.MethodGet, "/games/"+meta.ID.String(), seat.Token, nil), http.StatusUnauthorized)

	resp = doJSON(t, s.srv, http.MethodPost, "/me/session", seat.Token, nil)
	cookie, _ := cookieValue(resp)
	got := decodeSession(t, resp, http.StatusOK)
	p := got.Principal
	if p.Role != auth.RoleIdentified || p.UserID != user || p.DiscordID != "900000000000000001" {
		t.Errorf("principal = %+v, want the person's sign-in", p)
	}
	if p.GameID != uuid.Nil || p.PlayerID != uuid.Nil || got.PlayerID != uuid.Nil {
		t.Errorf("principal still names a seat: %+v", p)
	}
	if !got.ExpiresAt.Equal(seat.ExpiresAt) {
		t.Errorf("expires %v, want the seat session's %v", got.ExpiresAt, seat.ExpiresAt)
	}
	if got.Token == seat.Token || cookie != got.Token {
		t.Errorf("the cookie must carry the new token")
	}
	if _, err := s.a.Validate(t.Context(), got.Token); err != nil {
		t.Errorf("the new session does not validate: %v", err)
	}
	// The old credential is no better anywhere else.
	s.wantStatus(t, doJSON(t, s.srv, http.MethodGet, "/games/"+meta.ID.String(), seat.Token, nil), http.StatusUnauthorized)
}

// A guest's removed seat has no person behind it.
func TestRemovedGuestSeatGetsNoSession(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, bob := s.table(t)
	s.wantStatus(t, s.del(t, meta.ID, bob.PlayerID, alice.Token), http.StatusOK)
	s.wantStatus(t, doJSON(t, s.srv, http.MethodPost, "/me/session", bob.Token, nil), http.StatusUnauthorized)
}
