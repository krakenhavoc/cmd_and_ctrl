package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stalwart Realmwarden — Creature — Human Soldier {1}{W}{W}, 2/2 (Alchemy:
// Outlaws of Thunder Junction, S82 GAP7 f099, #6479):
//
//	"First strike, lifelink
//	 When Stalwart Realmwarden enters, the next noncreature spell target
//	 opponent casts costs {2} more to cast."
//
// The opponent is chosen as the trigger goes on the stack (CR 603.3d). The tax
// is a one-use promise held by that opponent (game.NextSpellPromise, #1852):
// priced as an ordinary CR 601.2f increase on the next noncreature spell they
// cast, spent by that cast, and with no stated end, so it waits across turns
// until they cast one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4dd704bc-861a-420f-8016-c73e9bbcbb04",
		Name:            "Stalwart Realmwarden",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Stalwart Realmwarden — the next noncreature spell target opponent casts costs {2} more to cast",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					victim := uuid.Nil
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							victim = t.ID
						}
					}
					if victim == uuid.Nil {
						return nil
					}
					return effects.GrantNextSpellPromise{Player: victim, From: "Stalwart Realmwarden", NoExpiry: true,
						Promise: game.NextSpellPromise{
							Filter:   game.PermissionFilter{NoncreatureOnly: true},
							Increase: 2,
							Text:     "The next noncreature spell you cast costs {2} more to cast.",
						}}.Apply(ctx)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
