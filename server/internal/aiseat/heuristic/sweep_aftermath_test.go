package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_aftermath_test.go is #7090: Elspeth, Sun's Champion's −3 pays the
// death drains it sets off (Config.PriceActivatedSweepDrains) and gives
// back its victims' death tokens and the edicts their deaths set off
// (Config.PriceSweepAftermath).

// teysaBoard is mixed 55205 B T16: the bot at life with Elspeth on 4
// loyalty, Lyra (5/5) and three 3/3 Soldiers; seat 1 with Teysa Karlov,
// Wurmcoil Engine, Kokusho and Dictate of Erebos.
func teysaBoard(t *testing.T, life int) aiseat.Input {
	t.Helper()
	remove := []string{"remove"}
	e := protocol.CardView{
		InstanceID: cardID(1), Name: "Elspeth, Sun's Champion",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Elspeth", ManaCost: "{4}{W}{W}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4}, StartingLoyalty: 4,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: Create three 1/1 white Soldier creature tokens.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
			{Index: 1, Ref: "own:1", Label: "−3: Destroy all creatures with power 4 or greater.", SorcerySpeed: true, LoyaltyCost: loyaltyp(-3),
				Purpose: &protocol.PurposeView{Sweep: &powerSweep}},
		},
	}
	teysa := creature(cardID(10), 1, "Teysa Karlov", 2, 4)
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	wurmcoil := selfDiesTokens(creature(cardID(11), 1, "Wurmcoil Engine", 6, 6), "", 2, 3, 3)
	wurmcoil.ManaCost = "{6}"
	koku := creature(cardID(12), 1, "Kokusho, the Evening Star", 5, 5)
	koku.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 5 life, you gain that much", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", LoseLifeEachOpponent: 5}}}
	dictate := protocol.CardView{InstanceID: cardID(13), Name: "Dictate of Erebos", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Enchantment", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "each opponent sacrifices a creature",
			Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &remove}}}}
	bf := []protocol.CardView{e, creature(cardID(2), 0, "Lyra Dawnbringer", 5, 5, keywords("flying", "lifelink")),
		teysa, wurmcoil, koku, dictate}
	for i := 0; i < 3; i++ {
		bf = append(bf, creature(cardID(3+i), 0, "Soldier", 3, 3))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(2), withLife(life)), newSeat(1, withHandCount(3), withLife(30))},
		withBattlefield(bf...), withTurn(16, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	row := func(i, loyalty int, label string) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(e.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": e.InstanceID, "ability_index": i}),
			Cost:   &legal.MoveCost{Loyalty: loyalty},
		}
	}
	return input(0, v, passMove(0), row(0, 1, elspethPlus), row(1, -3, elspethMinus))
}

func noSweepAftermath() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceActivatedSweepDrains = false
	c.PriceSweepAftermath = false
	return heuristic.NewWithConfig(c)
}

// At 21 life the −3 is not taken: Kokusho's doubled drain, the four Wurms
// and the Soldiers sacrificed to Dictate cost more than it removes.
func TestElspethMinusIntoTeysaIsNotTaken(t *testing.T) {
	in := teysaBoard(t, 21)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == elspethMinus {
		t.Errorf("the heuristic chose the −3 into Teysa, Wurmcoil, Kokusho and Dictate")
	}
	if got := chose(t, in, decide(t, noSweepAftermath(), in)); got != elspethMinus {
		t.Errorf("with the switches off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// At 10 life Kokusho's doubled drain is the bot's whole life: the −3 is
// refused on the drain alone.
func TestElspethMinusAtALethalDrainIsRefused(t *testing.T) {
	in := teysaBoard(t, 10)
	c := heuristic.DefaultConfig()
	c.PriceSweepAftermath = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == elspethMinus {
		t.Errorf("the heuristic took the −3 into a drain of 10 at 10 life")
	}
	c.PriceActivatedSweepDrains = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != elspethMinus {
		t.Errorf("with PriceActivatedSweepDrains off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
