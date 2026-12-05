package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magmatic Scorchwing — Creature — Dragon {3}{R}{R}, 4/4 (Alchemy: Phyrexia,
// S82 GAP7 f098, #6479):
//
//	"Flying
//	 When Magmatic Scorchwing enters, if there are no nonbasic land cards in
//	 your library, Magmatic Scorchwing deals 3 damage to any target."
//
// An intervening "if" (CR 603.4): read as the creature enters, so no trigger
// goes on the stack and no target is chosen when a nonbasic land card is in the
// library, and read again as the ability resolves. The library is the
// controller's; an empty one has no nonbasic land card. The damage is
// Magmatic Scorchwing's, even if it has left (CR 608.2h).
//
// No simplification.
func init() {
	noNonbasicInLibrary := func(g *game.Game, you uuid.UUID) bool {
		p := g.PlayerByIDForEffect(you)
		if p == nil {
			return false
		}
		for _, c := range p.Library.Cards {
			if c.IsLand() && !c.HasSupertype("Basic") {
				return false
			}
		}
		return true
	}
	effects.Register(effects.Spec{
		OracleID:        "9b2826a1-d701-4e11-ba58-6d79a8312156",
		Name:            "Magmatic Scorchwing",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventETB,
				effects.AllOf(effects.Self, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return noNonbasicInLibrary(g, source.Controller)
				}),
				"Magmatic Scorchwing — if there are no nonbasic land cards in your library, it deals 3 damage to any target",
				func(g *game.Game, item *game.StackItem) error {
					if !noNonbasicInLibrary(g, item.Controller) {
						return nil
					}
					return effects.DamageToFirstTargetStep(3)(item, effects.NewContext(g, item))
				}), effects.TargetAny()),
		},
	})
}
