package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCountersIsNotOnTheWire: TargetPurpose.Counters (#7787) is the
// enumerator's own fact. An entry that says nothing else adds no blank
// target entry to the view, and one that also says something else keeps it.
func TestCountersIsNotOnTheWire(t *testing.T) {
	plain := game.Purpose{Answers: game.AnswerRemove}
	plain.Targets = game.ForTargets(game.TargetPurpose{Slot: 0, Counters: true})
	if v := viewOfPurpose(plain); v == nil || v.Targets != nil {
		t.Errorf("a Counters entry alone: view %+v, want no targets", v)
	}
	undeclared := game.Purpose{Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Counters: true})}
	if v := viewOfPurpose(undeclared); v != nil {
		t.Errorf("a row that declares only Counters: view %+v, want none", v)
	}
	paid := game.Purpose{Answers: game.AnswerRemove}
	paid.Targets = game.ForTargets(game.TargetPurpose{Slot: 0, Counters: true, Returns: game.TargetReturn{Treasures: 2}})
	v := viewOfPurpose(paid)
	if v == nil || v.Targets == nil || len(*v.Targets) != 1 || (*v.Targets)[0].Returns == nil {
		t.Errorf("a Counters entry with a return: view %+v, want the return kept", v)
	}
}
