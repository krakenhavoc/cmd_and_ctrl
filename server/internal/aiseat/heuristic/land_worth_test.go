package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_worth_test.go pins Config.PriceLandWorth (#7612): one reading of
// what a land is worth, at each prompt that picks one or gives one up.
// Each board is a judged window's, cut down to what decides it.

func landWorthOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.PriceLandWorth = false
	return heuristic.NewWithConfig(off)
}

func wantWorth(t *testing.T, in aiseat.Input, want, was string) {
	t.Helper()
	wantFirst(t, heuristic.New(), in, want)
	if got := chose(t, in, decide(t, landWorthOff(), in)); got != was {
		t.Errorf("PriceLandWorth off chose %q, want the judged window's %q", got, was)
	}
}

func worthBasic(n int, name, symbol string) protocol.CardView {
	return withEntry(manaLand(cardID(n), 0, name, "Basic Land — "+name, "{"+symbol+"}"), "untapped")
}

// labelledLand is a land whose mana row says its output in the label only.
func labelledLand(n int, name, typeLine, label string) protocol.CardView {
	c := manaLand(cardID(n), 0, name, typeLine, "")
	c.ManaAbilities[0].Label = label
	return withEntry(c, "untapped")
}

const towerLabel = "Add {C}, or {C}{C}{C} with an Urza's Mine and an Urza's Power-Plant"

func TestPriceLandWorthSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceLandWorth || !heuristic.DefaultConfig().PriceLandWorth {
		t.Error("want PriceLandWorth on in DefaultConfig and off in BaselineConfig")
	}
}

// judged-544f4de2-1304-s0: Kaust, Eyes of the Glade costs {R/W}{G}, so
// white is the deck's colour too, and it has the fewest sources.
func TestACommandersHybridPipsAskForBothColours(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Scroll of Fate", "{3}")))
	bf := []protocol.CardView{
		creature(cardID(999), 0, "Kaust, Eyes of the Glade", 2, 2, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = "{R/W}{G}", true
		}),
		manaLand(cardID(20), 0, "Clifftop Retreat", "Land", "{R|W}"),
		worthBasic(21, "Forest", "G"), worthBasic(22, "Forest", "G"), worthBasic(23, "Forest", "G"),
		worthBasic(24, "Mountain", "R"), worthBasic(25, "Mountain", "R"),
	}
	in := searchFor(t, seat, bf, worthBasic(10, "Mountain", "R"), worthBasic(11, "Forest", "G"), worthBasic(12, "Plains", "W"))
	wantWorth(t, in, "take Plains", "take Forest")
}

// shrineSearch is judged-28468979-2258-s2: eight lands out, one {C}
// source, and Inversion Behemoth's {C}{C} in hand.
func shrineSearch(t *testing.T, spells ...protocol.CardView) aiseat.Input {
	t.Helper()
	bf := []protocol.CardView{
		labelledLand(20, "Urza's Tower", "Land — Urza's Tower", towerLabel),
		worthBasic(21, "Forest", "G"), worthBasic(22, "Plains", "W"), worthBasic(23, "Island", "U"), worthBasic(24, "Plains", "W"),
		worthBasic(25, "Mountain", "R"), worthBasic(26, "Swamp", "B"), worthBasic(27, "Swamp", "B"),
	}
	shrine := withEntry(manaLand(cardID(11), 0, "Shrine of the Forsaken Gods", "Land", "{C}"), "untapped")
	shrine.ManaAbilities = append(shrine.ManaAbilities, protocol.ManaAbilityView{
		Index: 1, TapCost: true, Produced: "{C}{C}", Restrictions: []string{"purpose:cast", "colorless"},
	})
	mine := labelledLand(12, "Urza's Mine", "Land — Urza's Mine", "Add {C}, or {C}{C} with an Urza's Power-Plant and an Urza's Tower")
	return searchFor(t, newSeat(0, withHand(spells...)), bf, worthBasic(10, "Forest", "G"), mine, shrine)
}

