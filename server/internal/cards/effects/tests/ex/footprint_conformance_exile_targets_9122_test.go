package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9122: the plain exile step refuses a commander its item will exile, whose
// owner chooses after the exile where it goes (CR 903.9a): a chosen target in
// any zone, but a delayed trigger's listed card only on the battlefield, since
// its body skips one that has left.
func TestExileTargetsStepRefusesACommanderItExiles(t *testing.T) {
	delayed := effects.ExileListedCardsBody.Key()
	for name, c := range map[string]struct {
		commander, left bool
		body            string
		refuses         bool
	}{
		"a chosen creature":                    {},
		"a chosen commander":                   {commander: true, refuses: true},
		"a chosen card in a graveyard":         {left: true},
		"a chosen commander in a graveyard":    {commander: true, left: true, refuses: true},
		"a listed creature":                    {body: delayed},
		"a listed commander":                   {body: delayed, commander: true, refuses: true},
		"a listed commander that has now left": {body: delayed, commander: true, left: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			card := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
				Owner: me.ID, Controller: me.ID, IsCommander: c.commander}
			if c.left {
				me.Graveyard.PushTop(card)
			} else {
				g.Battlefield.PushTop(card)
			}
			var decl game.FootprintDeclaration
			ok := false
			g.WithWriteLock(func() {
				item := &game.StackItem{ID: uuid.New(), Kind: game.StackItemTriggered, Controller: me.ID, Body: c.body,
					Targets: []game.TargetRef{{Kind: game.TargetCard, ID: card.InstanceID}}}
				decl, ok = g.FootprintDeclarationForTest(item, game.FootprintStep{Kind: game.FootprintExileTargets})
			})
			if ok == c.refuses {
				t.Fatalf("described %v, want %v", ok, !c.refuses)
			}
			if ok && (!decl.Writes[card.InstanceID] || !decl.Emits[game.EventZoneMove]) {
				t.Errorf("writes %v, emits %v", decl.Writes, decl.Emits)
			}
		})
	}
}
