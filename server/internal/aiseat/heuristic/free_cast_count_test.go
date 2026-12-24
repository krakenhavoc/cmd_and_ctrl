package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_cast_count_test.go is #7941's Config.PriceFreeCastTopCount:
// Aetherworks Marvel's free cast off the top six.

const marvelLabel = "{T}, Pay six {E}: Look at the top six cards of your library. You may cast a spell from among them without paying its mana cost."

// marvelBoard is seat 0 with Aetherworks Marvel, six energy and a library
// of `library` cards in its own precombat main phase.
func marvelBoard(t *testing.T, library int) aiseat.Input {
	t.Helper()
	marvel := permanent(cardID(1), "Aetherworks Marvel", "Legendary Artifact")
	marvel.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: marvelLabel, TapCost: true, EnergyCost: 6,
		Purpose: &protocol.PurposeView{FreeCastTopCount: 6, Answers: &[]string{"value"}}}}
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(4, 40), marvel)...), withTurn(9, 0, "precombat_main"))
	v.Seats[0].Energy = 6
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, cardID(1), "Aetherworks Marvel: "+marvelLabel, &legal.MoveCost{Energy: 6})
	return input(0, v, passMove(0), m)
}

// With the switch on, a full Marvel in the bot's own main phase is used;
// off, it keeps the flat price under the pass bar, as in judged62's 34
// offers.
func TestAetherworksMarvelCastsOffTheTopSix(t *testing.T) {
	in := marvelBoard(t, 60)
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("switch on: chose %q (%s), want the Marvel", in.Moves[d.Index].Label, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceFreeCastTopCount = false })
	if d := decide(t, off, in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass (the test no longer shows the difference)", in.Moves[d.Index].Label, d.Reason)
	}
}

// The look is worth less with fewer cards to look at, and nothing with an
// empty library.
func TestAetherworksMarvelReadsTheLibrary(t *testing.T) {
	p := heuristic.New()
	full := rankValue(t, p, marvelBoard(t, 60), "Aetherworks Marvel: "+marvelLabel)
	one := rankValue(t, p, marvelBoard(t, 1), "Aetherworks Marvel: "+marvelLabel)
	empty := rankValue(t, p, marvelBoard(t, 0), "Aetherworks Marvel: "+marvelLabel)
	t.Logf("six cards %.2f, one %.2f, none %.2f", full, one, empty)
	if !(full > one && one > empty) {
		t.Errorf("six cards %.2f, one %.2f, none %.2f: want falling", full, one, empty)
	}
}
