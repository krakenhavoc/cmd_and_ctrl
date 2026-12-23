package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// row_counter_pick_test.go is Config.RowCounterPicksBeneficial (#3615
// judged49): the bot's own activated row whose undeclared clause puts a
// +1/+1 counter on target creature.

func rowCountersAsRemoval() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RowCounterPicksBeneficial = false
	return heuristic.NewWithConfig(c)
}

const shellRow = "Shambling Shell: Sacrifice this creature: Put a +1/+1 counter on target creature."

// counterRowWindow is judged49's window (seed 7590203, round 6): a fresh
// Shambling Shell beside the bot's Kiln Fiend, an opponent's Chief Warg's
// Company 5/3 trample across the table. label is the row's own text.
func counterRowWindow(t *testing.T, label string) (protocol.GameView, []string) {
	t.Helper()
	shell := creature(cardID(1), 0, "Shambling Shell", 3, 1)
	fiend := creature(cardID(2), 0, "Kiln Fiend", 2, 3)
	chief := creature(cardID(3), 1, "Chief Warg's Company", 5, 3)
	shell.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: label, TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Cards: []string{shell.InstanceID, fiend.InstanceID, chief.InstanceID}, Min: 1, Max: 1},
	}}
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(shell, fiend, chief), withTurn(6, 0, "precombat_main"))
	return view, []string{shell.InstanceID, fiend.InstanceID, chief.InstanceID}
}

func TestShamblingShellDoesNotGrowAnOpponentsCreature(t *testing.T) {
	view, ids := counterRowWindow(t, shellRow[len("Shambling Shell: "):])
	onChief := activateMove(t, 0, ids[0], shellRow+" targeting Chief Warg's Company", nil, cardTarget(ids[2]))
	onFiend := activateMove(t, 0, ids[0], shellRow+" targeting Kiln Fiend", nil, cardTarget(ids[1]))
	in := input(0, view, passMove(0), onChief, onFiend)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == shellRow+" targeting Chief Warg's Company" {
		t.Errorf("the heuristic chose %q: it grows an opponent's creature", got)
	}
	if got := chose(t, in, decide(t, rowCountersAsRemoval(), in)); got != shellRow+" targeting Chief Warg's Company" {
		t.Errorf("with RowCounterPicksBeneficial off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A -1/-1 counter row is removal: it still goes on the opponent's
// creature.
func TestShrinkCounterRowStillAimsAtTheOpponent(t *testing.T) {
	const row = "Shambling Shell: Sacrifice this creature: Put a -1/-1 counter on target creature."
	view, ids := counterRowWindow(t, row[len("Shambling Shell: "):])
	onChief := activateMove(t, 0, ids[0], row+" targeting Chief Warg's Company", nil, cardTarget(ids[2]))
	onFiend := activateMove(t, 0, ids[0], row+" targeting Kiln Fiend", nil, cardTarget(ids[1]))
	in := input(0, view, onChief, onFiend)
	a := chose(t, in, decide(t, heuristic.New(), in))
	b := chose(t, in, decide(t, rowCountersAsRemoval(), in))
	if a != b {
		t.Errorf("a -1/-1 counter row changed its pick: %q, off %q", a, b)
	}
}

func TestRowCounterPicksBeneficialDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().RowCounterPicksBeneficial {
		t.Error("DefaultConfig has RowCounterPicksBeneficial off")
	}
	if heuristic.BaselineConfig().RowCounterPicksBeneficial {
		t.Error("BaselineConfig has RowCounterPicksBeneficial on")
	}
}
