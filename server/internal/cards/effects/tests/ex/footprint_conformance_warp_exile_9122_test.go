package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_warp_exile_9122_test.go — what warp's exile step says
// and refuses, board by board. Its conformance case is listsWarped in
// footprint_conformance_delayed_test.go.

func TestWarpExileStepDescribesOrRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		shape   func(c *game.Card)
		leaves  bool
		refuses bool
	}{
		"a plain creature":  {shape: func(*game.Card) {}},
		"one that has left": {shape: func(*game.Card) {}, leaves: true},
		"a commander":       {shape: func(c *game.Card) { c.IsCommander = true }, refuses: true},
		// Nothing is exiled, so nothing is asked of its owner.
		"a commander that has left": {shape: func(c *game.Card) { c.IsCommander = true }, leaves: true},
		"a face-down permanent":     {shape: func(c *game.Card) { c.FaceDown = true }, refuses: true},
		"a melded permanent":        {shape: func(c *game.Card) { c.MeldedFrom = make([]game.Card, 2) }, refuses: true},
		"a merged permanent":        {shape: func(c *game.Card) { c.MergedFrom = make([]game.Card, 2) }, refuses: true},
		// Bloodghast's landfall triggers from a graveyard.
		"a card that triggers outside the battlefield": {shape: func(c *game.Card) { c.OracleID = effectstest.OracleByName("Bloodghast") }, refuses: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			id := effectstest.PushBattlefieldCreature(g, me.ID)
			if c.leaves {
				if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, id); err != nil {
					t.Fatal(err)
				}
			}
			var decl game.FootprintDeclaration
			ok := false
			g.WithWriteLock(func() {
				for _, z := range []*game.Zone{g.Battlefield, me.Graveyard} {
					for i := range z.Cards {
						if z.Cards[i].InstanceID == id {
							c.shape(&z.Cards[i])
						}
					}
				}
				item := &game.StackItem{ID: uuid.New(), Kind: game.StackItemTriggered, Controller: me.ID, SourceCardID: id,
					Targets: []game.TargetRef{{Kind: game.TargetCard, ID: id}}}
				decl, ok = g.FootprintDeclarationForTest(item, game.FootprintStep{Kind: game.FootprintWarpExile})
			})
			if ok == c.refuses {
				t.Fatalf("described %v, want %v", ok, !c.refuses)
			}
			if !ok {
				return
			}
			if !decl.Reads[id] || decl.Writes[id] == c.leaves || decl.Emits[game.EventWarpExiled] == c.leaves || decl.Emits[game.EventLTB] == c.leaves {
				t.Errorf("reads %v, writes %v, emits %v", decl.Reads, decl.Writes, decl.Emits)
			}
		})
	}
}
