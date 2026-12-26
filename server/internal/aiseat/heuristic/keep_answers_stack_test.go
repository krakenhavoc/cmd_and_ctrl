package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers_stack_test.go is Config.KeepAnswersThroughStack: a kept
// answer is let go by an opponent's stack item only when the item targets
// its pick (arena seed 1582002, round 3: Utter End at a Thought Vessel
// in response to a third player's Burnished Hart).

func noKeepThroughStack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepAnswersThroughStack = false
	return heuristic.NewWithConfig(c)
}

// withItem is keepTable's window with seat 2's spell on the stack, aimed
// at target ("" for none).
func withItem(in aiseat.Input, target string) aiseat.Input {
	c := spell(cardID(30), 2, "Burnished Hart", "{3}")
	c.TypeLine = "Artifact Creature — Elk"
	it := protocol.StackItemView{ID: "item-" + c.InstanceID, Kind: "spell", Controller: seatID(2).String(), Owner: seatID(2).String(), SourceCardID: c.InstanceID}
	if target != "" {
		c.Name, c.TypeLine = "Tamiyo's Safekeeping", "Instant"
		it.Targets = []protocol.TargetRefView{{Kind: "card", ID: target}}
	}
	in.View.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{c}}
	in.View.StackItems = []protocol.StackItemView{it}
	return in
}

func TestAKeptAnswerWaitsThroughAnUnrelatedStackItem(t *testing.T) {
	rock := artifact(cardID(1), 1, "Mind Stone")
	in, label := keepTable(t, rock, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("empty stack: chose %q, want the answer kept: the test shows nothing", got)
	}
	unrelated := withItem(in, "")
	if got := chose(t, unrelated, decide(t, noKeepThroughStack(), unrelated)); got != label {
		t.Fatalf("switch off: chose %q, want the old %q under any opponent's item", got, label)
	}
	if d := decide(t, heuristic.New(), unrelated); chose(t, unrelated, d) != "Pass priority" {
		t.Errorf("an opponent's creature spell on the stack: chose %q (%q), want the answer kept", chose(t, unrelated, d), d.Reason)
	}
	aimed := withItem(in, rock.InstanceID)
	if got := chose(t, aimed, decide(t, heuristic.New(), aimed)); got != label {
		t.Errorf("an opponent's item aimed at the pick: chose %q, want %q, the answer let go", got, label)
	}
}

func TestKeepAnswersThroughStackIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().KeepAnswersThroughStack || heuristic.BaselineConfig().KeepAnswersThroughStack {
		t.Error("want KeepAnswersThroughStack on by default and off in the baseline")
	}
}
