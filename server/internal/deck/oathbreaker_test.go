package deck

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oathbreaker_test.go: the Oathbreaker deck check (#8522). One test per
// rule oathbreaker.go enforces: the 60 cards, singleton (CR 903.5b's
// rule), the Oathbreaker as a planeswalker card, one signature spell
// that is an instant or sorcery inside the Oathbreaker's colour identity
// (CR 903.4), every card inside that identity (CR 903.5c), and the "oathbreaker"
// legality as the banned list.

func oathCard(name, typeLine string, colors ...string) cards.Card {
	return cards.Card{
		ID:            uuid.New(),
		OracleID:      uuid.New(),
		Name:          name,
		TypeLine:      typeLine,
		ColorIdentity: colors,
		Legalities:    map[string]string{"commander": "legal", "oathbreaker": "legal"},
	}
}

// oathDeck is a legal Oathbreaker deck: a red planeswalker, a red
// signature spell, 38 singleton red cards and 20 Mountains.
func oathDeck() *List {
	list := &List{
		Commanders: []cards.Card{
			oathCard("Chandra, Torch of Defiance", "Legendary Planeswalker — Chandra", "R"),
			oathCard("Lightning Bolt", "Instant", "R"),
		},
	}
	for i := 0; i < 38; i++ {
		list.Mainboard = append(list.Mainboard, oathCard(fmt.Sprintf("Red Card %d", i), "Creature — Goblin", "R"))
	}
	list.Mainboard = append(list.Mainboard, copies(oathCard("Mountain", "Basic Land — Mountain", "R"), 20)...)
	return list
}

func validateOath(list *List) error { return Validate(list, game.FormatOathbreaker) }

func TestOathbreakerHappyPath(t *testing.T) {
	if err := validateOath(oathDeck()); err != nil {
		t.Fatalf("a legal Oathbreaker deck: %v", err)
	}
	// The signature spell may come first in the command-zone rows.
	list := oathDeck()
	list.Commanders[0], list.Commanders[1] = list.Commanders[1], list.Commanders[0]
	if err := validateOath(list); err != nil {
		t.Fatalf("spell listed before the Oathbreaker: %v", err)
	}
}

func TestOathbreakerFormatRow(t *testing.T) {
	spec, ok := game.LookupFormat(game.FormatOathbreaker)
	if !ok {
		t.Fatal("no oathbreaker format row")
	}
	if !spec.Oathbreaker || !spec.NoCommanderDamage {
		t.Errorf("spec = %+v; want the Oathbreaker and no-commander-damage flags", spec)
	}
	for _, other := range game.Formats() {
		if other.Format != game.FormatOathbreaker && (other.Oathbreaker || other.NoCommanderDamage) {
			t.Errorf("%s carries an Oathbreaker flag", other.Format)
		}
	}
	if spec.StartingLife != 20 || spec.MaxSeats != game.MaxPlayers || !spec.CommanderExpected {
		t.Errorf("spec = %+v; want 20 life, %d seats, a commander", spec, game.MaxPlayers)
	}
	if d := spec.Deck; d.MinCards != 60 || !d.ExactCards || d.MaxCopies != 1 || d.Legality != "oathbreaker" {
		t.Errorf("deck rules = %+v", d)
	}
}

func TestOathbreakerExactlySixty(t *testing.T) {
	for _, n := range []int{-1, 1} {
		list := oathDeck()
		if n < 0 {
			list.Mainboard = list.Mainboard[:len(list.Mainboard)-1]
		} else {
			list.Mainboard = append(list.Mainboard, oathCard("Mountain", "Basic Land — Mountain", "R"))
		}
		err := validateOath(list)
		assertHasViolation(t, err, CodeWrongCardCount)
		if want := fmt.Sprintf("%d cards", 60+n); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("message %v should name %s", err, want)
		}
	}
}

func TestOathbreakerSingleton(t *testing.T) {
	list := oathDeck()
	list.Mainboard[1] = list.Mainboard[0]
	assertHasViolation(t, validateOath(list), CodeSingleton)

	// The signature spell counts too: a second copy in the deck.
	list = oathDeck()
	list.Mainboard[0] = list.Commanders[1]
	assertHasViolation(t, validateOath(list), CodeSingleton)
}

