package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_harm_pick_test.go pins #10273 (emperor_harm_pick.go): at an
// Emperor table a forced harmful player pick between the bot and its
// teammate spares the emperor.

func emperorHarmPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.EmperorAware = on
	return heuristic.NewWithConfig(c)
}

// lordOfPainPick is seat chooser's pick for The Lord of Pain's "another
// target player", the Lord under chooser's control, with the given
// players on offer, in that order.
func lordOfPainPick(t *testing.T, chooser int, offered ...int) aiseat.Input {
	lord := creature(cardID(1), chooser, "The Lord of Pain", 5, 5, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "The Lord of Pain — damage equal to that spell's mana value to another target player"}}
	})
	key := lord.InstanceID + "|triggered|0|The Lord of Pain — damage equal to that spell's mana value to another target player|step0"
	v := newView(emperorSeats(), withBattlefield(lord), withTurn(6, 3, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(chooser).String(), Reason: "another target player",
			Source: lord.InstanceID, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	in := input(chooser, v)
	for _, s := range offered {
		in.Moves = append(in.Moves, choiceMove(t, chooser, "pick", seatID(s).String(), map[string]any{"target": playerTarget(s)}))
	}
	return in
}

// Seed 18120702, round 6: the general (seat 2 here, its emperor seat 1)
// had only its emperor and itself to pick, and picked the emperor. It
// now picks itself.
func TestAGeneralTakesTheLordOfPainsDamageItself(t *testing.T) {
	in := lordOfPainPick(t, 2, 1, 2)
	if got := chose(t, in, decide(t, emperorHarmPolicy(true), in)); got != seatID(2).String() {
		t.Errorf("chose %s, want itself (%s), not its emperor", got, seatID(2))
	}
	if got := chose(t, in, decide(t, emperorHarmPolicy(false), in)); got != seatID(1).String() {
		t.Errorf("switch off chose %s, want the tie's first, the emperor; the test no longer shows the difference", got)
	}
}

// The emperor, with only itself and a general to pick, picks the general.
func TestAnEmperorPutsTheLordOfPainsDamageOnAGeneral(t *testing.T) {
	in := lordOfPainPick(t, 1, 1, 0)
	if got := chose(t, in, decide(t, emperorHarmPolicy(true), in)); got != seatID(0).String() {
		t.Errorf("chose %s, want its general (%s)", got, seatID(0))
	}
}

// An opponent in reach is still the pick.
func TestTheLordOfPainStillPicksAnOpponent(t *testing.T) {
	in := lordOfPainPick(t, 2, 1, 2, 3)
	if got := chose(t, in, decide(t, emperorHarmPolicy(true), in)); got != seatID(3).String() {
		t.Errorf("chose %s, want the opponent (%s)", got, seatID(3))
	}
}
