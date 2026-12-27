package lobby

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// #8870: a guest who reopens the invite with their seat's session is not
// given a second seat, whatever name they type and however they join.
func TestAGuestIsNotSeatedTwiceAtOneTable(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, _, bob := s.table(t)
	path := "/games/" + meta.ID.String() + "/join"
	seats := func() int { return len(mustGet(t, s.l, meta.ID).Players) }

	for name, body := range map[string]joinRequest{
		"same name":    {InviteToken: meta.InviteToken, Name: "Bob"},
		"another name": {InviteToken: meta.InviteToken, Name: "Robert"},
		"as an agent":  {InviteToken: meta.InviteToken, Name: "Bob", Agent: &agentJoin{Client: "x"}},
	} {
		resp := postJSON(t, s.srv, path, bob.Token, body)
		got, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusConflict || !strings.Contains(string(got), alreadySeatedText) {
			t.Errorf("%s: got %d %s, want 409 %q", name, resp.StatusCode, got, ErrAlreadySeated)
		}
	}
	if n := seats(); n != 2 {
		t.Fatalf("seats = %d, want 2", n)
	}

	// Another browser on the same invite is another person.
	joinAs(t, s.srv, meta, "Rob")
	if n := seats(); n != 3 {
		t.Fatalf("seats after a second browser joined = %d, want 3", n)
	}

	// A seat somewhere else does not stop a guest joining here.
	other, err := s.l.Create("Other")
	if err != nil {
		t.Fatal(err)
	}
	s.wantStatus(t, postJSON(t, s.srv, "/games/"+other.ID.String()+"/join", bob.Token,
		joinRequest{InviteToken: other.InviteToken, Name: "Bob"}), http.StatusOK)
}

// Once their seat is gone, the same session may take another.
func TestAGuestWhoseSeatWasRemovedMayJoinAgain(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, bob := s.table(t)
	s.wantStatus(t, s.del(t, meta.ID, bob.PlayerID, alice.Token), http.StatusOK)
	if s.l.HoldsSeat(meta.ID, bob.PlayerID) {
		t.Error("HoldsSeat is true for a removed seat")
	}
	s.wantStatus(t, postJSON(t, s.srv, "/games/"+meta.ID.String()+"/join", bob.Token,
		joinRequest{InviteToken: meta.InviteToken, Name: "Bob"}), http.StatusOK)
	if n := len(mustGet(t, s.l, meta.ID).Players); n != 2 {
		t.Errorf("seats = %d, want 2", n)
	}
	if s.l.HoldsSeat(uuid.New(), alice.PlayerID) {
		t.Error("HoldsSeat is true at a table that does not exist")
	}
}

// Continue with Discord on the invite is a join too: a guest already
// seated there goes back to the join page, which offers that seat.
func TestDiscordCallbackDoesNotSeatASeatedGuestTwice(t *testing.T) {
	srv, l, _, store := newDiscordTestStack(t)
	meta, _ := l.Create("FNM")
	gwen := joinAs(t, srv, meta, "Gwen")
	state, _, err := store.Start(meta.ID, meta.InviteToken)
	if err != nil {
		t.Fatal(err)
	}
	resp := getWithCookie(t, srv, srv.URL, "/auth/discord/callback?state="+state+"&code=code-1", gwen.Token)
	defer resp.Body.Close()
	want := "/#/games/" + meta.ID.String() + "/join?t=" + meta.InviteToken
	if loc := resp.Header.Get("Location"); resp.StatusCode != http.StatusFound || loc != want {
		t.Errorf("got %d to %q, want 302 to %q", resp.StatusCode, loc, want)
	}
	if len(resp.Cookies()) != 0 {
		t.Error("the guest's session cookie was replaced")
	}
	if n := len(mustGet(t, l, meta.ID).Players); n != 1 {
		t.Errorf("seats = %d, want 1", n)
	}
}

// alreadySeatedText is what the join page looks for in the refusal
// (client/src/lib/heldSeat.ts), with or without the package name before it.
const alreadySeatedText = "you already hold a seat at this table"
