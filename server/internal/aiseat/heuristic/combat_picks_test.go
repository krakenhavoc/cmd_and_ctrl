package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func blindPicks() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DamagePicksReadCombat = false })
}

// One point at the seat the swing kills with none to spare is worth more
// than a 1/1 (#7099, judged-190a01a9-1374-s0).
func TestPingGivesAnExactSwingItsMargin(t *testing.T) {
	build := func(life int) aiseat.Input {
		src := creature(cardID(1), 0, "Raging Regisaur", 4, 4, attacking(1))
		src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to any target"}}
		wurm := creature(cardID(2), 0, "Wurm", 14, 14, attacking(1))
		myr := creature(cardID(3), 2, "Myr", 1, 1)
		foe := newSeat(1)
		foe.Life = life
		v := newView([]protocol.PlayerView{newSeat(0), foe, newSeat(2)}, withBattlefield(src, wurm, myr), withTurn(8, 0, "declare_attackers"))
		ch := protocol.PendingChoiceView{ID: cardID(90), Kind: "pick_target", Chooser: seatID(0).String(), Source: src.InstanceID, Reason: "any target", Count: 1,
			PickTarget: &protocol.LegalTargetsView{Cards: []string{myr.InstanceID}, Players: []string{seatID(1).String()}}}
		v.PendingChoices = []protocol.PendingChoiceView{ch}
		return input(0, v, choiceMove(t, 0, ch.ID, "myr", map[string]any{"target": cardTarget(myr.InstanceID)}), choiceMove(t, 0, ch.ID, "face", map[string]any{"target": playerTarget(1)}))
	}
	for life, want := range map[int]string{18: "face", 19: "face", 24: "myr"} {
		in := build(life)
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != want {
			t.Errorf("%d life against a swing of 18: chose %q (%s), want %q", life, chose(t, in, d), d.Reason, want)
		}
	}
	in := build(18)
	if got := chose(t, in, decide(t, blindPicks(), in)); got != "myr" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}

// Storm asks for every copy's target at once: two Grapeshot copies kill a
// 2/2 that one does not (#7099, judged-92088670-2244-s1).
func TestDamageCopiesAddUpWhileMoreAreToBeAimed(t *testing.T) {
	shot := stackSpell(cardID(10), 0, "Grapeshot", &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 1}}})
	bear := creature(cardID(1), 1, "Veyran", 2, 2)
	build := func(copies int) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}, withBattlefield(bear), withTurn(6, 0, "precombat_main"), withStack(shot))
		moves := []legal.Move{}
		for i := range copies {
			ch := copyChoice(shot.InstanceID, "Choose new any target for the copy (or re-pick the same)")
			ch.ID = cardID(90 + i)
			v.PendingChoices = append(v.PendingChoices, ch)
			moves = append(moves, choiceMove(t, 0, ch.ID, "face", map[string]any{"target": playerTarget(2)}), choiceMove(t, 0, ch.ID, "bear", map[string]any{"target": cardTarget(bear.InstanceID)}))
		}
		return input(0, v, moves...)
	}
	in := build(2)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "bear" {
		t.Errorf("two copies: chose %q (%s), want the 2/2 they kill together", chose(t, in, d), d.Reason)
	}
	if got := chose(t, in, decide(t, blindPicks(), in)); got != "face" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	in = build(1)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "face" {
		t.Errorf("one copy: chose %q (%s), want the face: it does not kill the 2/2", chose(t, in, d), d.Reason)
	}
}

// Persistent Constrictor's counter kills the 2/1 and only shrinks the 4/3
// (#7099, judged-9f2bab54-1650-s1).
func TestShrinkCounterGoesWhereItKills(t *testing.T) {
	const label = "Persistent Constrictor \u2014 they lose 1 life, -1/-1 counter on up to one creature they control"
	src := creature(cardID(1), 0, "Persistent Constrictor", 5, 3)
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label}}
	big, small := creature(cardID(2), 1, "Ramirez", 4, 3), creature(cardID(3), 1, "Daredevil", 2, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}, withBattlefield(src, big, small), withTurn(8, 1, "upkeep"))
	ch := protocol.PendingChoiceView{ID: cardID(90), Kind: "pick_target", Chooser: seatID(0).String(), Source: src.InstanceID,
		Reason: "up to one target creature they control", SharedTargetKey: "oracle|triggered|0|" + label + "|step0", Count: 1,
		PickTarget: &protocol.LegalTargetsView{Max: 1, Cards: []string{big.InstanceID, small.InstanceID}}}
	v.PendingChoices = []protocol.PendingChoiceView{ch}
	in := input(0, v, choiceMove(t, 0, ch.ID, "big", map[string]any{"target": cardTarget(big.InstanceID)}),
		choiceMove(t, 0, ch.ID, "small", map[string]any{"target": cardTarget(small.InstanceID)}))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "small" {
		t.Errorf("chose %q (%s), want the creature the counter kills", chose(t, in, d), d.Reason)
	}
	if got := chose(t, in, decide(t, blindPicks(), in)); got != "big" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
