package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_rider_test.go — #8157: a "when that mana is spent"
// trigger whose effect is a Do of footprinted steps declares a footprint
// (game.ManaSpendTrigger.Footprint, game/mana_spend_rider_footprint.go).
// This is the declarations' conformance test, the spend-rider half of
// footprint_conformance_test.go: each registered trigger's real item, as
// the engine makes it at the spend, is resolved on a board, and the test
// fails on anything it changes or emits outside the declaration.

func TestPathOfAncestrysRiderDeclaresAScry(t *testing.T) {
	r, ok := game.ManaSpendTriggerFor("Path of Ancestry")
	if !ok {
		t.Fatal("Path of Ancestry's rider is not registered")
	}
	if len(r.Footprint) != 1 || r.Footprint[0].Kind != game.FootprintScry || r.Footprint[0].N != 1 {
		t.Errorf("footprint %+v, want one scry 1", r.Footprint)
	}
}

func TestManaSpendRiderFootprintsDoOnlyWhatTheyDeclare(t *testing.T) {
	keys := game.ManaSpendFootprintTriggers()
	if len(keys) == 0 {
		t.Fatal("no spend rider declares a footprint: the probe reads the wrong registry")
	}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			for i := 0; i < 4; i++ {
				effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
			}
			// The permanent that made the mana, and the creature spell it
			// paid for, in its controller's hand.
			source := effectstest.PushBattlefieldCreature(g, me.ID)
			spell := uuid.New()
			g.WithWriteLock(func() {
				me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Paid Vampire", TypeLine: "Creature — Vampire",
					Owner: me.ID, Controller: me.ID})
			})
			r, _ := game.ManaSpendTriggerFor(key)
			item := game.ManaRiderItemForTest(source, me.ID, key, spell)
			// A declaration the check itself refuses is never read: the
			// batch it joins asks, as it did before (Barracks of the
			// Thousand's Gnome Soldier counts the board). Path's is read.
			refused := false
			g.WithWriteLock(func() {
				_, ok := footprintDeclarationOfSteps(g, item, r.Footprint)
				refused = !ok
			})
			if refused {
				if key == "Path of Ancestry" {
					t.Fatal("the check refuses Path of Ancestry's scry")
				}
				t.Logf("the check refuses %s's footprint on this board; its batches still ask", key)
				return
			}
			resolveWithinDeclaration(t, g, item, r.Footprint)
		})
	}
}
