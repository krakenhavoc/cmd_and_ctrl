package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sproutwatch Dryad — Creature — Dryad {1}{G}{G}, 3/3 (Alchemy: Murders at
// Karlov Manor, S82 GAP7 f098, #6479):
//
//	"At the beginning of each combat, Sproutwatch Dryad gains flying until end
//	 of turn if a creature you control or a card in your hand has flying. The
//	 same is true for first strike, double strike, deathtouch, haste, hexproof,
//	 indestructible, lifelink, menace, reach, trample, and vigilance."
//
// One trigger on each combat (any player's), one condition per keyword in the
// printed order, each judged by the layered keywords of the creatures its
// controller controls (Sproutwatch Dryad itself included, as printed) and by
// the printed keywords of the cards in its controller's hand. The keywords
// found are granted together as the ability resolves (CR 611.2c: the set is
// locked then), until end of turn.
//
// No simplification.
func init() {
	keywords := []string{"flying", "first strike", "double strike", "deathtouch", "haste", "hexproof",
		"indestructible", "lifelink", "menace", "reach", "trample", "vigilance"}
	effects.Register(effects.Spec{
		OracleID:     "858be62a-0fb0-48ba-ae95-3c583771fed3",
		Name:         "Sproutwatch Dryad",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfEachCombat("Sproutwatch Dryad — gains flying until end of turn if a creature you control or a card in your hand has flying; the same for first strike, double strike, deathtouch, haste, hexproof, indestructible, lifelink, menace, reach, trample, and vigilance",
				func(g *game.Game, item *game.StackItem) error {
					var found []string
					for _, kw := range keywords {
						if sproutwatchHas(g, item.Controller, kw) {
							found = append(found, kw)
						}
					}
					if len(found) == 0 || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: found,
						Label: "Sproutwatch Dryad — gains keywords until end of turn"}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// sproutwatchHas is "a creature you control or a card in your hand has <kw>".
func sproutwatchHas(g *game.Game, you uuid.UUID, kw string) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsCreature() && game.HasKeyword(&c, kw) {
			return true
		}
	}
	if p := g.PlayerByIDForEffect(you); p != nil {
		for i := range p.Hand.Cards {
			if game.HasKeyword(&p.Hand.Cards[i], kw) {
				return true
			}
		}
	}
	return false
}
