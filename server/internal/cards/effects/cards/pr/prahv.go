package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prahv — Plane — Ravnica (Planechase Anthology):
//
//	"If you cast a spell this turn, you can't attack with creatures.
//	 If you attacked with creatures this turn, you can't cast spells.
//	 Whenever chaos ensues, you gain life equal to the number of cards in
//	 your hand."
//
// Angelic Arbiter's two clauses turned onto "you", the planar controller
// (CR 901.6): a layer-6 CantAttack on the controller's creatures once they
// have cast a spell (read off the cast tally, so the static declares
// DependsOnSpellsCast), and a cast restriction read off this turn's
// declared attackers (CR 508.1c: restrictions are checked at declaration, so a
// spell cast afterwards removes nothing from combat). Both are the face-up
// plane's own statics, so the plane leaving ends them.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "34a31865-b701-4ce1-8912-29fc41ecdda3",
		Name:         "Prahv",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:               "If you cast a spell this turn, you can't attack with creatures.",
			Layer:               game.Layer6Ability,
			DependsOnSpellsCast: true,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller && g.CastTallyFor(target.Controller).Total > 0
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack
			},
		}},
		CastRestrictions: []game.CastRestriction{{
			Label: "If you attacked with creatures this turn, you can't cast spells.",
			Forbids: func(q game.CastQuery) bool {
				return q.Source.Controller == q.Controller && q.Game.DistinctAttackersThisTurn(q.Controller) > 0
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Prahv — you gain life equal to the number of cards in your hand",
				func(g *game.Game, item *game.StackItem) error {
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || p.Hand == nil {
						return nil
					}
					return effects.GainLife{Amount: len(p.Hand.Cards)}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
