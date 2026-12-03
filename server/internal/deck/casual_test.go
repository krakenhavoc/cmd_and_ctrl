package deck

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// casual_test.go covers seam S7-32: a Casual table (game.TableSettings.
// Casual) accepts cards Scryfall marks not legal or banned in the
// table's format; every other table refuses them with a message that
// names the option. The deck's shape is the format's either way.

// unCard is an Un-set card: not legal in any format.
func unCard(name, typeLine string, colors ...string) cards.Card {
	c := basicLegal(name, typeLine, colors...)
	c.Legalities = map[string]string{"commander": "not_legal", "standard": "not_legal"}
	return c
}

func TestCasualTableAcceptsAnUnCardAndAnOrdinaryTableRefusesIt(t *testing.T) {
	list := buildValidDeck()
	list.Mainboard[0] = unCard("Bureaucracy", "Enchantment", "U")
	list.Mainboard[1] = cards.Card{
		Name:          "Iona, Shield of Emeria",
		TypeLine:      "Legendary Creature",
		ColorIdentity: []string{"W"},
		Legalities:    map[string]string{"commander": "banned"},
	}

	err := ValidateAt(list, Table{Format: game.FormatCommander})
	assertHasViolation(t, err, CodeNotLegalInFormat)
	if !strings.Contains(err.Error(), "Casual") {
		t.Errorf("the refusal does not name the Casual option: %v", err)
	}
	if err := Validate(list, game.FormatCommander); err == nil {
		t.Error("Validate (no table) accepted a not-legal card")
	}

	if err := ValidateAt(list, Table{Format: game.FormatCommander, Casual: true}); err != nil {
		t.Errorf("a Casual table refused the deck: %v", err)
	}
}

func TestCasualTableAcceptsAnUnCommanderButStillNeedsALegendary(t *testing.T) {
	list := buildValidDeck()
	list.Commanders = []cards.Card{unCard("Grand Calcutron", "Legendary Creature — Robot", "W", "U", "B", "G")}
	assertHasViolation(t, ValidateAt(list, Table{}), CodeNotLegalCommander)
	if err := ValidateAt(list, Table{Casual: true}); err != nil {
		t.Errorf("a Casual table refused an Un legendary commander: %v", err)
	}

	// Casual lifts the card pool, not the commander rule.
	list.Commanders = []cards.Card{unCard("Chicken Egg", "Creature — Egg", "R")}
	assertHasViolation(t, ValidateAt(list, Table{Casual: true}), CodeNotLegalCommander)
}

func TestCasualTableKeepsTheDeckShape(t *testing.T) {
	list := buildValidDeck()
	list.Mainboard[0] = unCard("Bureaucracy", "Enchantment", "U")
	list.Mainboard[1] = unCard("Bureaucracy", "Enchantment", "U")
	assertHasViolation(t, ValidateAt(list, Table{Casual: true}), CodeSingleton)

	list = buildValidDeck()
	list.Mainboard = list.Mainboard[:50]
	list.Mainboard[0] = unCard("Bureaucracy", "Enchantment", "U")
	assertHasViolation(t, ValidateAt(list, Table{Casual: true}), CodeWrongCardCount)

	list = buildValidDeck()
	list.Mainboard[0] = unCard("Mons's Goblin Raiders", "Creature — Goblin", "R")
	assertHasViolation(t, ValidateAt(list, Table{Casual: true}), CodeColorIdentity)
}

func TestCasualConstructedTableAcceptsAnyCardButKeepsTheFourCopyRule(t *testing.T) {
	list := standardDeck()
	list.Mainboard = list.Mainboard[4:] // drop one four-of
	list.Mainboard = append(list.Mainboard, copies(unCard("Lava Dart Jr.", "Instant", "R"), 4)...)
	assertHasViolation(t, ValidateAt(list, Table{Format: game.FormatStandard}), CodeNotLegalInFormat)
	if err := ValidateAt(list, Table{Format: game.FormatStandard, Casual: true}); err != nil {
		t.Errorf("a Casual Standard table refused the deck: %v", err)
	}
	list.Mainboard = append(list.Mainboard, unCard("Lava Dart Jr.", "Instant", "R"))
	assertHasViolation(t, ValidateAt(list, Table{Format: game.FormatStandard, Casual: true}), CodeTooManyCopies)
}

func TestTableOfReadsTheTableSettings(t *testing.T) {
	s := game.DefaultTableSettings()
	if got := TableOf(s); got != (Table{Format: game.FormatCommander}) {
		t.Errorf("TableOf(defaults) = %+v", got)
	}
	s.Casual = true
	s.Format = game.FormatStandard
	if got := TableOf(s); got != (Table{Format: game.FormatStandard, Casual: true}) {
		t.Errorf("TableOf(casual standard) = %+v", got)
	}
}
