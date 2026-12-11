package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Futurist Spellthief — Creature — Moonfolk Wizard {2}{U}, 3/2 (Alchemy:
// Kamigawa; S82 GAP8 batch g062, seam S8-34, #6479):
//
//	"Flash
//	 When this creature enters, conjure a duplicate of target spell into
//	 your hand. That card perpetually gains prismatic."
//
// The duplicate (S7-13) is built from the spell's card: its printed
// characteristics and perpetual changes, none of its choices on the stack.
// A copy of a spell is not a card and duplicates nothing (CR 707.10, the
// S7-13 rule). Prismatic is S8-34. The spell stays where it is.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2858b91a-f1c4-4730-86d5-334b7dab4978",
		Name:            "Futurist Spellthief",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Futurist Spellthief — conjure a duplicate of target spell into your hand", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						_, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, t.ID)
						return err
					}
					return nil
				}),
				effects.TargetSpell("target spell"),
			),
		},
	})
}
