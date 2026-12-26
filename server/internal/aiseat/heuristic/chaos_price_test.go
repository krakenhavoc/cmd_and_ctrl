package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chaos_price_test.go is Config.PriceChaosRows (chaos_price.go, #8337).
// In bot139's 24 Planechase games the free planar die was rolled 13 times
// under Academy at Tolaria West (chaos: discard your hand) and 5 under
// Astral Arena (chaos: 2 damage to each creature).

// academy is Academy at Tolaria West as the wire carries it: its end-step
// draw and its chaos row, marked.
func academy() protocol.CardView {
	return protocol.CardView{InstanceID: cardID(61), Name: "Academy at Tolaria West", TypeLine: "Plane — Dominaria",
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "if you have no cards in hand, draw seven cards"},
			{Kind: "triggered", Label: "discard your hand", Chaos: true},
		}}
}

// astralArena is Astral Arena with its declared chaos sweep.
func astralArena() protocol.CardView {
	return protocol.CardView{InstanceID: cardID(60), Name: "Astral Arena", TypeLine: "Plane — Kolbahan",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each creature", Chaos: true,
			Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 2}}}}}
}

// bigSpells is n cards the bot can't cast this turn.
func bigSpells(n int) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = protocol.CardView{InstanceID: cardID(70 + i), Name: "Big Spell", Owner: seatID(0).String(),
			Controller: seatID(0).String(), TypeLine: "Sorcery", ManaCost: "{7}{U}", KnownByYou: true}
	}
	return out
}

// freeDieTable is seat 0's own precombat main phase with nothing to do
// but pass or roll the {0} die under plane, with the hand and board given.
func freeDieTable(t *testing.T, plane protocol.CardView, hand, board []protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	in := onPlanechase(t, input(0, v, passMove(0)), "{0}")
	in.View.Planechase.PlanarController = seatID(0).String()
	in.View.Planechase.FaceUp = []protocol.CardView{plane}
	return in
}

func withoutChaosPrice() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceChaosRows = false })
}

// The clearly wrong rolls: four cards in hand under Academy, and the bot's
// three creatures alone under Astral Arena. The switch off rolls both.
func TestChaosPriceSkipsTheFreeRollThatHurts(t *testing.T) {
	bears := []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2), creature(cardID(2), 0, "Bear", 2, 2), creature(cardID(3), 0, "Bear", 2, 2)}
	for _, tc := range []struct {
		name string
		in   func(t *testing.T) aiseat.Input
	}{
		{"academy, four cards in hand", func(t *testing.T) aiseat.Input { return freeDieTable(t, academy(), bigSpells(4), nil) }},
		{"astral arena, only the bot's creatures", func(t *testing.T) aiseat.Input { return freeDieTable(t, astralArena(), nil, bears) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in(t)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" {
				t.Fatalf("chose %q (%q), want the pass: the chaos costs more than the free roll", got, d.Reason)
			}
			if got := chose(t, in, decide(t, withoutChaosPrice(), in)); got != "Roll the planar die {0}" {
				t.Fatalf("PriceChaosRows off chose %q; the test no longer shows the difference", got)
			}
		})
	}
}

// A chaos that costs little, or helps, keeps the free roll.
func TestChaosPriceKeepsTheFreeRollOtherwise(t *testing.T) {
	theirs := []protocol.CardView{creature(cardID(1), 1, "Bear", 2, 2), creature(cardID(2), 1, "Bear", 2, 2), creature(cardID(3), 1, "Bear", 2, 2)}
	for _, tc := range []struct {
		name string
		in   func(t *testing.T) aiseat.Input
	}{
		{"academy, an empty hand", func(t *testing.T) aiseat.Input { return freeDieTable(t, academy(), nil, nil) }},
		{"academy, one card in hand", func(t *testing.T) aiseat.Input { return freeDieTable(t, academy(), bigSpells(1), nil) }},
		{"astral arena, only an opponent's creatures", func(t *testing.T) aiseat.Input { return freeDieTable(t, astralArena(), nil, theirs) }},
		{"a plane with an unread chaos", func(t *testing.T) aiseat.Input {
			return freeDieTable(t, protocol.CardView{InstanceID: cardID(62), Name: "Kessig", TypeLine: "Plane — Innistrad",
				AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "creatures you control get +2/+0", Chaos: true}}}, bigSpells(4), nil)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in(t)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Roll the planar die {0}" {
				t.Fatalf("chose %q (%q), want the free roll", got, d.Reason)
			}
		})
	}
}

// #8328's paid roll reads the same price: under Astral Arena with only an
// opponent's creatures it rolls (the old sweep gate passed), and under
// Academy with a card in hand it passes.
func TestChaosPriceGatesTheSpareManaRoll(t *testing.T) {
	theirs := []protocol.CardView{creature(cardID(1), 1, "Bear", 2, 2), creature(cardID(2), 1, "Bear", 2, 2)}
	arena := spareDieTable(t, "postcombat_main", "{1}", 3)
	arena.View.Battlefield.Cards = append(arena.View.Battlefield.Cards, theirs...)
	arena.View.Planechase.PlanarController = seatID(0).String()
	arena.View.Planechase.FaceUp = []protocol.CardView{astralArena()}
	if got := chose(t, arena, decide(t, heuristic.New(), arena)); got != "Roll the planar die {1}" {
		t.Errorf("under Astral Arena with only an opponent's creatures chose %q, want the paid roll", got)
	}
	if got := chose(t, arena, decide(t, withoutChaosPrice(), arena)); got != "Pass priority" {
		t.Errorf("PriceChaosRows off chose %q, want the old sweep gate's pass", got)
	}
	acad := spareDieTable(t, "postcombat_main", "{1}", 3, bigSpells(1)...)
	acad.View.Planechase.PlanarController = seatID(0).String()
	acad.View.Planechase.FaceUp = []protocol.CardView{academy()}
	if got := chose(t, acad, decide(t, heuristic.New(), acad)); got != "Pass priority" {
		t.Errorf("under Academy with a card in hand chose %q, want the pass", got)
	}
}

// Under Academy with cards in hand a chaos is the roll to ignore.
func TestChaosPriceIgnoresAChaosThatHurts(t *testing.T) {
	in := diceIgnoreInput(t, "chaos", "blank")
	in.View.Seats[0].Hand.Cards = bigSpells(3)
	in.View.Planechase = &protocol.PlanechaseView{PlanarController: seatID(0).String(), FaceUp: []protocol.CardView{academy()}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ignore the chaos (die 1)" {
		t.Errorf("chose %q, want the chaos ignored", got)
	}
	if got := chose(t, in, decide(t, withoutChaosPrice(), in)); !strings.Contains(got, "blank") {
		t.Errorf("PriceChaosRows off chose %q, want the chaos kept as before", got)
	}
}
