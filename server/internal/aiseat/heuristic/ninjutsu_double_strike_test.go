package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninjutsu_double_strike_test.go — #8311: data96, seed 9696202 round 10.
// Sunhome gave Goldspan Dragon (4/4) double strike, and it attacked a seat
// on 7 alone, unblocked: 8, lethal. The bot swapped it for Orochi
// Soul-Reaver (5/5) by ninjutsu (+3.31), and the seat lived on 2.
// ninjutsuLosesKill counted Goldspan's power once.

// orochiCard is Orochi Soul-Reaver as the hand projects it: a 5/5 Ninja
// for {5}{B}{B} with "Ninjutsu {3}{B}" and its hit trigger.
func orochiCard(id string) protocol.CardView {
	c := creature(id, 0, "Orochi Soul-Reaver", 5, 5)
	c.TypeLine = "Creature — Demon Ninja"
	c.ManaCost = "{5}{B}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card and that player discards a card"}}
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {3}{B}", ManaCost: "{3}{B}"}}
	return c
}

func orochiMove(t *testing.T, ninja, ret string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Orochi Soul-Reaver: Ninjutsu {3}{B}", Source: uuid.MustParse(ninja),
		Params: mustJSON(t, map[string]any{"source_card_id": ninja, "ability_index": 0, "return_ids": []string{ret}}),
	}
}

// goldspanSwap is the bot's declare blockers step: a 4/4 flier with
// double strike attacks seat 1 on `life`, unblocked, and Orochi is in
// hand.
func goldspanSwap(t *testing.T, life int) (protocol.GameView, legal.Move) {
	dragon := creature(cardID(2), 0, "Goldspan Dragon", 4, 4)
	dragon.Abilities = []string{"flying", "haste", "double strike"}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(orochiCard(cardID(1)))),
		newSeat(1, withLife(life)),
	},
		withBattlefield(unblockedAttacker(dragon)),
		withTurn(10, 0, "declare_blockers"),
	)
	return v, orochiMove(t, cardID(1), cardID(2))
}

func TestTheBotDoesNotNinjutsuAwayADoubleStrikersKill(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.NinjutsuReadsDoubleStrike = false
	v, swap := goldspanSwap(t, 7)
	in := input(0, v, passMove(0), swap)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != swap.Label {
		t.Fatalf("back-out chose %q; this board no longer shows the swap that throws the kill away", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: Goldspan's 8 kills the seat on 7 and Orochi's 5 does not", got)
	}
	// The control: at 40 no kill is at stake, and the swap gives up 8
	// damage for 5, so it is no longer priced as a gain in damage.
	v, swap = goldspanSwap(t, 40)
	in = input(0, v, passMove(0), swap)
	vOn, vOff := swapPrice(t, on, in, 1), swapPrice(t, off, in, 1)
	if vOn >= vOff {
		t.Errorf("at 40 the swap is %.2f on and %.2f off; want it lower on, for the 3 damage it gives up", vOn, vOff)
	}
}

// swapPrice is the price cfg gives move index idx of in.
func swapPrice(t *testing.T, cfg heuristic.Config, in aiseat.Input, idx int) float64 {
	t.Helper()
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == idx {
			return c.Value
		}
	}
	t.Fatalf("move %d was not ranked", idx)
	return 0
}
