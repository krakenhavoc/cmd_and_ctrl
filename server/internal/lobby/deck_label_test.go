package lobby

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAPastedDeckIsNamedOnItsSeat is #9023: a pasted list has no name,
// so its seat takes the library's name for it, in the row the statistics
// read. The name says who the commander is, so only the people who are
// shown that get it.
func TestAPastedDeckIsNamedOnItsSeat(t *testing.T) {
	idx, _, _ := seatCommanderIndex(t)
	srv, l, a, _ := newTestHTTPStackWithCards(t, idx)
	l.SetCardIndex(idx)
	meta, err := l.CreateBy("FNM", uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	alice, bob := joinAs(t, srv, meta, "Alice"), joinAs(t, srv, meta, "Bob")
	resp := postJSON(t, srv, "/games/"+meta.ID.String()+"/decks", alice.Token, uploadDeckRequest{
		Format: "text", Source: "Commander:\n1 Test Commander\nMainboard:\n99 Plains\n", PlayerID: alice.PlayerID,
	})
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload: %d %s", resp.StatusCode, raw)
	}

	l.mu.Lock()
	row := seatRecords(l.games[meta.ID].meta.Players)[0]
	l.mu.Unlock()
	if row.DeckName != "Test Commander" {
		t.Errorf("the seat's row names the deck %q, want the library's name", row.DeckName)
	}
	seen := func(tok string) string {
		t.Helper()
		resp := doGet(t, srv, "/games/"+meta.ID.String(), tok)
		defer resp.Body.Close()
		var m GameMeta
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
		return seatOf(t, m, alice.PlayerID).DeckName
	}
	for who, tok := range map[string]string{"its player": alice.Token, "the table": bob.Token} {
		if got := seen(tok); got != "Test Commander" {
			t.Errorf("%s sees the deck as %q", who, got)
		}
	}
	if got := seen(identifiedToken(t, a, uuid.New())); got != "" {
		t.Errorf("a stranger is told the commander by the deck name: %q", got)
	}
}

// A name read back from the row after a restart is a label again, so a
// restart does not show it to more people.
func TestADeckLabelIsOneAgainAfterARestart(t *testing.T) {
	idx, _, _ := seatCommanderIndex(t)
	for name, label := range map[string]bool{
		"Test Commander": true,
		"Tymna the Weaver / Kraum, Ludevic's Opus": true,
		"Test Commander deck":                      true,
		seatCmdDeckName:                            false,
		"Tymna the Weaver / my favourite":          false,
		"":                                         false,
	} {
		var s SeatInfo
		s.readDeckName(idx, name)
		if (s.deckLabel != "") != label || s.deckNameOnRecord() != name {
			t.Errorf("%q: name %q, label %q; want a label: %v", name, s.DeckName, s.deckLabel, label)
		}
	}
}

// A deck with no commander is labelled with one of its cards, which only
// its own player may read.
func TestAConstructedLabelIsItsPlayersAlone(t *testing.T) {
	list := &deck.List{Mainboard: []cards.Card{{Name: "Plains", TypeLine: "Basic Land — Plains"}, {Name: "Lightning Bolt", TypeLine: "Instant"}}}
	label := fallbackDeckName(list, game.FormatStandard)
	if !strings.HasSuffix(label, " deck") {
		t.Fatalf("label %q", label)
	}
	gameID, me, other := uuid.New(), uuid.New(), uuid.New()
	meta := GameMeta{ID: gameID, Players: []SeatInfo{{PlayerID: me, deckLabel: label}}}
	for p, want := range map[uuid.UUID]string{me: label, other: ""} {
		got := redactMetaFor(auth.Principal{Role: auth.RolePlayer, GameID: gameID, PlayerID: p}, false, gameID, meta)
		if got.Players[0].DeckName != want {
			t.Errorf("deck name %q, want %q", got.Players[0].DeckName, want)
		}
	}
	if meta.Players[0].DeckName != "" {
		t.Error("the caller's seats were changed")
	}
}
