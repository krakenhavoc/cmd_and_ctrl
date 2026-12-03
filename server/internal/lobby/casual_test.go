package lobby

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// casual_test.go: the Casual table option through the lobby (seam
// S7-32, #6479). A deck holding a card not legal in Commander is
// refused at an ordinary table, with a message naming the option, and
// seated at a Casual one, a bot's deck included; the option is not
// turned off under a seated deck.

// unDeckSource is a Commander list with one Un card in it.
const unDeckSource = "Commander:\n1 Test Commander\nMainboard:\n1 Bureaucracy\n98 Plains\n"

func newCasualStack(t *testing.T) *tableStack {
	t.Helper()
	s := newTableStack(t)
	s.cards.Put(cards.Card{
		ID: uuid.New(), Name: "Bureaucracy", TypeLine: "Enchantment", ColorIdentity: []string{"W"},
		Legalities: map[string]string{"commander": "not_legal"},
	})
	return s
}

func commanderTable(t *testing.T, s *tableStack) createGameResponse {
	t.Helper()
	code, out, _, raw := s.create(t, s.admin(t), createGameRequest{Name: "pod"})
	if code != http.StatusCreated {
		t.Fatalf("create a Commander table: %d %s", code, raw)
	}
	return out
}

func TestCasualTableSeatsANotLegalCardAndAnOrdinaryTableRefusesIt(t *testing.T) {
	s := newCasualStack(t)
	tbl := commanderTable(t, s)
	alice := seatAt(t, s, tbl.GameMeta, "Alice")

	code, raw := uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Format: "text", Source: unDeckSource})
	if code != http.StatusUnprocessableEntity || !strings.Contains(raw, "not_legal_in_format") || !strings.Contains(raw, "Casual") {
		t.Fatalf("an Un card at an ordinary table: %d %s, want 422 naming the Casual option", code, raw)
	}

	on := true
	if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("turning Casual on: %v", err)
	}
	if dt, err := s.lobby.DeckTable(tbl.ID); err != nil || !dt.Casual {
		t.Fatalf("DeckTable = %+v, %v; want Casual", dt, err)
	}
	if code, raw = uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Format: "text", Source: unDeckSource}); code != http.StatusOK {
		t.Fatalf("an Un card at a Casual table: %d %s", code, raw)
	}

	// A bot seat is checked against the same table.
	resp := postJSON(t, s.srv, "/games/"+tbl.ID.String()+"/seats/bot", s.admin(t),
		addBotRequest{Tier: "random", Source: unDeckSource, Name: "Robo"})
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		t.Errorf("a bot with an Un card at a Casual table: %d %s", resp.StatusCode, bodyOf(resp))
	} else {
		resp.Body.Close()
	}
}

func TestBotWithANotLegalCardIsRefusedAtAnOrdinaryTable(t *testing.T) {
	s := newCasualStack(t)
	tbl := commanderTable(t, s)
	resp := postJSON(t, s.srv, "/games/"+tbl.ID.String()+"/seats/bot", s.admin(t),
		addBotRequest{Tier: "random", Source: unDeckSource, Name: "Robo"})
	body := bodyOf(resp)
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "not_legal_in_format") {
		t.Errorf("a bot with an Un card at an ordinary table: %d %s, want 422", resp.StatusCode, body)
	}
}

func TestCasualCannotBeTurnedOffUnderASeatedDeck(t *testing.T) {
	s := newCasualStack(t)
	tbl := commanderTable(t, s)
	on, off := true, false

	// Nobody has a deck: the host may change their mind both ways.
	for _, v := range []*bool{&on, &off, &on} {
		if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: v}); err != nil {
			t.Fatalf("Casual=%v with no decks: %v", *v, err)
		}
	}
	alice := seatAt(t, s, tbl.GameMeta, "Alice")
	if code, raw := uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Format: "text", Source: unDeckSource}); code != http.StatusOK {
		t.Fatalf("upload: %d %s", code, raw)
	}
	if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: &off}); !errors.Is(err, ErrCasualDecksLoaded) {
		t.Fatalf("turning Casual off under a seated deck = %v, want ErrCasualDecksLoaded", err)
	}
	req, _ := http.NewRequest(http.MethodPatch, s.srv.URL+"/games/"+tbl.ID.String()+"/settings", strings.NewReader(`{"casual":false}`))
	req.Header.Set("Authorization", "Bearer "+s.admin(t))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("PATCH casual off under a seated deck: %d %s, want 422", resp.StatusCode, bodyOf(resp))
	} else {
		resp.Body.Close()
	}
	if st, _ := s.lobby.Settings(tbl.ID); !st.Casual {
		t.Error("the refused change turned Casual off")
	}
	// Naming the value it has is not a change.
	if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: &on, UndoLimit: intp(3)}); err != nil {
		t.Errorf("a patch naming the current Casual value: %v", err)
	}
}

func TestSavedSetupCarriesCasual(t *testing.T) {
	ts := game.DefaultTableSettings()
	if p := completeSettingsPatch(ts); p.Casual == nil || *p.Casual {
		t.Errorf("a default table's setup Casual = %v, want false", p.Casual)
	}
	ts.Casual = true
	if p := completeSettingsPatch(ts); p.Casual == nil || !*p.Casual {
		t.Errorf("a Casual table's setup Casual = %v, want true", p.Casual)
	}
}
