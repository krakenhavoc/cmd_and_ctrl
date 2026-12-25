package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// survive_blink_test.go is #8241: Config.BlinkSurvivesTargetsOnly
// (survive_blink.go) and Config.StopActivationLoops (cast_loop.go).

const minerRow = "Pay {E}{E}: Exile this creature, then return it to the battlefield under its owner's control."

// miner is Aethergeode Miner, a 3/1 whose row blinks itself.
func miner() protocol.CardView {
	c := creature(cardID(1), 0, "Aethergeode Miner", 3, 1, answering(minerRow, nil, "survive"))
	c.ManaCost = "{1}{W}"
	c.ActivatedAbilities[0].ManaCost = ""
	c.ActivatedAbilities[0].Purpose.SurviveBlinksSelf = true
	return c
}

// roc is an Aetherstorm Roc, the {E} refund for each blink.
func roc(id string) protocol.CardView {
	c := creature(id, 0, "Aetherstorm Roc", 3, 3)
	c.ManaCost = "{2}{W}{W}"
	c.Abilities = []string{"flying"}
	return c
}

// kozileksReturn is seed 780800's turn 6: an opponent's Kozilek's Return,
// 2 damage to each creature, on the stack over the Miner and two Rocs.
func kozileksReturn(t *testing.T, turn int) aiseat.Input {
	t.Helper()
	kr := sorcery(cardID(9), 1, "Kozilek's Return", "{2}{R}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 2}})
	kr.TypeLine = "Kindred Instant — Eldrazi"
	item := protocol.StackItemView{ID: "item-kr", Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(9)}
	v := respond([]protocol.CardView{miner(), roc(cardID(2)), roc(cardID(3))}, kr, item)
	v.Turn.Seq = turn
	return input(0, v, passMove(0), activate(t, 0, cardID(1), minerRow, nil))
}

// murderedMiner is the Miner under a Murder that targets it.
func murderedMiner(t *testing.T, turn int) aiseat.Input {
	t.Helper()
	murder, item := removal(1, cardID(9), cardID(1))
	v := respond([]protocol.CardView{miner()}, murder, item)
	v.Turn.Seq = turn
	return input(0, v, passMove(0), activate(t, 0, cardID(1), minerRow, nil))
}

func blinkOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.BlinkSurvivesTargetsOnly = false })
}

// The Miner is back before Kozilek's Return resolves and dies to it:
// the blink saves nothing, so the bot passes.
func TestSelfBlinkDoesNotAnswerASweep(t *testing.T) {
	in := kozileksReturn(t, 6)
	if got := chose(t, in, decide(t, blinkOff(), in)); got != minerRow {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under a sweep the heuristic chose %q, want a pass", got)
	}
}

// A blink still answers an item that targets the creature: the Miner
// returns as a new object and the Murder has no target (CR 400.7).
func TestSelfBlinkStillAnswersATargetedRemoval(t *testing.T) {
	in := murderedMiner(t, 6)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != minerRow {
		t.Errorf("under a Murder at the Miner the heuristic chose %q, want the blink", got)
	}
	// And a targeted exile, which indestructible would not answer.
	in.View.Stack.Cards[0].Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != minerRow {
		t.Errorf("under a targeted exile the heuristic chose %q, want the blink", got)
	}
}

// A refunded activation that loops stops at the cap, counted by the
// move's label (card and row), not by the permanent's instance.
func TestActivationLoopStopsAtTheCap(t *testing.T) {
	p := heuristic.New()
	in := murderedMiner(t, 11)
	for i := 1; i <= 25; i++ {
		reblink(t, &in, i)
		if got := chose(t, in, decide(t, p, in)); got != minerRow {
			t.Fatalf("activation %d chose %q, want the blink: below the cap an activation prices as before", i, got)
		}
	}
	reblink(t, &in, 26)
	if got := chose(t, in, decide(t, p, in)); got != "Pass priority" {
		t.Errorf("the 26th activation in one turn chose %q, want the loop stopped", got)
	}
	next := murderedMiner(t, 12)
	if got := chose(t, next, decide(t, p, next)); got != minerRow {
		t.Errorf("a new turn chose %q, want the count reset", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.StopActivationLoops = false })
	in = murderedMiner(t, 13)
	for i := 1; i <= 26; i++ {
		reblink(t, &in, 200+i)
		if got := chose(t, in, decide(t, off, in)); got != minerRow {
			t.Fatalf("with StopActivationLoops off activation %d chose %q: the test shows nothing", i, got)
		}
	}
	b := heuristic.BaselineConfig()
	if b.StopActivationLoops || b.BlinkSurvivesTargetsOnly {
		t.Error("BaselineConfig must activate as before")
	}
}

// reblink makes the Miner in `in` the new object a blink returns (CR
// 400.7): a new instance, which the Murder now targets in the test as
// the stack would in a loop of fresh removal.
func reblink(t *testing.T, in *aiseat.Input, n int) {
	t.Helper()
	id := cardID(100 + n)
	in.View.Battlefield.Cards[0].InstanceID = id
	in.Moves[1] = activate(t, 0, id, minerRow, nil)
	in.View.StackItems[0].Targets[0].ID = id
}
