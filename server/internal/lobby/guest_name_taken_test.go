package lobby

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// #8845: a guest can't sit down under a name somebody at the table has.
func TestAGuestIsRefusedANameInUse(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, _, _ := s.table(t) // Alice hosts, Bob is a guest
	path := "/games/" + meta.ID.String() + "/join"
	for _, body := range []joinRequest{
		{InviteToken: meta.InviteToken, Name: "Alice"},
		{InviteToken: meta.InviteToken, Name: " bOb "},
		{InviteToken: meta.InviteToken, Name: "Bob", Agent: &agentJoin{Client: "x"}},
	} {
		resp := postJSON(t, s.srv, path, "", body)
		var got struct{ Error, Code string }
		_ = json.NewDecoder(resp.Body).Decode(&got)
		resp.Body.Close()
		if resp.StatusCode != http.StatusConflict || got.Code != CodeNameTaken || got.Error != ErrNameTaken.Error() {
			t.Errorf("%q: got %d %+v, want 409 %s", body.Name, resp.StatusCode, got, CodeNameTaken)
		}
	}
	// The login page's code box is the same join.
	resp := postJSON(t, s.srv, "/join", "", map[string]string{"invite_token": meta.InviteToken, "name": "alice"})
	s.wantStatus(t, resp, http.StatusConflict)
	if n := len(mustGet(t, s.l, meta.ID).Players); n != 2 {
		t.Fatalf("seats = %d, want 2", n)
	}
	joinAs(t, s.srv, meta, "Alicia")
}

// A guest coming back is never refused for their own name: with their
// session they are told of their seat, and once removed the name is free
// again, unless somebody else took it.
func TestAGuestsOwnNameIsNotTakenFromThem(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, alice, bob := s.table(t)
	path := "/games/" + meta.ID.String() + "/join"
	again := joinRequest{InviteToken: meta.InviteToken, Name: "Bob"}

	resp := postJSON(t, s.srv, path, bob.Token, again)
	var got struct{ Error, Code string }
	_ = json.NewDecoder(resp.Body).Decode(&got)
	resp.Body.Close()
	if got.Code == CodeNameTaken || !strings.HasSuffix(got.Error, alreadySeatedText) {
		t.Errorf("their own seat: got %+v, want %q", got, ErrAlreadySeated)
	}
	// A reclaim link returns the seat, name and all.
	ticket, err := s.l.MintReclaim(meta.ID, bob.PlayerID)
	if err != nil {
		t.Fatal(err)
	}
	s.wantStatus(t, postJSON(t, s.srv, "/games/"+meta.ID.String()+"/reclaim", "",
		reclaimRequest{Ticket: ticket.Token}), http.StatusOK)

	s.wantStatus(t, s.del(t, meta.ID, bob.PlayerID, alice.Token), http.StatusOK)
	s.wantStatus(t, postJSON(t, s.srv, path, bob.Token, again), http.StatusOK)
	s.wantStatus(t, postJSON(t, s.srv, path, bob.Token, again), http.StatusConflict)
}

// A signed-in person sits down under their own name whoever has it, and a
// guest can't then take the name their seat shows.
func TestASignedInPersonKeepsATakenName(t *testing.T) {
	l := newTestLobby(t)
	meta, err := l.Create("FNM")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.Join(meta.ID, meta.InviteToken, "Alice"); err != nil {
		t.Fatal(err)
	}
	id := DiscordIdentity{ID: "42", GlobalName: "Alice"}
	if _, _, err := l.JoinAs(meta.ID, meta.InviteToken, "", id, uuid.New()); err != nil {
		t.Errorf("a signed-in Alice: %v", err)
	}
	if _, _, err := l.JoinAs(meta.ID, meta.InviteToken, "Zed", DiscordIdentity{ID: "43", GlobalName: "Cara"}, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.Join(meta.ID, meta.InviteToken, "cara"); !errors.Is(err, ErrNameTaken) {
		t.Errorf("a guest under a shown name: %v, want ErrNameTaken", err)
	}
}

// The check and the seat are one step.
func TestTwoGuestsCannotTakeOneNameAtOnce(t *testing.T) {
	l := newTestLobby(t)
	meta, err := l.Create("FNM")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _ = l.Join(meta.ID, meta.InviteToken, "Sam")
		}()
	}
	wg.Wait()
	if n := len(mustGet(t, l, meta.ID).Players); n != 1 {
		t.Errorf("%d seats called Sam, want 1", n)
	}
}

// Someone the sign-up gate refuses is seated as a guest under their
// Discord name. When it is taken, the join page asks for another.
func TestGateRefusedInviteAsksForAnotherName(t *testing.T) {
	s := newSignupStack(t, true, nil)
	s.stub.setMember(http.StatusNotFound, `{}`)
	meta, _ := s.lobby.Create("FNM")
	if _, _, err := s.lobby.Join(meta.ID, meta.InviteToken, "alice"); err != nil {
		t.Fatal(err)
	}
	resp := s.inviteCallback(t, meta)
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if !strings.HasPrefix(loc, "/#/games/"+meta.ID.String()+"/join?") ||
		!strings.Contains(loc, url.Values{"error": {CodeNameTaken}}.Encode()) {
		t.Errorf("sent to %q, want the join page with %s", loc, CodeNameTaken)
	}
}
