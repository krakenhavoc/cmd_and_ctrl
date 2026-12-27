package deck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// oathbreaker_partner_test.go: partner Oathbreakers (#8561). One test per
// rule: two Oathbreakers only as a partner pair, one signature spell for
// each, each spell inside its own Oathbreaker's colour identity (CR 903.4
// by analogy), and the deck inside the pair's combined identity (CR
// 903.5c's rule, by analogy).

func walkerWithText(name, text string, colors ...string) cards.Card {
	c := oathCard(name, "Legendary Planeswalker — "+strings.Fields(name)[0], colors...)
	c.OracleText = text
	return c
}

// partnerOathDeck is a legal partner Oathbreaker deck: Will Kenrith (U)
// and Rowan Kenrith (R), a blue and a red signature spell, 36 singleton
// cards and 20 basics.
func partnerOathDeck() *List {
	list := &List{
		Commanders: []cards.Card{
			walkerWithText("Will Kenrith", "Partner with Rowan Kenrith", "U"),
			oathCard("Brainstorm", "Instant", "U"),
			walkerWithText("Rowan Kenrith", "Partner with Will Kenrith", "R"),
			oathCard("Lightning Bolt", "Instant", "R"),
		},
	}
	for i := 0; i < 18; i++ {
		list.Mainboard = append(list.Mainboard, oathCard(fmt.Sprintf("Red Card %d", i), "Creature — Goblin", "R"))
		list.Mainboard = append(list.Mainboard, oathCard(fmt.Sprintf("Blue Card %d", i), "Creature — Merfolk", "U"))
	}
	list.Mainboard = append(list.Mainboard, copies(oathCard("Mountain", "Basic Land — Mountain", "R"), 10)...)
	list.Mainboard = append(list.Mainboard, copies(oathCard("Island", "Basic Land — Island", "U"), 10)...)
	return list
}

func TestPartnerOathbreakersValidate(t *testing.T) {
	if err := validateOath(partnerOathDeck()); err != nil {
		t.Fatalf("a legal partner Oathbreaker deck: %v", err)
	}
	// Plain partner (Tevesh Szat and Jeska) is a pair too, and the
	// spells may be listed in either order.
	list := partnerOathDeck()
	list.Commanders = []cards.Card{
		walkerWithText("Tevesh Szat, Doom of Fools", "Partner", "B"),
		walkerWithText("Jeska, Thrice Reborn", "Partner", "R"),
		oathCard("Lightning Bolt", "Instant", "R"),
		oathCard("Dark Ritual", "Instant", "B"),
	}
	for i := range list.Mainboard {
		if strings.HasPrefix(list.Mainboard[i].Name, "Blue Card") {
			list.Mainboard[i] = oathCard(strings.Replace(list.Mainboard[i].Name, "Blue", "Black", 1), "Creature — Zombie", "B")
		}
		if list.Mainboard[i].Name == "Island" {
			list.Mainboard[i] = oathCard("Swamp", "Basic Land — Swamp", "B")
		}
	}
	if err := validateOath(list); err != nil {
		t.Fatalf("Tevesh and Jeska: %v", err)
	}
}

// Two Oathbreakers that are not partners are refused.
func TestPartnerOathbreakersMustBePartners(t *testing.T) {
	list := partnerOathDeck()
	list.Commanders[0] = walkerWithText("Jace Beleren", "", "U")
	list.Commanders[2] = walkerWithText("Chandra Nalaar", "", "R")
	err := validateOath(list)
	assertHasViolation(t, err, CodeTooManyCommanders)
	if err == nil || !strings.Contains(err.Error(), "partners") {
		t.Errorf("message %v should say only partners may pair", err)
	}

	// Partner with names someone else.
	list = partnerOathDeck()
	list.Commanders[2] = walkerWithText("Rowan Kenrith", "Partner with Somebody Else", "R")
	assertHasViolation(t, validateOath(list), CodeInvalidPartnerPair)
}

// Each partner Oathbreaker has its own signature spell: one each, no
// more and no fewer.
func TestPartnerOathbreakersEachHaveASignatureSpell(t *testing.T) {
	list := partnerOathDeck()
	list.Commanders = list.Commanders[:3]
	list.Mainboard = append(list.Mainboard, oathCard("Island", "Basic Land — Island", "U"))
	err := validateOath(list)
	assertHasViolation(t, err, CodeMissingSignatureSpell)
	if err == nil || !strings.Contains(err.Error(), "its own") {
		t.Errorf("message %v should say each Oathbreaker has its own", err)
	}

	list = partnerOathDeck()
	list.Commanders = append(list.Commanders, oathCard("Fireball", "Sorcery", "R"))
	list.Mainboard = list.Mainboard[:len(list.Mainboard)-1]
	assertHasViolation(t, validateOath(list), CodeTooManySignatureSpells)
}

// Each spell sits inside its own Oathbreaker's identity, not merely the
// pair's: two red spells under a blue and a red Oathbreaker are refused.
func TestPartnerSignatureSpellsInsideTheirOwnIdentity(t *testing.T) {
	list := partnerOathDeck()
	list.Commanders[1] = oathCard("Shock", "Instant", "R")
	err := validateOath(list)
	assertHasViolation(t, err, CodeSignatureSpellPairing)
	if err == nil || !strings.Contains(err.Error(), "its own Oathbreaker") {
		t.Errorf("message %v should name the per-Oathbreaker rule", err)
	}

	// A two-colour spell fits neither single-colour Oathbreaker.
	list = partnerOathDeck()
	list.Commanders[3] = oathCard("Izzet Charm", "Instant", "U", "R")
	assertHasViolation(t, validateOath(list), CodeSignatureSpellPairing)
}

// The deck sits inside the pair's combined identity: blue and red cards
// are fine, a green one is not.
func TestPartnerOathbreakerDeckInsideCombinedIdentity(t *testing.T) {
	list := partnerOathDeck()
	list.Mainboard[0] = oathCard("Llanowar Elves", "Creature — Elf Druid", "G")
	assertHasViolation(t, validateOath(list), CodeColorIdentity)

	list = partnerOathDeck()
	list.Mainboard[0] = oathCard("Izzet Charm", "Instant", "U", "R")
	if err := validateOath(list); err != nil {
		t.Fatalf("a blue-red card under Will and Rowan: %v", err)
	}
}

// Seated, each spell carries the signature-spell flag and lands in the
// command zone in the order listed, which is the order the engine pairs.
func TestPartnerOathbreakerSeatsTwoSignatureSpells(t *testing.T) {
	out := partnerOathDeck().ToGameCards()
	var names []string
	for _, c := range out {
		if c.IsCommander {
			names = append(names, fmt.Sprintf("%s:%v", c.Name, c.IsSignatureSpell))
		}
	}
	want := "Will Kenrith:false Brainstorm:true Rowan Kenrith:false Lightning Bolt:true"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("command zone = %s, want %s", got, want)
	}
}

// A partner pair is four command-zone cards, so its library is 56 (the
// FAQ to rules 906.3b and 906.4b, ADR 0249 rule 11): 57 is one too many.
func TestPartnerOathbreakerLibraryIsFiftySix(t *testing.T) {
	list := partnerOathDeck()
	if n := len(list.Mainboard); n != 56 {
		t.Fatalf("partner fixture library = %d, want 56", n)
	}
	list.Mainboard = append(list.Mainboard, oathCard("Mountain", "Basic Land — Mountain", "R"))
	assertHasViolation(t, validateOath(list), CodeWrongCardCount)
}
