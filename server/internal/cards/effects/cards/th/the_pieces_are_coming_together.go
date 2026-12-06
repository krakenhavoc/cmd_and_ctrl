package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Pieces Are Coming Together — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f221, seam S7-19, #6479):
//
//	"When you set this scheme in motion, draw two cards. Artifact spells you
//	 cast this turn cost {2} less to cast."
//
// The cost reduction is Armor Wars's promise (GrantNextSpellPromise with
// EveryMatchingSpell) over artifact spells for the turn, a CR 601.2f
// reduction of generic mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4cc50de7-be1c-4669-82f1-2de7725cbbeb",
		Name:         "The Pieces Are Coming Together",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("The Pieces Are Coming Together — draw two cards; artifact spells you cast this turn cost {2} less",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.DrawCards{Player: item.Controller, N: 2}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantNextSpellPromise{From: "The Pieces Are Coming Together", Promise: game.NextSpellPromise{
						Filter:             game.PermissionFilter{CardType: "artifact"},
						Reduce:             2,
						EveryMatchingSpell: true,
						Text:               "Artifact spells you cast this turn cost {2} less to cast.",
					}}.Apply(ctx)
				}),
		},
	})
}
