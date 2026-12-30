package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_plan_stack_test.go is #10269 (seed 15150502, seq 1528–1529) in
// small: two Swamps and four Forests, with Night's Whisper ({1}{B}) and
// a {2}{B}{G} creature in hand. The plan casts the Whisper, then the
// creature from the Swamp and three Forests left. With the Whisper on
// the stack a {B} removal spell is on offer, and only the Swamp left pays it.

const pushLabel = "Cast Sudden Push targeting Grizzly Bears"

func opPushMove(t *testing.T) legal.Move {
	m := castMove(t, 0, cardID(22), pushLabel, cardTarget(cardID(30)))
	m.Cost = &legal.MoveCost{Mana: "{B}"}
	return m
}

// opConfig is DefaultConfig with HoldInstantRemoval off, so the removal
// is not kept for an opponent's turn whatever the stack holds (as in
// own_spell_tax_test.go).
func opConfig() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	return c
}

func opWhisper() protocol.CardView {
	c := spell(cardID(20), 0, "Night's Whisper", "{1}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Draws: 2, ControllerLosesLife: 2}
	return c
}

func opChief() protocol.CardView {
	c := creature(cardID(21), 0, "Golgari Chieftain", 5, 5)
	c.ManaCost = "{2}{B}{G}"
	return c
}

func opPush() protocol.CardView {
	c := spell(cardID(22), 0, "Sudden Push", "{B}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// opBear is the opponent's creature the instant removes.
func opBear(power int) protocol.CardView {
	return creature(cardID(30), 1, "Grizzly Bears", power, power)
}

// opLands are the six sources; with paid set, a Swamp and a Forest paid
// for the Whisper. extra adds untapped Swamps.
func opLands(paid bool, extra int) []protocol.CardView {
	out := []protocol.CardView{
		manaLand(cardID(1), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(2), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	}
	for i := 0; i < 4; i++ {
		out = append(out, planForest(cardID(3+i)))
	}
	for i := 0; i < extra; i++ {
		out = append(out, manaLand(cardID(9+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	if paid {
		out[0].Tapped, out[2].Tapped = true, true
	}
	return out
}

func opPlanWindow(t *testing.T, extra, bear int) aiseat.Input {
	t.Helper()
	v := newView(taxSeats(opWhisper(), opChief(), opPush()),
		withTurn(9, 0, "precombat_main"),
		withBattlefield(append(opLands(false, extra), opBear(bear))...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(20), "Cast Night's Whisper", "{1}{B}"),
		stampedCast(t, cardID(21), "Cast Golgari Chieftain", "{2}{B}{G}"),
		opPushMove(t),
	)
}

func opResponseWindow(t *testing.T, extra, bear int) aiseat.Input {
	t.Helper()
	whisper := opWhisper()
	v := newView(taxSeats(opChief(), opPush()),
		withTurn(9, 0, "precombat_main"),
		withBattlefield(append(opLands(true, extra), opBear(bear))...),
		withStack(whisper),
	)
	v.StackItems = []protocol.StackItemView{{ID: "item-whisper", Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(), SourceCardID: whisper.InstanceID}}
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), opPushMove(t))
}

// planThenRespond plays the plan window and then the response window on
// one policy, as a seat does.
func planThenRespond(t *testing.T, cfg heuristic.Config, extra, bear int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	return planThenRespondTo(t, cfg, extra, bear, bear)
}

// planThenRespondTo is planThenRespond with the opponent's creature
// planBear in the plan window and bear in the response window (one that
// flashed in, say).
func planThenRespondTo(t *testing.T, cfg heuristic.Config, extra, planBear, bear int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	p := heuristic.NewWithConfig(cfg)
	pin := opPlanWindow(t, extra, planBear)
	if d := decide(t, p, pin); chose(t, pin, d) != "Cast Night's Whisper" {
		t.Fatalf("the plan window chose %q (%s), want Night's Whisper first", chose(t, pin, d), d.Reason)
	}
	in := opResponseWindow(t, extra, bear)
	return decide(t, p, in), in
}

// #10269: the removal's {B} is the Swamp the plan kept for the creature, so
// it waits for the Whisper to resolve. With the switch off it is cast.
func TestOwnStackCastWaitsWhileItWouldStrandThePlan(t *testing.T) {
	d, in := planThenRespond(t, opConfig(), 0, 3)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("the bot chose %q (%s), want a pass: the removal spends the Swamp the creature needs", got, d.Reason)
	}
	off := opConfig()
	off.CastWaitsForOwnPlan = false
	if d, in := planThenRespond(t, off, 0, 3); chose(t, in, d) != pushLabel {
		t.Errorf("with the switch off the bot chose %q (%s), want the removal: the test shows no difference", chose(t, in, d), d.Reason)
	}
}

// With a spare Swamp the plan stays payable, and the removal is cast now.
func TestOwnStackCastIsTakenWhenThePlanStaysPayable(t *testing.T) {
	d, in := planThenRespond(t, opConfig(), 1, 3)
	if got := chose(t, in, d); got != pushLabel {
		t.Errorf("the bot chose %q (%s), want the removal: a spare Swamp pays it", got, d.Reason)
	}
}

// Removal at a creature priced above the plan's next member is cast now:
// it is worth more than what it strands. The 3/3 of the plan window is a
// 9/9 by the response.
func TestOwnStackCastAboveTheMemberIsTaken(t *testing.T) {
	d, in := planThenRespondTo(t, opConfig(), 0, 3, 9)
	if got := chose(t, in, d); got != pushLabel {
		t.Errorf("the bot chose %q (%s), want the removal: a 9/9 is worth more than the creature it strands", got, d.Reason)
	}
}
