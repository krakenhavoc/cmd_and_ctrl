package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const guardianOfTheGuildpactOracle = "20822aa7-5f84-442d-add3-b56167e6eb38"

func TestGuardianOfTheGuildpactHasProtectionFromMonocolored(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	guardian := effectstest.B12Push(g, me.ID, "Guardian of the Guildpact", "Creature — Spirit", guardianOfTheGuildpactOracle, 2, 3)
	if !effectstest.HasEffectiveKeyword(t, g, guardian, "protection from monocolored") {
		t.Error("no protection from monocolored")
	}
}
