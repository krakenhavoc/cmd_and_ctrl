package deck

import (
	"errors"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// preview_test.go: a deck of spoiled Nauctis: The Sunken Realm cards
// (#8363). Scryfall marks a preview card not_legal in every format until
// its release date, so an ordinary table refuses it, saying the card is
// not out yet and that a Casual table plays it now; a Casual table seats
// the deck.

// fixToday pins the date the preview check reads.
func fixToday(t *testing.T, date string) {
	t.Helper()
	was := today
	today = func() string { return date }
	t.Cleanup(func() { today = was })
}

// nauctisCard is a spoiled card as Scryfall lists it before release.
func nauctisCard(name, typeLine string, colors ...string) cards.Card {
	c := basicLegal(name, typeLine, colors...)
	c.SetCode = "nau"
	c.ReleasedAt = "2027-02-05"
	c.Legalities = map[string]string{"commander": "not_legal", "standard": "not_legal"}
	return c
}

// nauctisDeck is a 100-card Sultai deck led by Xeketh with the spoiled
// cards of its colours, and the nac reprint of Crucible of Worlds, which
// is legal because the card is old.
func nauctisDeck() (*List, []string) {
	list := buildValidDeck()
	list.Commanders = []cards.Card{nauctisCard("Xeketh, Revenist Faithful", "Legendary Creature — Squid Warlock", "B", "G", "U")}
	spoiled := []cards.Card{
		nauctisCard("Tecton, Malignant Ruin", "Legendary Creature — Elemental Kraken", "B"),
		nauctisCard("Salinae, the Ocean Mother", "Legendary Creature — Whale God", "U"),
		nauctisCard("The Noble Serpent", "Legendary Creature — Serpent Noble", "B", "G", "U"),
		nauctisCard("Abyssal Lotus", "Artifact"),
		nauctisCard("Ring of Unity", "Artifact"),
	}
	names := make([]string, 0, len(spoiled))
	for i, c := range spoiled {
		list.Mainboard[i] = c
		names = append(names, c.Name)
	}
	crucible := basicLegal("Crucible of Worlds", "Artifact")
	crucible.SetCode, crucible.ReleasedAt = "nac", "2027-02-05"
	list.Mainboard[len(spoiled)] = crucible
	for i := range list.Mainboard {
		if list.Mainboard[i].Name == "Plains" {
			list.Mainboard[i] = basicLegal("Island", "Basic Land — Island", "U")
		}
	}
	for i := len(spoiled) + 1; i < 39; i++ {
		list.Mainboard[i].ColorIdentity = []string{"U"}
	}
	return list, names
}

func TestSpoiledCardsPlayAtACasualTable(t *testing.T) {
	fixToday(t, "2026-12-26")
	list, _ := nauctisDeck()
	if err := ValidateAt(list, Table{Format: game.FormatCommander, Casual: true}); err != nil {
		t.Fatalf("a Casual table refused the Nauctis deck: %v", err)
	}
}

func TestSpoiledCardsAtAnOrdinaryTableSayTheyAreNotOutYet(t *testing.T) {
	fixToday(t, "2026-12-26")
	list, spoiled := nauctisDeck()
	err := ValidateAt(list, Table{Format: game.FormatCommander})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("an ordinary table accepted the Nauctis deck: %v", err)
	}
	byCard := map[string]Violation{}
	var cmd *Violation
	for i, v := range ve.Violations {
		if v.Code == CodeNotLegalCommander {
			cmd = &ve.Violations[i]
			continue
		}
		byCard[v.Card] = v
	}
	wantSaid := func(v Violation) {
		t.Helper()
		for _, want := range []string{"not released yet", "2027-02-05", "spoiled cards can be tested", "Casual: any card"} {
			if !strings.Contains(v.Message, want) {
				t.Errorf("%s: %q does not say %q", v.Card, v.Message, want)
			}
		}
	}
	if cmd == nil || cmd.Card != "Xeketh, Revenist Faithful" {
		t.Fatalf("the spoiled commander was not refused as a commander: %+v", ve.Violations)
	}
	wantSaid(*cmd)
	for _, name := range append(spoiled, "Xeketh, Revenist Faithful") {
		v, ok := byCard[name]
		if !ok || v.Code != CodeNotLegalInFormat {
			t.Errorf("%s was not refused: %+v", name, ve.Violations)
			continue
		}
		wantSaid(v)
	}
	if v, ok := byCard["Crucible of Worlds"]; ok {
		t.Errorf("the legal reprint was refused: %+v", v)
	}
}

func TestAReleasedCardThatIsNotLegalKeepsThePlainMessage(t *testing.T) {
	fixToday(t, "2027-02-06")
	list, _ := nauctisDeck()
	err := ValidateAt(list, Table{Format: game.FormatCommander})
	if err == nil {
		t.Fatal("not_legal cards were accepted")
	}
	if msg := err.Error(); strings.Contains(msg, "not released yet") || !strings.Contains(msg, "Casual: any card") {
		t.Errorf("after release the refusal should be the plain one naming the Casual option: %v", msg)
	}
}

func TestASpoiledCardAtAStandardTableSaysItIsNotOutYet(t *testing.T) {
	fixToday(t, "2026-12-26")
	c := nauctisCard("Abyssal Lotus", "Artifact")
	if msg := notLegalMessage(c, "standard", c.Legalities["standard"]); !strings.Contains(msg, "not released yet (it comes out 2027-02-05)") ||
		!strings.Contains(msg, "not legal in Standard") || !strings.Contains(msg, "Casual: any card") {
		t.Errorf("standard refusal = %q", msg)
	}
	banned := c
	banned.Legalities = map[string]string{"commander": "banned"}
	if msg := notLegalMessage(banned, "commander", "banned"); strings.Contains(msg, "not released") {
		t.Errorf("a banned card is not early: %q", msg)
	}
}
