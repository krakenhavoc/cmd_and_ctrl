package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// phase_out_pick_test.go pins #8313 (phase_out_pick.go). bot136's seed
// 1362005, turn 11: Ripples of Potential, cast in an opponent's
// declare-blockers step, phased out none of the planeswalkers, and
// Bloodghast took 2 loyalty off Tezzeret the Seeker.
func phaseOutPick(t *testing.T, p *heuristic.Policy, active int) string {
	t.Helper()
	const choiceID = "choice-ripples"
	walker := func(id, name string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
			TypeLine: "Legendary Planeswalker — " + name, KnownByYou: true, Counters: map[string]int{"loyalty": 4}}
	}
	ugin, tezz := walker(cardID(10), "Ugin"), walker(cardID(11), "Tezzeret")
	ghast := creature(cardID(20), 1, "Bloodghast", 2, 1, func(c *protocol.CardView) { c.AttackingTarget = cardID(11) })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ugin, tezz, ghast), withTurn(11, active, "declare_blockers"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "choose_cards", Chooser: seatID(0).String(),
			Reason:  "Ripples of Potential — choose any number of permanents you control that got a counter to phase out",
			Options: []protocol.CardView{ugin, tezz}, ChooseMax: 2, ChooseDestination: "phase_out",
		}))
	in := input(0, v)
	answer := func(label string, ids ...string) {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, label, map[string]any{"card_ids": ids}))
	}
	answer("choose nothing")
	answer("choose Ugin", cardID(10))
	answer("choose both", cardID(10), cardID(11))
	answer("choose Tezzeret", cardID(11))
	return chose(t, in, decide(t, p, in))
}

func TestRipplesPhasesOutTheAttackedPlaneswalker(t *testing.T) {
	if got := phaseOutPick(t, heuristic.New(), 1); got != "choose Tezzeret" {
		t.Errorf("chose %q, want the attacked planeswalker and nothing else", got)
	}
	off := heuristic.DefaultConfig()
	off.PricePhaseOutPicks = false
	if got := phaseOutPick(t, heuristic.NewWithConfig(off), 1); got != "choose nothing" {
		t.Errorf("PricePhaseOutPicks off chose %q, want the old first answer", got)
	}
	if heuristic.BaselineConfig().PricePhaseOutPicks || !heuristic.DefaultConfig().PricePhaseOutPicks {
		t.Error("PricePhaseOutPicks: want on in DefaultConfig and off in BaselineConfig")
	}
}