func TestOathbreakerMustBeAPlaneswalker(t *testing.T) {
	list := oathDeck()
	list.Commanders[0] = oathCard("Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", "R")
	assertHasViolation(t, validateOath(list), CodeNotLegalCommander)
}

func TestOathbreakerNeedsOneOathbreaker(t *testing.T) {
	list := oathDeck()
	list.Commanders = list.Commanders[1:]
	list.Mainboard = append(list.Mainboard, oathCard("Mountain", "Basic Land — Mountain", "R"))
	assertHasViolation(t, validateOath(list), CodeMissingCommander)

	list = oathDeck()
	list.Commanders = append(list.Commanders, oathCard("Jaya Ballard", "Legendary Planeswalker — Jaya", "R"))
	list.Mainboard = list.Mainboard[:len(list.Mainboard)-1]
	assertHasViolation(t, validateOath(list), CodeTooManyCommanders)
}

func TestOathbreakerNeedsOneSignatureSpell(t *testing.T) {
	list := oathDeck()
	list.Commanders = list.Commanders[:1]
	list.Mainboard = append(list.Mainboard, oathCard("Mountain", "Basic Land — Mountain", "R"))
	assertHasViolation(t, validateOath(list), CodeMissingSignatureSpell)

	list = oathDeck()
	list.Commanders = append(list.Commanders, oathCard("Fireball", "Sorcery", "R"))
	list.Mainboard = list.Mainboard[:len(list.Mainboard)-1]
	assertHasViolation(t, validateOath(list), CodeTooManySignatureSpells)
}

func TestOathbreakerSignatureSpellInsideIdentity(t *testing.T) {
	list := oathDeck()
	list.Commanders[1] = oathCard("Counterspell", "Instant", "U")
	err := validateOath(list)
	assertHasViolation(t, err, CodeColorIdentity)
	if err == nil || !strings.Contains(err.Error(), "signature spell") {
		t.Errorf("message %v should name the signature spell", err)
	}
}

func TestOathbreakerDeckInsideIdentity(t *testing.T) {
	list := oathDeck()
	list.Mainboard[0] = oathCard("Llanowar Elves", "Creature — Elf Druid", "G")
	assertHasViolation(t, validateOath(list), CodeColorIdentity)
}

func TestOathbreakerBannedList(t *testing.T) {
	list := oathDeck()
	banned := oathCard("Ad Nauseam", "Instant", "B")
	banned.ColorIdentity = []string{"R"}
	banned.Legalities["oathbreaker"] = "banned"
	list.Mainboard[0] = banned
	err := validateOath(list)
	assertHasViolation(t, err, CodeNotLegalInFormat)
	if err == nil || !strings.Contains(err.Error(), "banned in Oathbreaker") {
		t.Errorf("message %v should say banned in Oathbreaker", err)
	}
	// A Casual table accepts it (seam S7-32).
	if err := ValidateAt(list, Table{Format: game.FormatOathbreaker, Casual: true}); err != nil {
		t.Errorf("casual: %v", err)
	}
}

