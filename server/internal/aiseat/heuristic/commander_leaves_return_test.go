package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_leaves_return_test.go is #8481: an "until it leaves the
// battlefield" exile by an opponent's permanent that isn't a Saga is not a
// return #7784 waits for. Seed 11111000: an opponent's Mirrormade, a copy
// of Grasp of Fate, exiled Aminatou in round 5 and stayed all game.

// leavesReturn is the queued CR 610.3 return: no `at`, no `on`, its source
// the permanent that holds the commander in exile.
func leavesReturn(controller int, label string) protocol.DelayedTriggerView {
	return protocol.DelayedTriggerView{
		ID: cardID(30), Controller: seatID(controller).String(), Source: cardID(31),
		Label: label, Cards: []string{cardID(9)},
	}
}

func leavesSource(controller int, name, typeLine string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(31), Name: name, TypeLine: typeLine,
		Owner: seatID(controller).String(), Controller: seatID(controller).String()}
}

func TestCommanderGoesHomeFromAnOpponentsGraspOfFate(t *testing.T) {
	d := leavesReturn(1, "Grasp of Fate — returns when Grasp of Fate leaves the battlefield")
	grasp := withBattlefield(leavesSource(1, "Mirrormade", "Enchantment"))
	if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(d), grasp); got != "yes" {
		t.Errorf("an opponent's Grasp of Fate holds the commander: chose %q, want yes (home)", got)
	}
	off := heuristic.DefaultConfig()
	off.CommanderSkipsLeavesReturns = false
	if got := owedReturnDecision(t, off, withDelayed(d), grasp); got != "no" {
		t.Errorf("switch off: chose %q, want no (#7784's answer)", got)
	}
}

func TestCommanderWaitsForASagaOrItsOwnPermanentToLeave(t *testing.T) {
	cases := map[string]struct {
		d   protocol.DelayedTriggerView
		src protocol.CardView
	}{
		// Seeds 11110200 and 11111500: Summon: Ixion leaves after its last
		// chapter, and both commanders came back.
		"an opponent's Saga": {
			leavesReturn(1, "Summon: Ixion — the exiled creature returns when the Saga leaves the battlefield"),
			leavesSource(1, "Summon: Ixion", "Enchantment Creature — Saga Unicorn"),
		},
		// The bot can remove its own permanent.
		"its own permanent": {
			leavesReturn(0, "Grasp of Fate — returns when Grasp of Fate leaves the battlefield"),
			leavesSource(0, "Grasp of Fate", "Enchantment"),
		},
	}
	for name, c := range cases {
		if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(c.d), withBattlefield(c.src)); got != "no" {
			t.Errorf("%s: chose %q, want no", name, got)
		}
	}
	// An end-step return from an opponent's source on the battlefield is
	// still owed: it has an `at`.
	end := disorderReturn(1, "Flickerwisp — return the exiled card to the battlefield under its owner's control")
	end.Source = cardID(31)
	end.Cards = []string{cardID(9)}
	if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(end), withBattlefield(leavesSource(1, "Flickerwisp", "Creature — Elemental"))); got != "no" {
		t.Errorf("an end-step return: chose %q, want no", got)
	}
}
