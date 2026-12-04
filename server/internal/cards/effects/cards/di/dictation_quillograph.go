package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const dictationQuillographGrant = "dictation-quillograph/loot-on-damage"

// Dictation Quillograph — Artifact — Contraption (Unstable, S82 GAP7 f145,
// #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 gains "Whenever this creature deals combat damage to a player, you may
//	 draw a card. If you do, discard a card.""
//
// A layer 6 grant of an ordinary triggered ability (ADR 0093), until end
// of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87e1e5a5-6970-4025-a068-2f53b038dec6",
		Name:         "Dictation Quillograph",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: dictationQuillographGrant,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsCombatDamageToAPlayer("Whenever this creature deals combat damage to a player, you may draw a card. If you do, discard a card", effects.S82OldB420MayLoot("Dictation Quillograph")),
			},
			Text: "Whenever this creature deals combat damage to a player, you may draw a card. If you do, discard a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Dictation Quillograph", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.GrantAbilitiesFor{Target: t.ID, Keys: []string{dictationQuillographGrant}, Label: "Dictation Quillograph — loot on combat damage"}.Apply(ctx)
			}), effects.TargetCreature("target creature")),
		},
	})
}