// TestOathbreakerCommanderLegalityIsNotRead: a card banned in Commander
// but legal in Oathbreaker is legal here (the two lists differ).
func TestOathbreakerCommanderLegalityIsNotRead(t *testing.T) {
	list := oathDeck()
	list.Mainboard[0].Legalities = map[string]string{"commander": "banned", "oathbreaker": "legal"}
	if err := validateOath(list); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestOathbreakerSeatsTheSignatureSpell(t *testing.T) {
	out := oathDeck().ToGameCards()
	var walker, spell *game.Card
	for i := range out {
		switch out[i].Name {
		case "Chandra, Torch of Defiance":
			walker = &out[i]
		case "Lightning Bolt":
			spell = &out[i]
		}
	}
	if walker == nil || !walker.IsCommander || walker.IsSignatureSpell {
		t.Fatalf("Oathbreaker seated as %+v", walker)
	}
	// The spell keeps IsCommander, for the command-zone cast and tax.
	if spell == nil || !spell.IsCommander || !spell.IsSignatureSpell {
		t.Fatalf("signature spell seated as %+v", spell)
	}
}

func TestParseTextSignatureSpellHeading(t *testing.T) {
	src := "Oathbreaker:\n1 Chandra, Torch of Defiance\n\nSignature Spell:\n1 Lightning Bolt\n\nDeck:\n20 Mountain\n"
	entries, err := ParseText(src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range entries {
		got[e.Name] = e.IsCommander
	}
	if !got["Chandra, Torch of Defiance"] || !got["Lightning Bolt"] || got["Mountain"] {
		t.Errorf("command-zone rows = %v", got)
	}
}

func TestParseMoxfieldSignatureSpellsBoard(t *testing.T) {
	raw := `{"name":"Oath","boards":{
		"commanders":{"cards":{"a":{"quantity":1,"card":{"name":"Chandra, Torch of Defiance"}}}},
		"signatureSpells":{"cards":{"b":{"quantity":1,"card":{"name":"Lightning Bolt"}}}},
		"mainboard":{"cards":{"c":{"quantity":20,"card":{"name":"Mountain"}}}}}}`
	_, entries, err := ParseMoxfield([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if want := e.Name != "Mountain"; e.IsCommander != want {
			t.Errorf("%s: IsCommander = %v, want %v", e.Name, e.IsCommander, want)
		}
	}
}

func TestArchidektSignatureSpellCategory(t *testing.T) {
	if archidektBoard([]string{"Signature Spell"}) != boardCommander {
		t.Error("a Signature Spell category is not a command-zone row")
	}
}

// TestCommanderRefusesASignatureSpell: at a Commander table an instant
// in the command zone is still no commander.
func TestCommanderRefusesASignatureSpell(t *testing.T) {
	list := oathDeck()
	assertHasViolation(t, Validate(list, game.FormatCommander), CodeNotLegalCommander)
}

// TestOathbreakerRefusesAnotherFormatsDeck: a Commander deck (a creature
// commander, 100 cards) and a Standard deck (no commander) pasted at an
// Oathbreaker table get one clear message saying the deck is not an
// Oathbreaker deck, not a violation per card (#8522).
func TestOathbreakerRefusesAnotherFormatsDeck(t *testing.T) {
	commander := &List{Commanders: []cards.Card{
		oathCard("Atraxa, Praetors' Voice", "Legendary Creature — Phyrexian Angel Horror", "W", "U", "B", "G"),
	}}
	for i := 0; i < 59; i++ {
		commander.Mainboard = append(commander.Mainboard, oathCard(fmt.Sprintf("Card %d", i), "Creature — Elf", "G", "U"))
	}
	commander.Mainboard = append(commander.Mainboard, copies(oathCard("Forest", "Basic Land — Forest", "G"), 40)...)

	standard := &List{}
	for i := 0; i < 15; i++ {
		standard.Mainboard = append(standard.Mainboard, copies(oathCard(fmt.Sprintf("Card %d", i), "Instant", "U"), 4)...)
	}

	for name, list := range map[string]*List{"commander": commander, "standard": standard} {
		err := validateOath(list)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("%s deck: err = %v; want a ValidationError", name, err)
		}
		if len(ve.Violations) != 1 || ve.Violations[0].Code != CodeNotAnOathbreakerDeck {
			t.Fatalf("%s deck: violations = %+v; want only %s", name, ve.Violations, CodeNotAnOathbreakerDeck)
		}
		if msg := ve.Violations[0].Message; !strings.Contains(msg, "isn't an Oathbreaker deck") || !strings.Contains(msg, "Signature Spell:") {
			t.Errorf("%s deck: message %q should say it isn't an Oathbreaker deck and how to list one", name, msg)
		}
	}

	// An attempt at the format keeps its card-by-card report: a
	// planeswalker with no spell, or a spell under a creature.
	list := oathDeck()
	list.Commanders = list.Commanders[:1]
	assertHasViolation(t, validateOath(list), CodeMissingSignatureSpell)
	list = oathDeck()
	list.Commanders[0] = oathCard("Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", "R")
	assertHasViolation(t, validateOath(list), CodeNotLegalCommander)
}
