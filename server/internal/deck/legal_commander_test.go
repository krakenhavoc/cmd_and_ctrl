package deck

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// legal_commander_test.go — #7885: which cards may lead a Commander deck
// (CR 903.3, 903.3a), and the commander's own place in the singleton rule
// (CR 903.5b).

// leadCard is a Commander-legal card with a printed power ("" for none)
// and rules text.
func leadCard(name, typeLine, power, text string) cards.Card {
	c := basicLegal(name, typeLine)
	c.Power, c.Toughness, c.OracleText = power, power, text
	return c
}

// facedCard is a card of two faces, as Scryfall writes one: the joined type
// line on top, and the text and power on the faces.
func facedCard(layout string, front, back cards.CardFace) cards.Card {
	c := basicLegal(front.Name+" // "+back.Name, front.TypeLine+" // "+back.TypeLine)
	c.Layout, c.CardFaces = layout, []cards.CardFace{front, back}
	return c
}

// wastesDeck is 99 Wastes under the commanders.
func wastesDeck(commanders ...cards.Card) *List {
	list := &List{Commanders: commanders}
	for len(list.Commanders)+len(list.Mainboard) < 100 {
		list.Mainboard = append(list.Mainboard, basicLegal("Wastes", "Basic Land"))
	}
	return list
}

func TestCardsThatMayLeadADeck(t *testing.T) {
	for _, c := range []cards.Card{
		leadCard("Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", "3", ""),
		leadCard("Lord Windgrace", "Legendary Planeswalker — Windgrace", "", "+2: Discard a card, then draw a card.\nLord Windgrace can be your commander."),
		leadCard("The Magical City, New", "Legendary Land", "", "The Magical City, New can be your Commander. (Commander tax still applies.)"),
		leadCard("The Tale of Jimothy", "Enchantment — Saga", "", "The Tale of Jimothy can be your commander. If it is, Jimothy is also your commander."),
		leadCard("Parhelion II", "Legendary Artifact — Vehicle", "5", "Crew 4"),
		leadCard("The Seriema", "Legendary Artifact — Spacecraft", "5", "Station"),
		facedCard("modal_dfc",
			cards.CardFace{Name: "Esika, God of the Tree", TypeLine: "Legendary Creature — God", Power: "1"},
			cards.CardFace{Name: "The Prismatic Bridge", TypeLine: "Legendary Enchantment"}),
		facedCard("adventure",
			cards.CardFace{Name: "Kellan, the Fae-Blooded", TypeLine: "Legendary Creature — Human Faerie", Power: "2"},
			cards.CardFace{Name: "Birthright Boon", TypeLine: "Sorcery — Adventure"}),
		facedCard("flip",
			cards.CardFace{Name: "Kuon, Ogre Ascendant", TypeLine: "Legendary Creature — Ogre Monk", Power: "2"},
			cards.CardFace{Name: "Kuon's Essence", TypeLine: "Legendary Enchantment"}),
	} {
		if err := Validate(wastesDeck(c), ""); err != nil {
			t.Errorf("%s (%s) is refused: %v", c.Name, c.TypeLine, err)
		}
	}
}

func TestCardsThatMayNotLeadADeck(t *testing.T) {
	const wrongType = "not a legendary creature, Vehicle or Spacecraft"
	for _, tc := range []struct {
		card cards.Card
		why  string
	}{
		{leadCard("The One Ring", "Legendary Artifact", "", "Indestructible"), wrongType},
		{leadCard("Teferi, Hero of Dominaria", "Legendary Planeswalker — Teferi", "", "+1: Draw a card."), wrongType},
		{leadCard("Urza's Ruinous Blast", "Legendary Sorcery", "", "Exile all nonland permanents that aren't legendary."), wrongType},
		{leadCard("Hypothetical Hulk", "Legendary Artifact — Spacecraft", "", "Station"), wrongType},
		{leadCard("Smuggler's Copter", "Artifact — Vehicle", "3", "Crew 1"), "it is not legendary"},
		{facedCard("transform",
			cards.CardFace{Name: "Westvale Abbey", TypeLine: "Land"},
			cards.CardFace{Name: "Ormendahl, Profane Prince", TypeLine: "Legendary Creature — Demon", Power: "9"}),
			"only its front face counts"},
	} {
		// The rule is the format's, so a Casual table keeps it.
		for _, casual := range []bool{false, true} {
			var msg string
			for _, v := range violationsOf(t, ValidateAt(wastesDeck(tc.card), Table{Casual: casual})) {
				if v.Code == CodeNotLegalCommander && v.Card == tc.card.Name {
					msg = v.Message
				}
			}
			if !strings.Contains(msg, tc.why) {
				t.Errorf("%s, casual %v: message %q, want it to say %q", tc.card.Name, casual, msg, tc.why)
			}
		}
	}
}

func TestABannedCommanderIsSaidToBeBanned(t *testing.T) {
	c := leadCard("Golos, Tireless Pilgrim", "Legendary Artifact Creature — Scout", "3", "")
	c.Legalities = map[string]string{"commander": "banned"}
	if err := Validate(wastesDeck(c), ""); err == nil || !strings.Contains(err.Error(), "cannot be a commander: it is banned") {
		t.Errorf("got %v", err)
	}
	if err := ValidateAt(wastesDeck(c), Table{Casual: true}); err != nil {
		t.Errorf("a Casual table refused it: %v", err)
	}
}

// Precious makes a legendary noncreature artifact the second commander; the
// card is a playtest card, so the pair is a Casual table's, and there the
// artifact may be from outside Commander's card pool too.
func TestPreciousArtifactLeadsOnlyBesideItsPartner(t *testing.T) {
	ring := leadCard("The One Ring", "Legendary Artifact", "", "Indestructible")
	ring.Legalities = map[string]string{"commander": "not_legal"}
	if err := ValidateAt(wastesDeck(ormacar, ring), Table{Casual: true}); err != nil {
		t.Errorf("the pair is refused: %v", err)
	}
	assertHasViolation(t, ValidateAt(wastesDeck(ring), Table{Casual: true}), CodeNotLegalCommander)
}

func TestTheCommanderCountsForTheSingletonRule(t *testing.T) {
	krenko := leadCard("Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", "3", "")
	anyRat := leadCard("Rat Boss", "Legendary Creature — Rat", "2", "A deck can have any number of cards named Rat Boss.")
	cheddar := leadCard("Mister Cheddar", "Legendary Creature — Sliver", "2",
		"As long as Mister Cheddar is your commander, Sliver cards in your deck have \"Your deck may contain any number of this card.\"")
	cid := leadCard("Upto Seven", "Legendary Creature — Dwarf", "2", "A deck can have up to seven cards named Upto Seven.")
	for _, tc := range []struct {
		name    string
		cmd     cards.Card
		more    int
		refused bool
	}{
		{"only in the command zone", krenko, 0, false},
		{"again in the 99", krenko, 1, true},
		{"any number of copies", anyRat, 5, false},
		{"any number by the commander's rule", cheddar, 5, false},
		{"seven with the commander", cid, 6, false},
		{"eight with the commander", cid, 7, true},
	} {
		list := wastesDeck(tc.cmd)
		for i := range tc.more {
			list.Mainboard[i] = tc.cmd
		}
		found := false
		for _, v := range violationsOf(t, Validate(list, "")) {
			found = found || (v.Code == CodeSingleton && v.Card == tc.cmd.Name)
		}
		if found != tc.refused {
			t.Errorf("%s: singleton violation %v, want %v", tc.name, found, tc.refused)
		}
	}
}
