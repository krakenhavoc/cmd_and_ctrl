package lobby

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// preview_cards_test.go: spoiled cards through the lobby, the way a
// player brings them (#8363). A pasted Commander list led by a
// Nauctis: The Sunken Realm legend, holding the set's other spoiled cards
// of its colours, is refused at an ordinary table with a message saying
// the cards are not released yet and that a Casual table plays them, and
// is seated at a Casual table.
//
// The cards are the real ones (names and oracle ids). Their release date
// is set a month ahead of the test's clock rather than to 2027-02-05, so
// the test still describes a preview card after the set is out.

const nauctisDeckSource = "Commander:\n1 Xeketh, Revenist Faithful\n" +
	"Mainboard:\n1 Tecton, Malignant Ruin\n1 Salinae, the Ocean Mother\n1 The Noble Serpent\n" +
	"1 Abyssal Lotus\n1 Ring of Unity\n1 Crucible of Worlds\n93 Island\n"

func putNauctisCards(t *testing.T, s *tableStack) {
	t.Helper()
	release := time.Now().UTC().AddDate(0, 1, 0).Format("2006-01-02")
	notLegal := map[string]string{"commander": "not_legal", "standard": "not_legal"}
	spoiled := []struct {
		oracle, name, typeLine string
		colors                 []string
	}{
		{"b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74", "Xeketh, Revenist Faithful", "Legendary Creature — Squid Warlock", []string{"B", "G", "U"}},
		{"2ffc69c3-04bf-4f28-8739-fffd13350300", "Tecton, Malignant Ruin", "Legendary Creature — Elemental Kraken", []string{"B"}},
		{"763382f5-146b-45aa-a306-03406dd6abd6", "Salinae, the Ocean Mother", "Legendary Creature — Whale God", []string{"U"}},
		{"71112e61-a9af-47a9-9798-5bace5b2886c", "The Noble Serpent", "Legendary Creature — Serpent Noble", []string{"B", "G", "U"}},
		{"3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b", "Abyssal Lotus", "Artifact", nil},
		{"27833a39-7a80-4cb4-9c57-88c4b323709a", "Ring of Unity", "Artifact", nil},
	}
	for _, c := range spoiled {
		s.cards.Put(cards.Card{
			ID: uuid.New(), OracleID: uuid.MustParse(c.oracle), Name: c.name, TypeLine: c.typeLine,
			ColorIdentity: c.colors, SetCode: "nau", ReleasedAt: release, Legalities: notLegal,
		})
	}
	// The nac reprint of an old card keeps its legality.
	s.cards.Put(cards.Card{
		ID: uuid.New(), OracleID: uuid.MustParse("33c722cf-b4bf-431f-aefd-ee96241a7fbf"), Name: "Crucible of Worlds",
		TypeLine: "Artifact", SetCode: "nac", ReleasedAt: release, Legalities: map[string]string{"commander": "legal"},
	})
	s.cards.Put(cards.Card{
		ID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", ColorIdentity: []string{"U"},
		Legalities: map[string]string{"commander": "legal"},
	})
}

func TestSpoiledCardsAreRefusedAtAnOrdinaryTableAndSeatedAtACasualOne(t *testing.T) {
	s := newTableStack(t)
	putNauctisCards(t, s)
	tbl := commanderTable(t, s)
	alice := seatAt(t, s, tbl.GameMeta, "Alice")

	code, raw := uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Format: "text", Source: nauctisDeckSource})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("spoiled cards at an ordinary table: %d %s, want 422", code, raw)
	}
	for _, want := range []string{"not_a_legal_commander", "not_legal_in_format", "Abyssal Lotus", "not released yet",
		"spoiled cards can be tested now at a table with the Casual: any card option"} {
		if !strings.Contains(raw, want) {
			t.Errorf("the refusal does not say %q: %s", want, raw)
		}
	}
	if strings.Contains(raw, "Crucible of Worlds") {
		t.Errorf("the legal reprint was refused: %s", raw)
	}

	on := true
	if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("turning Casual on: %v", err)
	}
	if code, raw = uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Format: "text", Source: nauctisDeckSource}); code != http.StatusOK {
		t.Fatalf("spoiled cards at a Casual table: %d %s", code, raw)
	}
}

// The pre-built preview deck (decks.Preview, #8363) is listed with its
// mark, and seated by id at a Casual table only.
func TestThePreviewDeckIsListedMarkedAndSeatsOnlyAtACasualTable(t *testing.T) {
	s := newTableStack(t)
	d := decks.Preview()[0]
	release := time.Now().UTC().AddDate(0, 1, 0).Format("2006-01-02")
	spoiled := map[string]bool{
		"b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74": true, // Xeketh, Revenist Faithful
		"2ffc69c3-04bf-4f28-8739-fffd13350300": true, // Tecton, Malignant Ruin
		"763382f5-146b-45aa-a306-03406dd6abd6": true, // Salinae, the Ocean Mother
		"71112e61-a9af-47a9-9798-5bace5b2886c": true, // The Noble Serpent
		"3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b": true, // Abyssal Lotus
		"27833a39-7a80-4cb4-9c57-88c4b323709a": true, // Ring of Unity
	}
	for i, c := range append([]decks.Card{d.Commander}, d.Mainboard...) {
		identity := make([]string, 0, len(c.Identity))
		for _, ch := range c.Identity {
			identity = append(identity, string(ch))
		}
		card := cards.Card{ID: uuid.New(), Name: c.Name, TypeLine: "Artifact", ColorIdentity: identity,
			Legalities: map[string]string{"commander": "legal"}}
		switch {
		case c.Basic:
			card.TypeLine = "Basic Land — " + c.Name
		case i == 0:
			card.TypeLine = "Legendary Creature — Squid Warlock"
		}
		if c.OracleID != "" {
			card.OracleID = uuid.MustParse(c.OracleID)
		}
		if spoiled[c.OracleID] {
			card.SetCode, card.ReleasedAt = "nau", release
			card.Legalities = map[string]string{"commander": "not_legal"}
		}
		s.cards.Put(card)
	}

	resp := doGet(t, s.srv, "/decks", s.admin(t))
	body := bodyOf(resp)
	if !strings.Contains(body, `"id":"`+d.ID+`"`) || !strings.Contains(body, `"preview":true`) {
		t.Fatalf("GET /decks does not list %s with preview:true: %s", d.ID, body)
	}

	tbl := commanderTable(t, s)
	alice := seatAt(t, s, tbl.GameMeta, "Alice")
	code, raw := uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Deck: d.ID})
	if code != http.StatusUnprocessableEntity || !strings.Contains(raw, "not released yet") || !strings.Contains(raw, "Casual: any card") {
		t.Fatalf("the preview deck at an ordinary table: %d %s, want 422 saying the cards are not out and naming Casual", code, raw)
	}
	on := true
	if _, err := s.lobby.UpdateSettings(tbl.ID, uuid.Nil, game.SettingsPatch{Casual: &on}); err != nil {
		t.Fatalf("turning Casual on: %v", err)
	}
	if code, raw = uploadFor(t, s, tbl.ID, alice, uploadDeckRequest{Deck: d.ID}); code != http.StatusOK {
		t.Fatalf("the preview deck at a Casual table: %d %s", code, raw)
	}
}
