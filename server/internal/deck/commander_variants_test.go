package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// commander_variants_test.go — S7-22 (#6479): the commander-rule variants
// the deck checker accepts as each card says (commander_variants.go).

func variantCard(name, typeLine, oracle string, identity ...string) cards.Card {
	c := basicLegal(name, typeLine, identity...)
	c.OracleText = oracle
	return c
}

// commanderViolations is the pair and eligibility violations of a deck on
// a and b, the ones this seam decides (the filler's colour identity is not).
func commanderViolations(t *testing.T, a, b cards.Card) []Violation {
	t.Helper()
	var out []Violation
	for _, v := range violationsOf(t, Validate(pairDeck(a, b), "")) {
		switch v.Code {
		case CodeTooManyCommanders, CodeInvalidPartnerPair, CodeNotLegalCommander:
			out = append(out, v)
		}
	}
	return out
}

var (
	chandraPride = variantCard("Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra",
		"Gruulfriends — Chandra, Pride of Avishkar can be your commander. If she is, a Nissa card can also be your commander.\n+1: Create a 3/1 red Elemental creature token, then Elementals you control gain haste until end of turn.", "R")
	nissaPride = variantCard("Nissa, Pride of Zendikar", "Legendary Planeswalker — Nissa",
		"Gruulfriends — Nissa, Pride of Zendikar can be your commander. If she is, a Chandra card can also be your commander.\n+1: Add one mana of any color.", "G")
	tomikDevoted = variantCard("Tomik, Devoted to Chaos", "Legendary Creature — Human Advisor",
		"Law and Ardor — If Tomik, Devoted to Chaos is your commander, a Ral card can also be your commander.\nFlying, lifelink", "W")
	kynaios = variantCard("King Kynaios of Meletis", "Legendary Creature — Human Soldier",
		"Slayers of Agnomakhos — You may have Kynaios as your commander alongside Tiro.\nFirst strike", "R", "W")
	tiro = variantCard("King Tiro of Meletis", "Legendary Creature — Human Soldier",
		"Slayers of Agnomakhos — You may have Tiro as your commander alongside Kynaios.\nVigilance", "G", "U")
	solAdvocate = variantCard("Sol, Advocate Eternal", "Legendary Creature — Dragon Angel",
		"Legendary partner (You can have two commanders if this is one of them. The other one is promoted to legendary.)\nFlying, vigilance", "G", "W", "U", "B")
	ormacar = variantCard("Ormacar, Relic Wraith", "Legendary Creature — Elf Wraith",
		"Vigilance, menace, lifelink\nPrecious (You can have two commanders if the other one is a legendary noncreature artifact.)", "U", "B")
	wizardFromBeyond = variantCard("Wizard from Beyond", "Legendary Enchantment — Background",
		"Create a Character (Any nonlegendary creature can choose this as its Background. It becomes legendary and can be your commander.)", "W", "U", "B", "R", "G")
	variantBears = variantCard("Grizzly Bears", "Creature — Bear", "", "G")
	divination   = variantCard("Divination", "Sorcery", "Draw two cards.", "U")
	ralStorm     = variantCard("Ral, Storm Conduit", "Legendary Planeswalker — Ral", "+2: Scry 1.", "U", "R")
	nissaLegend  = variantCard("Nissa, Who Shakes the World", "Legendary Planeswalker — Nissa", "", "G")
	nissasPilg   = variantCard("Nissa's Pilgrimage", "Sorcery", "", "G")
	solRing      = variantCard("Sol Ring", "Artifact", "", "")
	legendArt    = variantCard("The Ozolith", "Legendary Artifact", "", "G")
	legendCreat  = variantCard("Isamaru, Hound of Konda", "Legendary Creature — Dog", "", "W")
	artCreature  = variantCard("Esquire of the King", "Legendary Artifact Creature — Construct", "", "W")
)

