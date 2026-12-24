package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// sacrifice_fuel_per_target_test.go — #7849. A one-permanent sacrifice
// cost offered every candidate in board order, and the target walk and
// the payments share MaxExpansionPerSource. So Laurine, the Diversion's
// "{2}, Sacrifice an artifact or creature: Goad target creature." gave
// its first target eight payments and its second the four that were left:
// the seat's creatures, which came first on the board, Laurine among
// them. The heuristic paid with Laurine, attacking, beside three Blood
// tokens (seed 796300400, turn 8). The pool is now in the seat's fuel
// order (Options.OrderCostFuel), so every target is offered the cheapest
// payment first; with no fuel order the board order is unchanged.

const oracleLaurine = "f2f8847d-17a8-4c26-8a7a-1bb6c02f2b39"

// laurineBoard is the seat's main phase with Laurine and four other
// creatures on the battlefield before three Blood tokens, two Swamps,
// and two opposing creatures to goad.
func laurineBoard(t *testing.T) (g *game.Game, seat *game.Player, laurine uuid.UUID, bloods map[uuid.UUID]bool, targets []uuid.UUID) {
	t.Helper()
	g = newTable(t)
	seat = g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	opp := opponentOf(g, seat)
	laurine = battlefieldCard(g, seat, game.Card{Name: "Laurine, the Diversion", TypeLine: "Legendary Creature — Human Rogue", ManaCost: "{2}{R}", OracleID: oracleLaurine, Power: 3, Toughness: 3})
	for _, n := range []string{"Olivia", "Kamber", "Kellogg", "Marauder"} {
		battlefieldCard(g, seat, creature(n, "{2}{B}", 3, 3))
	}
	bloods = map[uuid.UUID]bool{}
	for range 3 {
		bloods[battlefieldCard(g, seat, token("Blood", "Artifact — Blood"))] = true
	}
	lands(g, seat, "Swamp", "Swamp", 2)
	targets = []uuid.UUID{
		battlefieldCard(g, opp, creature("Summon: Yojimbo", "{3}{W}", 5, 5)),
		battlefieldCard(g, opp, creature("Owlin Spiralmancer", "{2}{U}", 2, 3)),
	}
	return g, seat, laurine, bloods, targets
}

// tokensAreCheap prices the Bloods as the fuel the seat misses least.
func tokensAreCheap(bloods map[uuid.UUID]bool) legal.CostFuelOrder {
	return func(c legal.TargetCandidate) float64 {
		if bloods[c.ID] {
			return 0
		}
		return 5
	}
}

// theirsFirst ranks the two opposing creatures first, as the heuristic's
// target order did in the game.
func theirsFirst(targets []uuid.UUID) legal.TargetOrder {
	return func(c legal.TargetCandidate) float64 {
		for i, id := range targets {
			if c.ID == id {
				return float64(10 - i)
			}
		}
		return 0
	}
}

// laurinePayments is each target's sacrifice payments, in offered order.
func laurinePayments(t *testing.T, moves []legal.Move, laurine uuid.UUID, targets []uuid.UUID) map[uuid.UUID][]string {
	t.Helper()
	out := map[uuid.UUID][]string{}
	for _, m := range movesFrom(moves, laurine, legal.KindActivate) {
		for _, tg := range targets {
			if paramsName(m, tg) {
				out[tg] = append(out[tg], sacrificeIDsOf(t, m)...)
			}
		}
	}
	return out
}

func TestEveryTargetIsOfferedTheCheapestSacrificeFirst(t *testing.T) {
	g, seat, laurine, bloods, targets := laurineBoard(t)
	moves := legal.EnumerateForWithOptions(g, seat.ID, legal.Options{OrderCostFuel: tokensAreCheap(bloods), OrderTargets: theirsFirst(targets)})
	pays := laurinePayments(t, moves, laurine, targets)
	for i, tg := range targets {
		got := pays[tg]
		if len(got) == 0 {
			t.Fatalf("target %d is offered no payment", i+1)
		}
		id, _ := uuid.Parse(got[0])
		if !bloods[id] {
			t.Errorf("target %d's first payment is %s, want a Blood token (payments %v)", i+1, got[0], got)
		}
		for _, s := range got {
			if s == laurine.String() && len(got) <= len(bloods) {
				t.Errorf("target %d is offered Laurine among %d payments while three Bloods are cheaper", i+1, len(got))
			}
		}
	}
}

// With no fuel order (every non-bot caller), the payments keep board
// order, as before #7849.
func TestSacrificePaymentsKeepBoardOrderWithNoFuelOrder(t *testing.T) {
	g, seat, laurine, _, targets := laurineBoard(t)
	pays := laurinePayments(t, legal.EnumerateForWithOptions(g, seat.ID, legal.Options{OrderTargets: theirsFirst(targets)}), laurine, targets)
	if got := pays[targets[0]]; len(got) == 0 || got[0] != laurine.String() {
		t.Errorf("first target's first payment %v, want Laurine (board order)", got)
	}
}
