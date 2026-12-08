package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blighted Nightmare — Enchantment {2}{B} (Alchemy: Lorwyn Eclipsed, S82
// GAP9 h021):
//
//	"When this enchantment enters, creature cards in your graveyard
//	 perpetually get +1/+1.
//	 Blight X, Return this enchantment to its owner's hand: Return target
//	 creature card with mana value X or less from your graveyard to the
//	 battlefield. X can't be greater than the greatest toughness among
//	 creatures you control. Activate only as a sorcery."
//
// S9-12's "Blight X" on an activated ability (game.AbilityCost.BlightX):
// X is announced with the activation (CR 602.2b) before the target, which
// is bounded by it (CR 601.2c via 602.2b); the ceiling is the greatest
// toughness among the activator's creatures, and the X -1/-1 counters go
// on the one creature named for them (CR 701.68a). The +1/+1 is perpetual,
// so it stays with each card wherever it goes.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00f06814-0419-4956-8003-c6a0b58ee330",
		Name:         "Blighted Nightmare",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Blighted Nightmare — creature cards in your graveyard perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					pl := g.PlayerByIDForEffect(ctx.Controller())
					if pl == nil {
						return nil
					}
					var ids []game.Card
					for _, c := range pl.Graveyard.Cards {
						if c.IsCreature() {
							ids = append(ids, c)
						}
					}
					for _, c := range ids {
						if err := effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.ModifyPTMod(1, 1)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "Blight X, Return this enchantment to its owner's hand: Return target creature card with mana value X or less from your graveyard to the battlefield. X can't be greater than the greatest toughness among creatures you control. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.AbilityBlightXCost(), effects.ReturnThis()),
			SorcerySpeed: true,
			Targets: effects.TargetCardInGraveyard("target creature card with mana value X or less from your graveyard",
				effects.Creature(), effects.YouOwn()).WithManaValueAtMostX(),
			Effect: effects.ReturnFirstLegalGraveyardTargetToBattlefield,
		}},
	})
}
