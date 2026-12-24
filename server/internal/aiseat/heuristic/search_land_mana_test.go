package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_land_mana_test.go pins Config.SearchReadsLandMana (#7343).

// wantLandMana checks the pick with the switch on and with it off.
func wantLandMana(t *testing.T, in aiseat.Input, on, off string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != on {
		t.Errorf("chose %q, want %q", got, on)
	}
	cfg := heuristic.DefaultConfig()
	cfg.SearchReadsLandMana = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != off {
		t.Errorf("SearchReadsLandMana off chose %q, want %q", got, off)
	}
}

func landBasic(id int, name, produced string) protocol.CardView {
	return withEntry(manaLand(cardID(id), 0, name, "Basic Land — "+name, produced), "untapped")
}

// shrine is Shrine of the Forsaken Gods; unmet is its {C}{C} row's
// condition_unmet.
func shrine(id int, unmet bool) protocol.CardView {
	c := withEntry(manaLand(cardID(id), 0, "Shrine of the Forsaken Gods", "Land", "{C}"), "untapped")
	c.ManaAbilities = append(c.ManaAbilities, protocol.ManaAbilityView{
		Index: 1, Label: "Add {C}{C} (colorless spells only, seven+ lands)", TapCost: true,
		Produced: "{C}{C}", Restrictions: []string{"purpose:cast", "colorless"}, ConditionUnmet: unmet,
	})
	return c
}

// judged-544f4de2-1304-s0: Kaust's {R/W} asks for white as well as red.
func TestALandSearchReadsTheCommandersHybridColours(t *testing.T) {
	seat := newSeat(0)
	bf := []protocol.CardView{
		creature(cardID(999), 0, "Kaust, Eyes of the Glade", 2, 2, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = "{R/W}{G}", true
		}),
		landBasic(20, "Forest", "{G}"), landBasic(21, "Forest", "{G}"), landBasic(22, "Forest", "{G}"),
		landBasic(23, "Mountain", "{R}"), landBasic(24, "Mountain", "{R}"), landBasic(25, "Mountain", "{R}"),
		manaLand(cardID(26), 0, "Clifftop Retreat", "Land", "{R|W}"),
	}
	in := searchFor(t, seat, bf, landBasic(10, "Forest", "{G}"), landBasic(11, "Plains", "{W}"))
	wantLandMana(t, in, "take Plains", "take Forest")
}

// judged-28468979-2258-s2: {C}{C} in hand, and a land that taps for two.
// With the row's condition unmet the Shrine is one colourless source, no
// better than another.
func TestALandSearchReadsColourlessNeedAndTheSecondMana(t *testing.T) {
	board := func() (protocol.PlayerView, []protocol.CardView) {
		return newSeat(0, withHand(
			creature(cardID(1), 0, "Inversion Behemoth", 2, 9, func(c *protocol.CardView) { c.ManaCost = "{2}{C}{C}" }),
			spell(cardID(2), 0, "Beast Within", "{2}{G}"),
		)), []protocol.CardView{
			landBasic(20, "Forest", "{G}"), landBasic(21, "Forest", "{G}"), landBasic(22, "Forest", "{G}"),
			landBasic(23, "Island", "{U}"), landBasic(24, "Island", "{U}"), landBasic(25, "Swamp", "{B}"),
			withEntry(manaLand(cardID(26), 0, "Wastes", "Basic Land", "{C}"), "untapped"),
		}
	}
	wastes := withEntry(manaLand(cardID(11), 0, "Wastes", "Basic Land", "{C}"), "untapped")

	seat, bf := board()
	in := searchFor(t, seat, bf, wastes, shrine(12, false))
	wantLandMana(t, in, "take Shrine of the Forsaken Gods", "take Wastes")

	seat, bf = board()
	in = searchFor(t, seat, bf, wastes, shrine(12, true))
	wantLandMana(t, in, "take Wastes", "take Wastes")
}

// Mana that nothing in hand can spend is worth nothing: the Shrine's
// {C}{C} casts only colourless spells, and the hand is green.
func TestALandSearchIgnoresManaNoCardCanSpend(t *testing.T) {
	green := spell(cardID(1), 0, "Harmonize", "{2}{G}{G}")
	green.Colors = []string{"G"}
	seat := newSeat(0, withHand(green))
	bf := []protocol.CardView{landBasic(20, "Forest", "{G}"), landBasic(21, "Forest", "{G}"), landBasic(22, "Forest", "{G}")}
	in := searchFor(t, seat, bf, landBasic(10, "Forest", "{G}"), shrine(12, false))
	wantLandMana(t, in, "take Forest", "take Forest")
}

// judged-b07b72d9-545-s2: to the hand after the land drop, a land whose
// entry the view does not state loses the tie to one that enters untapped.
func TestALandSearchedToTheHandReadsItsEntry(t *testing.T) {
	ruins := manaLand(cardID(10), 0, "Foreboding Ruins", "Land", "{B|R}")
	summit := manaLand(cardID(11), 0, "Dragonskull Summit", "Land", "{B|R}")
	summit.Purpose = &protocol.PurposeView{LandEntryUnlessLandTypes: "Swamp Mountain"}
	catacomb := manaLand(cardID(12), 0, "Drowned Catacomb", "Land", "{B|U}")
	catacomb.Purpose = &protocol.PurposeView{LandEntryUnlessLandTypes: "Island Swamp"}

	search := func(opts ...protocol.CardView) aiseat.Input {
		seat := newSeat(0, withHand(spell(cardID(1), 0, "Phyrexian Arena", "{1}{B}{B}")))
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
		bf := []protocol.CardView{landBasic(20, "Mountain", "{R}"), landBasic(21, "Forest", "{G}"), landBasic(22, "Forest", "{G}")}
		in := searchFor(t, seat, bf, opts...)
		in.View.PendingChoices[0].SearchDest = "hand"
		return in
	}
	wantLandMana(t, search(ruins, summit), "take Dragonskull Summit", "take Foreboding Ruins")
	wantLandMana(t, search(catacomb, summit), "take Dragonskull Summit", "take Drowned Catacomb")
}
