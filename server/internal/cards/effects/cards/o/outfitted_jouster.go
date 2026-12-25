package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Outfitted Jouster — Creature — Human Knight {2}{B}{R}, 2/2 (Alchemy):
//
//	"When Outfitted Jouster enters, conjure a card named Steelclaw Lance and
//	 a card named Brawler's Plate onto the battlefield and attach them to
//	 Outfitted Jouster.
//	 If damage would be dealt to Outfitted Jouster while it's equipped,
//	 prevent that damage. When damage is prevented this way, sacrifice an
//	 Equipment attached to Outfitted Jouster."
//
// Both Equipment are real conjured cards that enter attached to the Jouster
// (ConjureSpec.AttachTo). The prevention is a static prevention (CR 615)
// while any Equipment is attached; its additional effect asks the controller
// which attached Equipment to sacrifice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35f74818-86b5-417d-97ae-f5d508ba4c52",
		Name:         "Outfitted Jouster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Outfitted Jouster — conjure a card named Steelclaw Lance and a card named Brawler's Plate onto the battlefield and attach them to it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if _, ok := ctx.SourceRef(); !ok || !effects.OnBattlefield(g, item.SourceCardID) {
						// Gone: they still enter, attached to nothing.
						return jousterConjure(ctx, nil)
					}
					host := game.TargetRef{Kind: game.TargetCard, ID: item.SourceCardID}
					return jousterConjure(ctx, []game.TargetRef{host, host})
				}),
		},
		Replacements: []game.ReplacementEffect{
			effects.PreventDamageDealtTo(effects.PreventionStatic{
				To: effects.ToThisCreature,
				While: func(g *game.Game, src *game.Card) bool {
					return effects.IsEquippedCreature(g, *src)
				},
				Then:        jousterSacrificeBody,
				ThenIsFixed: true,
				Label:       "Outfitted Jouster — prevent damage to it while it's equipped; sacrifice an Equipment attached to it",
			}),
		},
	})
}

var jousterNames = []string{"Steelclaw Lance", "Brawler's Plate"}

var jousterCheck = effects.CheckConjure("Outfitted Jouster", effects.Conjure{Names: jousterNames, Zone: game.ZoneBattlefield})

func jousterConjure(ctx *effects.Context, attach []game.TargetRef) error {
	_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		Names:    jousterCheck.Names,
		Zone:     game.ZoneBattlefield,
		AttachTo: attach,
	})
	return err
}

// jousterSacrificeBody is "When damage is prevented this way, sacrifice an
// Equipment attached to Outfitted Jouster". A registered body.
var jousterSacrificeBody = game.DelayedBody("outfitted-jouster/sacrifice-equipment",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		var equipment []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.HasSubtype("Equipment") && c.IsAttachedTo(item.SourceCardID) && c.Controller == item.Controller {
				equipment = append(equipment, c.InstanceID)
			}
		}
		if len(equipment) == 0 {
			return nil
		}
		return effects.SacrificeChoice{
			Player:     item.Controller,
			Candidates: equipment,
			Question:   "Outfitted Jouster — sacrifice an Equipment attached to it",
		}.Apply(effects.NewContext(g, item))
	})
