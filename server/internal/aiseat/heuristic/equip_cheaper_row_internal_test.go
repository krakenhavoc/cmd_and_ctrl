package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// equip_cheaper_row_internal_test.go covers #8418:
// Config.EquipTakesCheaperRow (equip_cheaper_row.go). Both windows are
// data104's, under Puresteel Paladin's granted Equip {0}.

var cheaperEquipWindows = map[string]string{
	// Seed 10410500, round 14: boros-voltron, precombat main.
	"testdata/data104-kaldra-equip-seven.json.gz": "Kaldra Compleat: Equip {7} targeting Aurelia, the Law Above",
	// Seed 10410303, round 5: mkc-deep-clue-sea, precombat main.
	"testdata/data104-skullclamp-equip-one.json.gz": "Skullclamp: Equip {1} targeting Ainok Survivalist",
}

// TestEquipTakesTheCheaperRow: on, the bot never pays an equip's own
// cost while the free row onto the same host is on offer; off, it takes
// the costly row it took in the game.
func TestEquipTakesTheCheaperRow(t *testing.T) {
	off := DefaultConfig()
	off.EquipTakesCheaperRow = false
	for path, logged := range cheaperEquipWindows {
		in := loadTestdataInput(t, path)
		if got := decideLabel(t, off, in); got != logged {
			t.Errorf("%s, switch off: chose %q, want %q as logged", path, got, logged)
		}
		got := decideLabel(t, DefaultConfig(), in)
		if got == logged || (strings.Contains(got, ": Equip {") && !strings.Contains(got, ": Equip {0} ")) {
			t.Errorf("%s: chose %q, a costly row with Equip {0} on offer", path, got)
		}
	}
}

// TestEquipKeepsItsOnlyRow is the guard: with the granted rows gone, the
// card's own equip onto the same host is priced as it was.
func TestEquipKeepsItsOnlyRow(t *testing.T) {
	for path, logged := range cheaperEquipWindows {
		in := loadTestdataInput(t, path)
		in = withoutGrantedEquipMoves(in)
		off := DefaultConfig()
		off.EquipTakesCheaperRow = false
		want := rankedValue(t, off, in, logged)
		if got := rankedValue(t, DefaultConfig(), in, logged); got != want {
			t.Errorf("%s: %q priced %+.2f, want %+.2f with no cheaper row", path, logged, got, want)
		}
	}
}

func withoutGrantedEquipMoves(in aiseat.Input) aiseat.Input {
	keep := make([]legal.Move, 0, len(in.Moves))
	for _, m := range in.Moves {
		if m.Kind == legal.KindActivate && strings.Contains(m.Label, ": Equip {0} targeting ") {
			continue
		}
		keep = append(keep, m)
	}
	in.Moves = keep
	return in
}

func rankedValue(t *testing.T, cfg Config, in aiseat.Input, label string) float64 {
	t.Helper()
	for _, c := range NewWithConfig(cfg).Rank(t.Context(), in) {
		if in.Moves[c.Index].Label == label {
			return c.Value
		}
	}
	t.Fatalf("%q is not ranked", label)
	return 0
}

func TestEquipTakesCheaperRowIsOnOnlyInDefaultConfig(t *testing.T) {
	if !DefaultConfig().EquipTakesCheaperRow {
		t.Error("DefaultConfig: EquipTakesCheaperRow is off")
	}
	if BaselineConfig().EquipTakesCheaperRow {
		t.Error("BaselineConfig: EquipTakesCheaperRow is on")
	}
}
