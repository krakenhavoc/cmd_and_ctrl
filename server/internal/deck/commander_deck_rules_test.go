package deck

import (
	"fmt"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S8-14 (#6479): the deck rules commander_deck_rules.go reads.

const (
	arvadText   = "Rulebreaker — If Arvad of the Weatherlight is your Commander, you may include legendary permanents of any color in your deck regardless of color identity.\nWhenever Arvad deals combat damage to an opponent, you may put a legendary permanent card from your hand onto the battlefield."
	hadranText  = "Rulebreaker — If Hadran, Naya Sunseeder is your Commander, you may include creature cards of power 4 or greater of any color in your deck regardless of color identity.\n{T}: Add one mana of any color."
	daxiverText = "Rulebreaker — If Daxiver, Izzet Electromancer is your Commander, you may include instant and sorcery cards of any color in your deck regardless of color identity.\n{T}: Add one mana of any color. Spend this mana only to cast instant and sorcery spells."
	birdText    = "Flying\nOther Birds you control get +1/+1.\n{G}, {T}: Create a Birds of Paradise token.\nIf The Paradise Bird is your commander, your deck can include cards of any color identity."
	coverText   = "If The Covert Blue Mage is your commander, your starting deck can contain any number of cards beyond the maximum deck size. (For example, your deck can be 120 cards.)"
	cheddarText = "Rats and Slivers you control are Rat Slivers in addition to their other types and have ratmanship. (They can't be blocked except by Cats, Rats, or other creatures with ratmanship.)\nAs long as Mister Cheddar is your commander, Sliver cards in your deck have \"Your deck may contain any number of this card.\""
	knightText  = "Partner with Knight (You may select any legendary Knight to be this creature's partner. It doesn't have to have Partner. You don't search for a Knight when this enters the battlefield.)\nKnights you control have haste."
)

// s814Deck is rulebreakerDeck filled with colourless basics.
func s814Deck(commander cards.Card, extra ...cards.Card) *List {
	list := &List{Commanders: []cards.Card{commander}}
	list.Mainboard = append(list.Mainboard, extra...)
	for len(list.Mainboard) < 99 {
		list.Mainboard = append(list.Mainboard, basicLegal("Wastes", "Basic Land"))
	}
	return list
}

func withText(c cards.Card, text string) cards.Card {
	c.OracleText = text
	return c
}

func withPower(c cards.Card, p string) cards.Card {
	c.Power = p
	return c
}

// Arvad: legendary permanents of any colour; a legendary sorcery and a
// nonlegendary creature are still judged.
func TestS814ArvadAllowsLegendaryPermanents(t *testing.T) {
	arvad := withText(basicLegal("Arvad of the Weatherlight", "Legendary Creature — Human Knight", "W", "B"), arvadText)
	ok := []cards.Card{
		basicLegal("Red Legend", "Legendary Creature — Goblin", "R"),
		basicLegal("Green Land Legend", "Legendary Land", "G"),
		basicLegal("Blue Artifact Legend", "Legendary Artifact", "U"),
	}
	if err := Validate(s814Deck(arvad, ok...), game.FormatCommander); err != nil {
		t.Fatalf("off-colour legendary permanents under Arvad: %v", err)
	}
	bad := append(slices.Clone(ok), basicLegal("Red Legendary Sorcery", "Legendary Sorcery", "R"), basicLegal("Red Bear", "Creature — Bear", "R"))
	names := violationNames(Validate(s814Deck(arvad, bad...), game.FormatCommander))
	if !slices.Equal(names, []string{"Red Legendary Sorcery", "Red Bear"}) {
		t.Errorf("violations %v, want the sorcery and the bear", names)
	}
	// The clause works only from the command zone: a commander without it
	// refuses the same legends.
	plain := basicLegal("Plain Knight", "Legendary Creature — Human Knight", "W", "B")
	if names := violationNames(Validate(s814Deck(plain, ok...), game.FormatCommander)); len(names) != 3 {
		t.Errorf("violations %v without Arvad, want all three", names)
	}
}

// Hadran: creature cards with a printed power of 4 or more; a 3-power
// creature and a "*" power are judged.
func TestS814HadranAllowsBigCreatures(t *testing.T) {
	hadran := withText(basicLegal("Hadran, Naya Sunseeder", "Legendary Creature — Cat Warrior", "R", "G"), hadranText)
	big := withPower(basicLegal("Blue Giant", "Creature — Giant", "U"), "4")
	small := withPower(basicLegal("Blue Drake", "Creature — Drake", "U"), "3")
	star := withPower(basicLegal("Black Shade", "Creature — Shade", "B"), "*")
	names := violationNames(Validate(s814Deck(hadran, big, small, star), game.FormatCommander))
	if !slices.Equal(names, []string{"Blue Drake", "Black Shade"}) {
		t.Errorf("violations %v, want the drake and the shade only", names)
	}
}

// Daxiver: instants and sorceries of any colour (more than one colour, unlike
// Tolabow), but no other card type.
func TestS814DaxiverAllowsAnySpells(t *testing.T) {
	dax := withText(basicLegal("Daxiver, Izzet Electromancer", "Legendary Creature — Goblin Wizard", "U", "R"), daxiverText)
	names := violationNames(Validate(s814Deck(dax,
		basicLegal("White Instant", "Instant", "W"),
		basicLegal("Black Sorcery", "Sorcery", "B"),
		basicLegal("Golden Instant", "Instant", "W", "B", "G"),
		basicLegal("Green Bear", "Creature — Bear", "G"),
	), game.FormatCommander))
	if !slices.Equal(names, []string{"Green Bear"}) {
		t.Errorf("violations %v, want the bear only", names)
	}
}

// The Paradise Bird: any colour identity at all.
func TestS814ParadiseBirdAllowsAnyIdentity(t *testing.T) {
	bird := withText(basicLegal("The Paradise Bird", "Legendary Creature — Bird", "G"), birdText)
	if err := Validate(s814Deck(bird, basicLegal("Black Bear", "Creature — Bear", "B"), basicLegal("Five Colour", "Sorcery", "W", "U", "B", "R", "G")), game.FormatCommander); err != nil {
		t.Errorf("any identity under The Paradise Bird: %v", err)
	}
}

// The Covert Blue Mage: no maximum, the minimum of 100 kept.
func TestS814CovertBlueMageHasNoMaximum(t *testing.T) {
	mage := withText(basicLegal("The Covert Blue Mage", "Legendary Creature — Human Rogue", "U", "W"), coverText)
	list := s814Deck(mage)
	for len(list.Mainboard) < 119 {
		list.Mainboard = append(list.Mainboard, basicLegal("Wastes", "Basic Land"))
	}
	if err := Validate(list, game.FormatCommander); err != nil {
		t.Errorf("a 120-card deck under The Covert Blue Mage: %v", err)
	}
	list.Mainboard = list.Mainboard[:90]
	if codes := violationCodes(Validate(list, game.FormatCommander)); !slices.Contains(codes, CodeWrongCardCount) {
		t.Errorf("a 91-card deck: codes %v, want %s", codes, CodeWrongCardCount)
	}
	plain := basicLegal("Plain Mage", "Legendary Creature — Human Rogue", "U", "W")
	big := s814Deck(plain)
	big.Mainboard = append(big.Mainboard, basicLegal("Wastes", "Basic Land"))
	if codes := violationCodes(Validate(big, game.FormatCommander)); !slices.Contains(codes, CodeWrongCardCount) {
		t.Errorf("101 cards without the clause: codes %v, want %s", codes, CodeWrongCardCount)
	}
}

// Mister Cheddar: any number of each Sliver; every other card stays singleton.
func TestS814MisterCheddarWaivesSingletonForSlivers(t *testing.T) {
	cheddar := withText(basicLegal("Mister Cheddar, Cheese Sliver", "Legendary Creature — Rat Sliver", "B"), cheddarText)
	var extra []cards.Card
	for i := 0; i < 5; i++ {
		extra = append(extra, basicLegal("Black Sliver", "Creature — Sliver", "B"))
	}
	extra = append(extra, basicLegal("Black Rat", "Creature — Rat", "B"), basicLegal("Black Rat", "Creature — Rat", "B"))
	err := Validate(s814Deck(cheddar, extra...), game.FormatCommander)
	var singles []string
	if ve, ok := err.(*ValidationError); ok {
		for _, v := range ve.Violations {
			if v.Code == CodeSingleton {
				singles = append(singles, v.Card)
			}
		}
	}
	if !slices.Equal(singles, []string{"Black Rat"}) {
		t.Errorf("singleton violations %v, want the Rat only", singles)
	}
	plain := basicLegal("Plain Rat", "Legendary Creature — Rat", "B")
	if codes := violationCodes(Validate(s814Deck(plain, extra[:5]...), game.FormatCommander)); !slices.Contains(codes, CodeSingleton) {
		t.Errorf("five Slivers without Mister Cheddar: codes %v, want %s", codes, CodeSingleton)
	}
}

// Partner with Knight: any legendary Knight, and nothing else.
func TestS814PartnerWithKnightPairsAnyLegendaryKnight(t *testing.T) {
	knight := withText(basicLegal("The Knight of Land Drops", "Legendary Creature — Human Knight", "R"), knightText)
	for _, tc := range []struct {
		other cards.Card
		ok    bool
	}{
		{basicLegal("Some Legendary Knight", "Legendary Creature — Elf Knight", "G"), true},
		{basicLegal("Some Knight", "Creature — Human Knight", "G"), false},
		{basicLegal("Some Legendary Wizard", "Legendary Creature — Human Wizard", "G"), false},
	} {
		list := &List{Commanders: []cards.Card{knight, tc.other}}
		for len(list.Mainboard) < 98 {
			list.Mainboard = append(list.Mainboard, basicLegal("Wastes", "Basic Land"))
		}
		err := Validate(list, game.FormatCommander)
		if (err == nil) != tc.ok {
			t.Errorf("%s beside The Knight of Land Drops: err %v, want ok=%v", tc.other.Name, err, tc.ok)
		}
	}
}

// A clause on a card that is not the commander does nothing.
func TestS814ClausesWorkOnlyOnTheCommander(t *testing.T) {
	plain := basicLegal("Plain Commander", "Legendary Creature — Human", "W")
	bird := withText(basicLegal("The Paradise Bird", "Legendary Creature — Bird", "G"), birdText)
	names := violationNames(Validate(s814Deck(plain, bird, basicLegal("Black Bear", "Creature — Bear", "B")), game.FormatCommander))
	if len(names) != 2 {
		t.Errorf("violations %v, want the Bird and the Bear (%s)", names, fmt.Sprint(len(names)))
	}
}

// The Zonian Brawler (S82 seam S10-20, owner answer Q27 (a)): "If The Zonian
// Brawler is your commander, your minimum deck size is 60" sets the minimum in
// place of Commander's 100; the maximum stays 100 (CR 903.5a).
func TestZonianBrawlerSetsTheMinimumDeckSizeTo60(t *testing.T) {
	brawler := basicLegal("The Zonian Brawler", "Legendary Creature — Zonian Gamer", "W") // the filler cards are white
	brawler.OracleText = "If The Zonian Brawler is your commander, your minimum deck size is 60 and your starting life total is 30. (That's right, you're playing Brawl!)\nWhenever a fighting or biting creature you control deals lethal damage to a creature, create a Food token and draw a card. (Biting is when a creature deals damage equal to its power to another creature.)"
	deckOf := func(n int) *List {
		list := commanderDeckOf(n)
		list.Commanders = []cards.Card{brawler}
		return list
	}
	for _, n := range []int{60, 80, 100} {
		if err := seatable(Validate(deckOf(n), game.FormatCommander)); err != nil {
			t.Errorf("a %d-card deck with The Zonian Brawler: %v", n, err)
		}
	}
	assertHasViolation(t, Validate(deckOf(59), game.FormatCommander), CodeWrongCardCount)
	assertHasViolation(t, Validate(deckOf(101), game.FormatCommander), CodeWrongCardCount)
	// Any other commander still needs 100.
	assertHasViolation(t, Validate(commanderDeckOf(60), game.FormatCommander), CodeWrongCardCount)
}