func TestColorlessPipsAskForColorlessMana(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Inversion Behemoth", 6, 9, func(c *protocol.CardView) {
		c.ManaCost, c.TypeLine = "{2}{C}{C}", "Creature — Eldrazi"
	})
	witness := creature(cardID(2), 0, "Eternal Witness", 2, 1, func(c *protocol.CardView) { c.ManaCost, c.Colors = "{1}{G}{G}", []string{"G"} })
	wantWorth(t, shrineSearch(t, behemoth, witness), "take Shrine of the Forsaken Gods", "take Forest")
	// Guard: with no {C} pip and no colorless spell in hand, neither the
	// {C} nor the restricted {C}{C} is worth more than a green source.
	wantFirst(t, heuristic.New(), shrineSearch(t, witness), "take Forest")
}

// judged-65b151ef-1535-s1: Omo's everything counter makes an Island a
// Mine and a Power-Plant, so Urza's Tower taps for three. The pick is a
// look at the top five (choose_cards), not a search.
func TestATronPieceCountsWhatItTapsForOnALibraryPick(t *testing.T) {
	forest, tower := worthBasic(10, "Forest", "G"), labelledLand(11, "Urza's Tower", "Land — Urza's Tower", towerLabel)
	for _, tc := range []struct{ name, typeLine, want string }{
		{"everything counter", "Basic Land — Island Forest Mine Power-Plant Tower Urza's", "take Urza's Tower"},
		{"no Tron", "Basic Land — Island", "take Forest"},
	} {
		island := worthBasic(20, "Island", "U")
		island.TypeLine = tc.typeLine
		const id = "rejuvenator"
		v := newView([]protocol.PlayerView{
			newSeat(0, withLibrary(forest, tower), withHand(creature(cardID(1), 0, "Eternal Witness", 2, 1, func(c *protocol.CardView) { c.ManaCost = "{1}{G}{G}" }))),
			newSeat(1),
		}, withBattlefield(island, worthBasic(21, "Island", "U"), worthBasic(22, "Forest", "G")), withTurn(10, 0, "precombat_main"),
			withChoice(libraryChoice(id, "Elvish Rejuvenator — you may put a land card from among them onto the battlefield tapped", 0, 1, forest, tower)))
		in := input(0, v,
			choiceMove(t, 0, id, "take Forest", ids(forest.InstanceID)),
			choiceMove(t, 0, id, "take Urza's Tower", ids(tower.InstanceID)))
		t.Run(tc.name, func(t *testing.T) { wantWorth(t, in, tc.want, "take Forest") })
	}
}

// judged-79e6a8b4-1785-s2: an opponent's Path to Exile on the bot's
// creature. A Forest casts neither elf on that player's turn, and Cinder
// Glade is the one red source.
func TestAnOpponentsPathUnlocksNoCreature(t *testing.T) {
	seat := newSeat(0, withHand(
		creature(cardID(1), 0, "Llanowar Elves", 1, 1, func(c *protocol.CardView) { c.ManaCost = "{G}" }),
		spell(cardID(2), 0, "Thrill of Possibility", "{1}{R}"),
	))
	bf := []protocol.CardView{
		tappedCard(worthBasic(20, "Forest", "G")), tappedCard(worthBasic(21, "Forest", "G")),
		tappedCard(manaLand(cardID(22), 0, "Cinder Glade", "Land — Mountain Forest", "{R|G}")),
	}
	forest, mountain := worthBasic(10, "Forest", "G"), worthBasic(11, "Mountain", "R")
	path := func(active int) aiseat.Input {
		in := searchFor(t, seat, bf, forest, mountain)
		in.View.Turn.ActiveSeat, in.View.Turn.PriorityHolder = active, active
		return in
	}
	wantWorth(t, path(1), "take Mountain", "take Forest")
	// Guard: on the bot's own turn the Forest does cast the elf.
	wantFirst(t, heuristic.New(), path(0), "take Forest")
}

