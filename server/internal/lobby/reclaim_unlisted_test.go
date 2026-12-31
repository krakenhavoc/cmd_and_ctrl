package lobby

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// #9239: a practice game and a draft match are in no list, so the client
// asks for a signed-in person's seat there by the table's id alone. The
// answer is their own seat or a refusal, never anybody else's.
func TestUnlistedTablesGiveBackOnlyTheCallersSeat(t *testing.T) {
	t.Parallel()
	refused := func(t *testing.T, l *Lobby, table uuid.UUID) {
		t.Helper()
		for name, user := range map[string]uuid.UUID{"a stranger": uuid.New(), "a guest": uuid.Nil} {
			if _, seat, err := l.ReclaimByUser(table, user); !errors.Is(err, ErrPlayerNotInGame) {
				t.Errorf("%s got seat %+v, err %v; want ErrPlayerNotInGame", name, seat, err)
			}
		}
	}

	t.Run("practice", func(t *testing.T) {
		l, _, _ := newPracticeLobby(t)
		user := uuid.New()
		human, bot := practiceSeats("user:" + user.String())
		human.UserID = user
		meta, playerID, err := l.CreatePractice(human, bot)
		if err != nil {
			t.Fatal(err)
		}
		if _, seat, err := l.ReclaimByUser(meta.ID, user); err != nil || seat.PlayerID != playerID {
			t.Errorf("the player got seat %v, err %v; want %v", seat.PlayerID, err, playerID)
		}
		refused(t, l, meta.ID)
	})

	t.Run("draft match", func(t *testing.T) {
		s := newDraftStack(t)
		hostTok, user := s.signIn(t, "Ian")
		host := s.create(t, hostTok, `{"set":"syn","seats":2}`)
		id := host.Draft.ID
		base := "/draft/" + id.String()
		_, joined := s.call(t, http.MethodPost, base+"/join", "", `{"invite":"`+host.Draft.Invite+`","name":"Gwen"}`)
		a, b := s.draftSeatOf(t, host.Token), s.draftSeatOf(t, joined.Token)
		s.call(t, http.MethodPost, base+"/start", host.Token, "")
		room := s.lobby.DraftRoom(id)
		pickEverything(t, room, a, b)
		for _, seat := range []uuid.UUID{a, b} {
			if err := room.SubmitDeck(seat, deckOf(t, room, seat)); err != nil {
				t.Fatal(err)
			}
		}
		entry, player := s.matchTable(t, id, a, 1)
		if _, seat, err := s.lobby.ReclaimByUser(entry.meta.ID, user); err != nil || seat.PlayerID != player {
			t.Errorf("the drafter got seat %v, err %v; want %v", seat.PlayerID, err, player)
		}
		refused(t, s.lobby, entry.meta.ID)
	})
}