func TestCommanderVariantPairsAreAccepted(t *testing.T) {
	cases := []struct {
		name string
		a, b cards.Card
	}{
		{"Gruulfriends both ways", chandraPride, nissaPride},
		{"Gruulfriends listed second", nissaPride, chandraPride},
		{"Gruulfriends with any Nissa planeswalker", chandraPride, nissaLegend},
		{"Law and Ardor names a Ral card", tomikDevoted, ralStorm},
		{"Slayers of Agnomakhos", kynaios, tiro},
		{"legendary partner with a nonlegendary creature", solAdvocate, variantBears},
		{"legendary partner with a legendary creature", legendCreat, solAdvocate},
		{"Precious with a legendary noncreature artifact", ormacar, legendArt},
		{"Create a Character with a nonlegendary creature", variantBears, wizardFromBeyond},
	}
	for _, tc := range cases {
		if vs := commanderViolations(t, tc.a, tc.b); len(vs) > 0 {
			t.Errorf("%s: %q + %q refused: %+v", tc.name, tc.a.Name, tc.b.Name, vs)
		}
	}
}

func TestCommanderVariantPairsRefuseWhatTheCardDoesNotPermit(t *testing.T) {
	cases := []struct {
		name string
		a, b cards.Card
	}{
		{"Gruulfriends names Nissa, not any legend", chandraPride, legendCreat},
		{"\"a Nissa card\" is the character, not a card named for her", chandraPride, nissasPilg},
		{"Law and Ardor names Ral, not Nissa", tomikDevoted, nissaLegend},
		{"Slayers of Agnomakhos names Tiro only", kynaios, legendCreat},
		{"legendary partner needs a creature", solAdvocate, divination},
		{"Precious needs a legendary artifact", ormacar, solRing},
		{"Precious refuses an artifact creature", ormacar, artCreature},
		{"Create a Character takes a nonlegendary creature only", legendCreat, wizardFromBeyond},
		{"two plain nonlegendary creatures", variantBears, variantCard("Hill Giant", "Creature — Giant", "", "R")},
	}
	for _, tc := range cases {
		if vs := commanderViolations(t, tc.a, tc.b); len(vs) == 0 {
			t.Errorf("%s: %q + %q accepted", tc.name, tc.a.Name, tc.b.Name)
		}
	}
}

// A nonlegendary creature is eligible only beside the card that promotes
// it: alone it is still refused.
func TestPromotedCommanderIsEligibleOnlyInItsPair(t *testing.T) {
	list := pairDeck(variantBears, solAdvocate)
	list.Commanders = list.Commanders[:1]
	list.Mainboard = append(list.Mainboard, solAdvocate)
	found := false
	for _, v := range violationsOf(t, Validate(list, "")) {
		if v.Code == CodeNotLegalCommander && v.Card == variantBears.Name {
			found = true
		}
	}
	if !found {
		t.Fatalf("a lone nonlegendary creature commander was accepted")
	}
	// Wizard from Beyond is a Background: alone it is refused as ever.
	list = pairDeck(wizardFromBeyond, variantBears)
	list.Commanders = list.Commanders[:1]
	list.Mainboard = append(list.Mainboard, variantBears)
	found = false
	for _, v := range violationsOf(t, Validate(list, "")) {
		if v.Code == CodeNotLegalCommander && v.Card == wizardFromBeyond.Name {
			found = true
		}
	}
	if !found {
		t.Fatalf("a lone Create a Character Background was accepted")
	}
}

// A card that is not Commander-legal on Scryfall is not made eligible by a
// variant: legality at a table is the table's rule (S7-32).
func TestVariantEligibilityKeepsTheLegalityCheck(t *testing.T) {
	bears := variantBears
	bears.Legalities = map[string]string{"commander": "not_legal"}
	vs := commanderViolations(t, solAdvocate, bears)
	if len(vs) == 0 {
		t.Fatalf("a not_legal promoted commander was accepted")
	}
}

func TestReadyToRunPairsNeedTheWordOnBoth(t *testing.T) {
	runner := func(name string) cards.Card {
		return variantCard(name, "Legendary Creature — Cat Gamer",
			"Flying\nReady to run (You can have two commanders if both have ready to run.)", "G")
	}
	plain := variantCard("Isamaru, Hound of Konda", "Legendary Creature — Dog", "First strike", "G")
	if vs := commanderViolations(t, runner("The Milling Runner"), runner("The Bus Runner")); len(vs) != 0 {
		t.Errorf("two Runners refused: %+v", vs)
	}
	if vs := commanderViolations(t, runner("The Milling Runner"), plain); len(vs) == 0 {
		t.Error("a Runner paired with a card that lacks ready to run")
	}
}