// judged-b07b72d9-545-s2: Sylvan Scrying after the land drop. Next turn
// Foreboding Ruins enters tapped unless the hand shows a Swamp or a
// Mountain; Smoldering Marsh, beside two basics, does not.
func TestARevealLandEntersAsTheHandLetsIt(t *testing.T) {
	ruins := manaLand(cardID(10), 0, "Foreboding Ruins", "Land", "{B|R}")
	ruins.Purpose = &protocol.PurposeView{LandEntryRevealsLandTypes: "Swamp Mountain"}
	marsh := manaLand(cardID(11), 0, "Smoldering Marsh", "Land — Swamp Mountain", "{B|R}")
	marsh.Purpose = &protocol.PurposeView{LandEntryBasicsAtLeast: 2}
	scrying := func(hand ...protocol.CardView) aiseat.Input {
		seat := newSeat(0, withHand(append(hand, spell(cardID(1), 0, "Phyrexian Arena", "{1}{B}{B}"))...))
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
		in := searchFor(t, seat, []protocol.CardView{worthBasic(20, "Forest", "G"), worthBasic(21, "Forest", "G")}, ruins, marsh)
		in.View.PendingChoices[0].SearchDest = "hand"
		return in
	}
	wantWorth(t, scrying(), "take Smoldering Marsh", "take Foreboding Ruins")
	// Guard: a Mountain in hand is the card it reveals.
	wantFirst(t, heuristic.New(), scrying(worthBasic(2, "Mountain", "R")), "take Foreboding Ruins")
}

// judged-3bf153ae-665-s1: Korvold's sacrifice. Boros Signet is the one
// red and white source; the Forest is a second green one.
func TestTheOnlySourceOfAColourIsKeptWhenARockIsOffered(t *testing.T) {
	forest := worthBasic(20, "Forest", "G")
	tropical := manaLand(cardID(21), 0, "Tropical Island", "Land — Forest Island", "{G|U}")
	signet := artifact(cardID(22), 0, "Boros Signet")
	signet.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, ManaCost: "{1}", Produced: "{R}{W}"}}
	const id = "korvold"
	sacrifice := func(hand protocol.CardView) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand)), newSeat(1)},
			withBattlefield(signet, forest, tropical), withTurn(5, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{ID: id, Kind: "sacrifice_choice", Chooser: seatID(0).String(),
				Reason: "Korvold — sacrifice another permanent", Options: []protocol.CardView{signet, forest, tropical}}))
		return input(0, v,
			choiceMove(t, 0, id, "sacrifice Boros Signet", ids(signet.InstanceID)),
			choiceMove(t, 0, id, "sacrifice Forest", ids(forest.InstanceID)),
			choiceMove(t, 0, id, "sacrifice Tropical Island", ids(tropical.InstanceID)))
	}
	dragon := creature(cardID(1), 0, "Rapacious Dragon", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{4}{R}" })
	wantWorth(t, sacrifice(dragon), "sacrifice Forest", "sacrifice Boros Signet")
	// Guard: with nothing in hand that needs its colours or its mana, the
	// rock still goes before a land.
	wantFirst(t, heuristic.New(), sacrifice(spell(cardID(1), 0, "Lightning Bolt", "{G}")), "sacrifice Boros Signet")
}

// judged-55282656-804-s0: a hideaway over three lands hides one that
// makes both colours the hand asks for.
func TestAHideawayOverLandsHidesTheBestLand(t *testing.T) {
	const reason = "Evercoat Ursine — exile one of them face down"
	mountain := worthBasic(1, "Mountain", "R")
	glade := manaLand(cardID(2), 0, "Cinder Glade", "Land — Mountain Forest", "{R|G}")
	if got := hideawayPick(t, heuristic.DefaultConfig(), reason, mountain, glade); got != "choose Cinder Glade" {
		t.Errorf("chose %q, want the land that makes both colours", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceLandWorth = false
	if got := hideawayPick(t, off, reason, mountain, glade); got != "choose Mountain" {
		t.Errorf("PriceLandWorth off chose %q, want the first land", got)
	}
	// Guard: a cheap spell is still hidden before the best land.
	bolt := spell(cardID(3), 0, "Shock", "{R}")
	if got := hideawayPick(t, heuristic.DefaultConfig(), reason, glade, bolt); got != "choose Shock" {
		t.Errorf("chose %q, want the spell", got)
	}
}
