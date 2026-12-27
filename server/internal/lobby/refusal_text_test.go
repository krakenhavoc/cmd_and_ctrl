package lobby

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A refusal's text is shown to a person as it stands, so it never starts
// with the name of the Go package its error came from.
func TestRefusalsDoNotNameAPackage(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		want   string
	}{
		{ErrAlreadySeated, http.StatusConflict, "you already hold a seat at this table"},
		{ErrGameFull, http.StatusConflict, "game is full"},
		{ErrGameArchived, http.StatusConflict, "game is archived"},
		{ErrInvalidReclaim, http.StatusUnauthorized, "invalid or expired reclaim link"},
		{game.ErrNotEnoughPlayers, http.StatusConflict, "not enough players"},
		{fmt.Errorf("lobby: %w", ErrBlockedFromTable), http.StatusForbidden, ErrBlockedFromTable.Error()},
		{httpError(http.StatusNotFound, ErrSpectatorNotWatching.Error()), http.StatusNotFound,
			"that spectator isn't watching this table right now"},
		{httpError(http.StatusBadRequest, "say what the lobby: prefix is"), http.StatusBadRequest, "say what the lobby: prefix is"},
	} {
		w := httptest.NewRecorder()
		writeLobbyError(w, tc.err)
		var body struct{ Error string }
		if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || body.Error != tc.want {
			t.Errorf("%v = %d %q, want %d %q", tc.err, w.Code, body.Error, tc.status, tc.want)
		}
	}
}

// The case a player meets: opening the invite again while seated.
func TestJoiningTwiceSaysSoInPlainWords(t *testing.T) {
	s := newSeatRemoveStack(t)
	meta, _, _ := s.table(t)
	user := uuid.New()
	id := DiscordIdentity{ID: "77", Username: "ben"}
	if _, _, err := s.l.JoinAs(meta.ID, meta.InviteToken, "", id, user); err != nil {
		t.Fatal(err)
	}
	_, _, err := s.l.JoinAs(meta.ID, meta.InviteToken, "", id, user)
	w := httptest.NewRecorder()
	writeLobbyError(w, err)
	if got := w.Body.String(); got != "{\"error\":\"you already hold a seat at this table\"}\n" {
		t.Errorf("body = %q", got)
	}
}
