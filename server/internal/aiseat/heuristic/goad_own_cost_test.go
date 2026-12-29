package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_own_cost_test.go pins #10151's Config.OwnGoadPickCost (bot332): at a
// free-for-all table, a goad or suspect trigger's pick at the bot's own
// creature is a cost, as #10118's TeamGoadPickCost makes it at a team
// table, not OwnPermanentTarget's pump plus.

func noOwnGoadPickCost(c *heuristic.Config) { c.OwnGoadPickCost = false }

// nellyOwnPick is Nelly Borca's attack trigger at a four-seat free-for-all
// table, the bot (seat 0) on 1 life, picking among `targets` (labelled
// `picks`), with Nelly and the targets on the battlefield.
func nellyOwnPick(t *testing.T, nelly protocol.CardView, picks []string, targets []protocol.CardView) aiseat.Input {
	t.Helper()
	ch := protocol.PendingChoiceView{
		ID: "suspect", Kind: "pick_target", Chooser: seatID(0).String(), Reason: nellyReason,
		Source: nelly.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
	board := []protocol.CardView{nelly}
	for _, c := range targets {
		if c.InstanceID != nelly.InstanceID {
			board = append(board, c)
		}
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(1)), newSeat(1), newSeat(2), newSeat(3)}
	v := newView(seats, withBattlefield(board...), withTurn(11, 0, "declare_attackers"), withChoice(ch))
	in := input(0, v)
	for i, label := range picks {
		in.Moves = append(in.Moves, choiceMove(t, 0, "suspect", label, map[string]any{"target": cardTarget(targets[i].InstanceID)}))
	}
	return in
}

// Seed 3320302, round 11, seq 1682: heuristic0 on 1 life had Nelly's
// trigger suspect its own untapped, vigilant Nelly (+0.40), the first of
// its own creatures listed, over an opposing creature the pick can't
// usefully take (0). Here that one is already suspected.
func TestASuspectTriggerSparesTheBotsOwnBlocker(t *testing.T) {
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 3, 5, keywords("vigilance"), attacking(2))
	crew := creature(cardID(2), 0, "Captivating Crew", 4, 3, tapped())
	vampire := creature(cardID(3), 3, "Vampire", 2, 2, tapped(), func(c *protocol.CardView) { c.Suspected = true })
	in := nellyOwnPick(t, nelly, []string{"Nelly", "Captivating Crew", "Vampire"}, []protocol.CardView{nelly, crew, vampire})
	if got := chose(t, in, decideWith(t, in, nil)); got != "Vampire" {
		t.Errorf("the heuristic suspected %q, want the opponent's Vampire over its own creatures", got)
	}
	if got := chose(t, in, decideWith(t, in, noOwnGoadPickCost)); got != "Nelly" {
		t.Errorf("switch off: the heuristic suspected %q; the test no longer shows the difference", got)
	}
}

// Seed 3320302, round 12, seq 1778: every legal pick was the bot's own, all
// at +0.40, and the first listed won. The cheapest body is taken.
func TestAForcedOwnSuspectTakesTheCheapestBody(t *testing.T) {
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 3, 5, keywords("vigilance"), attacking(2))
	olivia := creature(cardID(2), 0, "Olivia, Opulent Outlaw", 3, 3, tapped(), func(c *protocol.CardView) { c.IsCommander = true })
	rogue := creature(cardID(3), 0, "Rogue", 2, 2, func(c *protocol.CardView) { c.IsToken = true })
	in := nellyOwnPick(t, nelly, []string{"Nelly", "Olivia", "Rogue"}, []protocol.CardView{nelly, olivia, rogue})
	if got := chose(t, in, decideWith(t, in, nil)); got != "Rogue" {
		t.Errorf("the heuristic suspected %q, want its 2/2 Rogue token", got)
	}
	if got := chose(t, in, decideWith(t, in, noOwnGoadPickCost)); got != "Nelly" {
		t.Errorf("switch off: the heuristic suspected %q; the test no longer shows the difference", got)
	}
}

// Guard: with no pick of the bot's own, the switch changes nothing.
func TestOwnGoadPickCostLeavesOpposingPicksAlone(t *testing.T) {
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 3, 5, keywords("vigilance"), attacking(2))
	big := creature(cardID(2), 2, "Big", 6, 6)
	small := creature(cardID(3), 3, "Small", 1, 1)
	in := nellyOwnPick(t, nelly, []string{"Big", "Small"}, []protocol.CardView{big, small})
	on, off := chose(t, in, decideWith(t, in, nil)), chose(t, in, decideWith(t, in, noOwnGoadPickCost))
	if on != off {
		t.Errorf("the switch moved an opposing pick from %q to %q", off, on)
	}
}
