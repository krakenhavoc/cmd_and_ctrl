package decks

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestEdictSacrificeRowsAreClassified holds the registry's reading of
// which untargeted triggered edicts only make players sacrifice (#7915,
// effects.EdictSacrificesRow): the catalog's filed rows carry it, the
// usual edicts are read, and an edict that does something else is not.
func TestEdictSacrificeRowsAreClassified(t *testing.T) {
	want := map[string]bool{
		"Grave Pact":         true,
		"Fleshbag Marauder":  true,
		"Butcher of Malakir": true,
	}
	n, edicts := 0, 0
	for _, spec := range effects.All() {
		key := spec.OracleID
		filed := game.CatalogTriggers(key)
		for i, row := range spec.Triggered {
			if row.Targets != nil || row.TargetsFrom != nil || !row.Purpose.Answers.Has(game.AnswerRemove) || !row.Purpose.Sweep.IsZero() {
				continue
			}
			edicts++
			got := effects.EdictSacrificesRow(row)
			if got {
				n++
			}
			if i < len(filed) && filed[i].Purpose.EdictSacrifices != got {
				t.Errorf("%s: %q filed with EdictSacrifices %v, the registry reads %v", spec.Name, row.Key, filed[i].Purpose.EdictSacrifices, got)
			}
			if w, ok := want[spec.Name]; ok && w != got {
				t.Errorf("%s: %q EdictSacrifices = %v, want %v", spec.Name, row.Key, got, w)
			}
		}
	}
	t.Logf("%d of %d untargeted triggered edict rows read as sacrifice only", n, edicts)
	if n < 20 {
		t.Errorf("only %d edict rows read as sacrifice only, want at least 20: EachPlayerSacrifices or Do has changed shape", n)
	}
}
