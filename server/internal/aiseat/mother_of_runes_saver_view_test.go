package aiseat_test

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mother_of_runes_saver_view_test.go — #7538, whole-engine: the real
// catalog Mother of Runes shows the bot the {T} row and the declared
// purpose heuristic.tapSaver reads (attack_keeps_savers.go), so the seat
// keeps her home without knowing her name.
func TestMotherOfRunesViewDeclaresATapSave(t *testing.T) {
	g, me, _, mother, _, _ := murderTable(t, 7538)
	v := protocol.ViewOfGameFor(g, me.ID.String())
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.InstanceID != mother.String() {
			continue
		}
		for _, ab := range c.ActivatedAbilities {
			if !ab.TapCost || ab.SacrificeSelf || ab.Purpose == nil {
				continue
			}
			if !ab.Purpose.Declares("protect") {
				t.Errorf("Mother of Runes' {T} row declares no protect answer: %+v", ab.Purpose.Answers)
			}
			if ab.Purpose.Targets == nil || len(*ab.Purpose.Targets) == 0 {
				t.Fatal("Mother of Runes' {T} row declares no target entry")
			}
			e := (*ab.Purpose.Targets)[0]
			if e.UntilEndOfTurn != "benefit" || e.Pump == nil || !slices.Contains(e.Pump.Keywords, "protection") {
				t.Errorf("Mother of Runes' target entry is %+v, want a protection benefit until end of turn", e)
			}
			return
		}
		t.Fatal("Mother of Runes shows no {T} row with a purpose")
	}
	t.Fatal("Mother of Runes is not in the bot's view")
}
