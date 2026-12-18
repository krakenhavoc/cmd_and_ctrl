package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// survive_save_test.go is Config.SurviveSavesByThreat (survive_save.go).

func fullSurvive() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SurviveSavesByThreat = false
	return heuristic.NewWithConfig(c)
}

const mondrakRow = "Put an indestructible counter on Mondrak."

// mondrak is Mondrak, Glory Dominus with its survive row; indestructible
// when it already carries the counter.
func mondrak(indestructible bool) protocol.CardView {
	c := creature(cardID(1), 0, "Mondrak, Glory Dominus", 4, 4, answering(mondrakRow, nil, "survive"))
	c.ManaCost = "{2}{W}{W}"
	if indestructible {
		c.Abilities = append(c.Abilities, "flying", "indestructible")
		c.Counters = map[string]int{"indestructible": 1}
	}
	return c
}

// An indestructible counter on a creature already indestructible saves
// nothing (seed 9062: Mondrak's second activation, two Myr and 4 life).
func TestSurviveRowWithTheKeywordAlreadyOnSavesNothing(t *testing.T) {
	murder, item := removal(1, cardID(9), cardID(1))
	in := input(0, respond([]protocol.CardView{mondrak(true)}, murder, item), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, fullSurvive(), in)); got != mondrakRow {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Mondrak is already indestructible, and the heuristic chose %q", got)
	}
}

// Indestructible and regeneration do nothing to an exile sweep.
func TestSurviveRowDoesNotAnswerAnExileSweep(t *testing.T) {
	farewell := sorcery(cardID(9), 1, "Farewell", "{4}{W}{W}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "exile"}})
	item := protocol.StackItemView{ID: "item-farewell", Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(9)}
	in := input(0, respond([]protocol.CardView{troll()}, farewell, item), passMove(0), activate(t, 0, cardID(1), "Regenerate", nil))
	if got := chose(t, in, decide(t, fullSurvive(), in)); got != "Regenerate" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("against an exile sweep the heuristic chose %q, want a pass", got)
	}
}
