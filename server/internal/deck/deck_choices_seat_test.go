package deck

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-01 (#6479): deck-building choices that are the seated
// card's printed values.

const (
	builtBearText   = "Legacy (During deckbuilding, circle any number of the following. You can spend 1 point for free. For every 2 points spent beyond that, increase this card's mana cost by {1}.)\n1 point each → Flash; deathtouch; reach; vigilance; or ward {2}\n2 points → {T}: Add one mana of any color.\n3 points each → +1/+1; or +0/+2\n4 points → When this creature enters the battlefield, draw a card."
	favoriteText    = "During deckbuilding, choose any two colors, up to three creature types, a new name, and one of the following abilities for this card to have.\n• At the beginning of your upkeep, surveil 1."
	factionDragText = "Flying\nIf The Faction Dragon is your commander, choose a faction during deck building. This card's mana cost is that faction's mana symbols. (For example, if you choose Abzan, it costs {W}{B}{G}.)"
)

func seatOne(t *testing.T, idx *cards.Index, text string) (*List, []game.Card) {
	t.Helper()
	entries, err := ParseText(text)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	return list, list.ToGameCards()
}

func seatedNamed(cs []game.Card, oracle string) (game.Card, bool) {
	for _, c := range cs {
		if c.OracleID == oracle {
			return c, true
		}
	}
	return game.Card{}, false
}

func builtBearCard() cards.Card {
	c := withText(basicLegal("Built Bear", "Creature — Bear", "G"), builtBearText)
	c.ManaCost, c.Power, c.Toughness = "{1}{G}", "2", "2"
	return c
}

// Points: deathtouch 1 + mana 2 + +1/+1 3 = 6, five past the free one, so
// {2} more. The seated card is a 3/3 for {3}{G} with deathtouch and the mana
// bundle.
func TestBuiltBearLegacySeatsCostKeywordsAndGrants(t *testing.T) {
	bear := builtBearCard()
	idx := choiceIndex(bear)
	list, cs := seatOne(t, idx, "1 Built Bear {choice: +1/+1, Mana, deathtouch}\n")
	if v := deckChoiceViolations(list); len(v) != 0 {
		t.Fatalf("violations %v", v)
	}
	if got := list.DeckChoiceOf(list.Mainboard[0]); !slices.Equal(got, []string{"deathtouch", "mana", "+1/+1"}) {
		t.Fatalf("normalised %v", got)
	}
	c, ok := seatedNamed(cs, list.Mainboard[0].OracleID.String())
	if !ok {
		t.Fatal("Built Bear was not seated")
	}
	if c.ManaCost != "{3}{G}" || c.Power != 3 || c.Toughness != 3 {
		t.Fatalf("seated %s %d/%d, want {3}{G} 3/3", c.ManaCost, c.Power, c.Toughness)
	}
	if !slices.Contains(c.Keywords, "deathtouch") || slices.Contains(c.Keywords, "flash") {
		t.Fatalf("keywords %v", c.Keywords)
	}
	if !slices.Equal(c.GrantedAbilities, []string{game.GrantKey(BuiltBearManaGrant)}) {
		t.Fatalf("grants %v", c.GrantedAbilities)
	}
}

// One point is free; an uncircled bear is the printed card; a word not on
// the menu, or circled twice, is refused.
func TestBuiltBearLegacyCostAndRefusals(t *testing.T) {
	for _, tc := range []struct {
		vals []string
		want int
	}{{nil, 0}, {[]string{"flash"}, 0}, {[]string{"flash", "reach"}, 0}, {[]string{"flash", "reach", "ward"}, 1}, {[]string{"draw"}, 1}, {[]string{"draw", "+1/+1", "+0/+2"}, 4}} {
		if got := BuiltBearCostIncrease(tc.vals); got != tc.want {
			t.Errorf("%v: +%d, want +%d", tc.vals, got, tc.want)
		}
	}
	idx := choiceIndex(builtBearCard())
	list, cs := seatOne(t, idx, "1 Built Bear\n")
	if v := deckChoiceViolations(list); len(v) != 0 {
		t.Fatalf("an uncircled bear was refused: %v", v)
	}
	if c := cs[0]; c.ManaCost != "{1}{G}" || len(c.GrantedAbilities) != 0 {
		t.Fatalf("uncircled bear seated as %s %v", c.ManaCost, c.GrantedAbilities)
	}
	for _, bad := range []string{"1 Built Bear {choice: haste}\n", "1 Built Bear {choice: reach, reach}\n"} {
		list, _ := seatOne(t, idx, bad)
		if len(deckChoiceViolations(list)) == 0 {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// Your Favorite Missing Character is seated with its owner's name, colours,
// creature types and ability, and its colour identity is the colours.
func TestFavoriteCharacterSeatsNameColorsTypesAndAbility(t *testing.T) {
	fav := withText(basicLegal("Your Favorite Missing Character", "Legendary Creature"), favoriteText)
	fav.ManaCost, fav.Power, fav.Toughness = "{3}", "2", "2"
	idx := choiceIndex(fav)
	list, cs := seatOne(t, idx, "1 Your Favorite Missing Character {choice: u, White, elf, Wizard, name=Sir  Fluffington, surveil}\n")
	if v := deckChoiceViolations(list); len(v) != 0 {
		t.Fatalf("violations %v", v)
	}
	if got := list.Mainboard[0].ColorIdentity; !slices.Equal(got, []string{"W", "U"}) {
		t.Fatalf("colour identity %v, want [W U]", got)
	}
	c := cs[0]
	if c.Name != "Sir Fluffington" || !slices.Equal(c.Colors, []string{"W", "U"}) || c.TypeLine != "Legendary Creature — Elf Wizard" {
		t.Fatalf("seated %q %v %q", c.Name, c.Colors, c.TypeLine)
	}
	if !slices.Equal(c.GrantedAbilities, []string{game.GrantKey(FavoriteCharacterSurveilGrant)}) {
		t.Fatalf("grants %v", c.GrantedAbilities)
	}
	if !strings.Contains(list.Text(), "name=Sir Fluffington") {
		t.Errorf("Text() lost the name:\n%s", list.Text())
	}
	for _, bad := range []string{
		"name=Bob, surveil, W",                             // one colour
		"W, U, name=Bob, surveil, damage",                  // two abilities
		"W, U, surveil",                                    // no name
		"W, U, name=B0b, surveil",                          // a digit
		"W, U, name=Bob, surveil, Elf, Elf",                // a type twice
		"W, U, name=Bob, surveil, Elf, Orc, Goblin, Human", // four types
		"W, U, name=Bob, surveil, Forest",                  // not a creature type
		"W, U, name=" + strings.Repeat("a", FavoriteCharacterNameMax+1) + ", surveil",
	} {
		list, _ := seatOne(t, idx, "1 Your Favorite Missing Character {choice: "+bad+"}\n")
		if len(deckChoiceViolations(list)) == 0 {
			t.Errorf("%q was accepted", bad)
		}
	}
	// The choice is not optional.
	list, _ = seatOne(t, idx, "1 Your Favorite Missing Character\n")
	if len(deckChoiceViolations(list)) == 0 {
		t.Error("a Favorite Missing Character with no choice was accepted")
	}
}

// The Faction Dragon as a commander: the faction's mana cost, colours and
// identity. In the 99 it may make no choice.
func TestFactionDragonSeatsTheFactionsManaCost(t *testing.T) {
	dragon := withText(basicLegal("The Faction Dragon", "Legendary Creature — Dragon"), factionDragText)
	dragon.Power, dragon.Toughness = "4", "3"
	idx := choiceIndex(dragon)
	list, cs := seatOne(t, idx, "Commander\n1 The Faction Dragon {choice: abzan}\n")
	if v := deckChoiceViolations(list); len(v) != 0 {
		t.Fatalf("violations %v", v)
	}
	c, ok := seatedNamed(cs, list.Commanders[0].OracleID.String())
	if !ok || c.ManaCost != "{W}{B}{G}" || !slices.Equal(c.Colors, []string{"W", "B", "G"}) || !slices.Equal(c.DeckChoices, []string{"Abzan"}) {
		t.Fatalf("seated %+v", c)
	}
	if got := list.Commanders[0].ColorIdentity; !slices.Equal(got, []string{"W", "B", "G"}) {
		t.Fatalf("identity %v", got)
	}
	if FactionManaCost("Izzet") != "{U}{R}" || FactionManaCost("naya") != "{W}{R}{G}" {
		t.Error("faction mana costs")
	}
	list, _ = seatOne(t, idx, "1 The Faction Dragon {choice: Abzan}\n")
	if len(deckChoiceViolations(list)) == 0 {
		t.Error("a Faction Dragon in the 99 made a choice")
	}
	list, _ = seatOne(t, idx, "Commander\n1 The Faction Dragon {choice: Dromoka}\n")
	if len(deckChoiceViolations(list)) == 0 {
		t.Error("a dragonlord was accepted as a faction")
	}
}

// Enolc, one of two partner commanders, is seated as a copy of the other,
// mana cost included, with its own name and picture; in the 99 it is
// itself.
func TestEnolcPartnerCommanderIsACopyOfTheOther(t *testing.T) {
	enolc := withText(basicLegal("Enolc, Perfect Clone", "Legendary Creature — Shapeshifter"),
		"If Enolc is one of two partner commanders, it's a copy of your other commander except it retains its name. (Including mana cost.)\nIf Enolc isn't a commander, you may cast it as though it was a copy of any of your commanders.\nPartner (You can have two commanders if both have partner.)")
	other := withText(basicLegal("Partner Wizard", "Legendary Creature — Human Wizard", "U"), "Partner")
	other.ManaCost, other.Power, other.Toughness = "{2}{U}", "1", "3"
	idx := choiceIndex(enolc, other)
	list, cs := seatOne(t, idx, "Commander\n1 Enolc, Perfect Clone\n1 Partner Wizard\n")
	var e game.Card
	for _, c := range cs {
		if c.ScryfallID == list.Commanders[0].ID.String() {
			e = c
		}
	}
	if e.Name != "Enolc, Perfect Clone" || e.ManaCost != "{2}{U}" || e.TypeLine != "Legendary Creature — Human Wizard" ||
		e.OracleID != list.Commanders[1].OracleID.String() || !e.IsCommander || e.Power != 1 || e.Toughness != 3 {
		t.Fatalf("seated Enolc %+v", e)
	}
	_, cs = seatOne(t, idx, "Commander\n1 Partner Wizard\n\nDeck\n1 Enolc, Perfect Clone\n")
	for _, c := range cs {
		if c.Name == "Enolc, Perfect Clone" && c.OracleID != list.Commanders[0].OracleID.String() {
			t.Fatalf("Enolc in the 99 was seated as %s", c.OracleID)
		}
	}
}
