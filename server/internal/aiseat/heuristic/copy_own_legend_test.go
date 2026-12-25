package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// copy_own_legend_test.go is #8072 (bot87): Electroduplicate now declares
// that it makes a token copy of its pick (TokenCopyTarget), so the held-
// legend rule (#7575, Config.CastCopiesReadLegends) reads it.
//
// The window is seed 8700001's turn 5, the Riku deck's main phase: its only
// creature is its commander, Riku of Two Reflections. Electroduplicate at
// Riku scored +2.65 and was cast over Dualcaster Mage (+2.17), and the
// legend rule took one Riku. The view here carries the declared copy, as
// the catalog now does.
func TestElectroduplicateAtTheHeldCommanderRanksBelowDualcasterMage(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot87-electroduplicate-riku.json.gz")
	value := func(cfg Config, label string) float64 {
		t.Helper()
		for _, c := range NewWithConfig(cfg).Rank(context.Background(), in) {
			if in.Moves[c.Index].Label == label {
				return c.Value
			}
		}
		t.Fatalf("no move %q", label)
		return 0
	}
	const copyRiku = "Cast Electroduplicate targeting Riku of Two Reflections"
	const mage = "Cast Dualcaster Mage"
	if c, m := value(DefaultConfig(), copyRiku), value(DefaultConfig(), mage); c >= m {
		t.Errorf("%s = %.2f, want below %s = %.2f", copyRiku, c, mage, m)
	}
	off := DefaultConfig()
	off.CastCopiesReadLegends = false
	if c, m := value(off, copyRiku), value(off, mage); c < m {
		t.Errorf("with CastCopiesReadLegends off, %s = %.2f is already below %s = %.2f", copyRiku, c, mage, m)
	}
}

func loadTestdataInput(t *testing.T, path string) aiseat.Input {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}
