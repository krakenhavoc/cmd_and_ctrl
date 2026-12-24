package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_counter_pick_test.go covers #7536's
// Config.BeneficialSkipsHeldCounters (held_counter_pick.go).

const omoKey = "021b91ea-18d8-4b50-97da-dd003380cd68|triggered|0|Omo, Queen of Vesuva — put an everything counter on each of up to one target land and up to one target creature|step0"

// data54's 7585500, turn 10: Omo's land pick offers the Island that
// already has an everything counter first, then an unmarked Forest. The
// second counter on the Island adds nothing, so the Forest takes it; an
// opponent's land still ranks last. Off, the first land offered wins.
func TestASecondEverythingCounterGoesToAnUnmarkedLand(t *testing.T) {
	omo := creature(cardID(1), 0, "Omo, Queen of Vesuva", 1, 5)
	island := land(cardID(2), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine, c.Counters = "Island", "Basic Land — Island", map[string]int{"everything": 5}
	})
	forest := land(cardID(3), 0, func(c *protocol.CardView) { c.Name = "Forest"; c.TypeLine = "Basic Land — Forest" })
	theirs := land(cardID(4), 1, func(c *protocol.CardView) { c.Name = "Plains"; c.TypeLine = "Basic Land — Plains" })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(omo, island, forest, theirs),
		withTurn(10, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: "omo", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "up to one target land",
			Source: omo.InstanceID, SharedTargetKey: omoKey,
			PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 1, Beneficial: true},
		}))
	in := input(0, v,
		choiceMove(t, 0, "omo", "Island", map[string]any{"target": cardTarget(island.InstanceID)}),
		choiceMove(t, 0, "omo", "Forest", map[string]any{"target": cardTarget(forest.InstanceID)}),
		choiceMove(t, 0, "omo", "Plains", map[string]any{"target": cardTarget(theirs.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Forest" {
		t.Errorf("the heuristic chose %q, want the unmarked Forest", got)
	}
	off := picks1Config(func(c *heuristic.Config) { c.BeneficialSkipsHeldCounters = false })
	if got := chose(t, in, decide(t, off, in)); got != "Island" {
		t.Errorf("with BeneficialSkipsHeldCounters off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// With only marked lands of its own, the marked one still beats an
	// opponent's.
	in = input(0, v,
		choiceMove(t, 0, "omo", "Plains", map[string]any{"target": cardTarget(theirs.InstanceID)}),
		choiceMove(t, 0, "omo", "Island", map[string]any{"target": cardTarget(island.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Island" {
		t.Errorf("between its marked Island and an opponent's Plains the heuristic chose %q", got)
	}
}

// A flying counter on a creature that already flies grants nothing
// (ADR 0101), so it goes to the one that does not.
func TestAKeywordCounterPickSkipsACreatureWithTheKeyword(t *testing.T) {
	src := creature(cardID(1), 0, "Counter Source", 1, 1)
	bird := creature(cardID(2), 0, "Bird", 3, 3, func(c *protocol.CardView) { c.Abilities = []string{"Flying"} })
	bear := creature(cardID(3), 0, "Bear", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, bird, bear),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "fly", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature you control",
			Source: src.InstanceID, SharedTargetKey: "x|triggered|0|Counter Source — put a flying counter on target creature you control|step0",
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Beneficial: true},
		}))
	in := input(0, v,
		choiceMove(t, 0, "fly", "Bird", map[string]any{"target": cardTarget(bird.InstanceID)}),
		choiceMove(t, 0, "fly", "Bear", map[string]any{"target": cardTarget(bear.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Bear" {
		t.Errorf("the heuristic chose %q, want the Bear that can't fly yet", got)
	}
}
