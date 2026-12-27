package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// turn_creature_attack_test.go pins #8702 (turn_creature_attack.go): a
// creature only this turn blocks nothing at home, so it attacks where no
// block kills it.

// crewed marks a Vehicle crewed this turn: a creature until end of turn.
func crewed() cardOpt {
	return func(c *protocol.CardView) {
		c.TypeLine = "Artifact Creature — Vehicle"
		c.CreatureThisTurnOnly = true
	}
}

// turnBoard is borrowedBoard's table with the bot's 3/3 a Vehicle it
// crewed this turn: the bot at 4 life, seat 1's 4/4 to swing back with
// and seat 2's 1/5 wall. wall sets the wall's power.
func turnBoard(wall int, opts ...cardOpt) ([]protocol.PlayerView, []protocol.CardView) {
	return []protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1), newSeat(2)}, []protocol.CardView{
		creature(cardID(1), 0, "Filigree Racer", 3, 3, append([]cardOpt{crewed()}, opts...)...),
		creature(cardID(900), 1, "Hill Giant", 4, 4),
		creature(cardID(901), 2, "Wall of Air", wall, 5),
	}
}

func turnMoves(t *testing.T) []legal.Move {
	return []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
}

// The crewed Racer can't block the Giant on seat 1's turn, so it attacks,
// at seat 2, whose wall can't kill it; the Giant would.
func TestCrewedVehicleAttacks8702(t *testing.T) {
	seats, cards := turnBoard(1)
	got, why := homeChoice(t, seats, cards, turnMoves(t), nil)
	if !strings.Contains(got, "Attack Seat2") {
		t.Errorf("decided %q (%s); the Racer is a creature this turn only, so it attacks the seat that can't kill it", got, why)
	}
	off := func(c *heuristic.Config) { c.TurnCreaturesAttack = false }
	if got, why := homeChoice(t, seats, cards, turnMoves(t), off); !strings.Contains(got, "Pass") {
		t.Errorf("switch off: decided %q (%s); want the old pass", got, why)
	}
}

// Bello's Ghirapur Orrery: an indestructible 4/4 only on its controller's
// turn attacks even into the Giant's seat, which can't kill it.
func TestIndestructibleTurnCreatureAttacks8702(t *testing.T) {
	seats, cards := turnBoard(4, keywords("indestructible", "haste"))
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1)}
	if got, why := homeChoice(t, seats, cards, moves, nil); !strings.Contains(got, "Attack") {
		t.Errorf("decided %q (%s); nothing kills the indestructible Orrery", got, why)
	}
}

// It stays home when every seat has a block that kills it, when its {T}
// makes mana (a creature land), and when it is a creature for good.
func TestTurnCreatureStaysHome8702(t *testing.T) {
	land := func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Ref: "land:C", Label: "Add {C}", TapCost: true, Produced: "{C}"}}
	}
	forGood := func(c *protocol.CardView) { c.CreatureThisTurnOnly = false }
	for name, tc := range map[string]struct {
		wall int
		opts []cardOpt
	}{
		"every seat kills it": {wall: 3},
		"a mana land":         {wall: 1, opts: []cardOpt{land}},
		"a creature for good": {wall: 1, opts: []cardOpt{forGood}},
	} {
		seats, cards := turnBoard(tc.wall, tc.opts...)
		if got, why := homeChoice(t, seats, cards, turnMoves(t), nil); !strings.Contains(got, "Pass") {
			t.Errorf("%s: decided %q (%s); want the pass", name, got, why)
		}
	}
}
