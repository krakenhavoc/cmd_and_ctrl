package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// How Is This a Par Three?! — Enchantment {2}{U}{U} (Unfinity, S82 f159,
// #6479):
//
//	"Whenever you cast a spell, you may have target player mill X cards,
//	 where X is the number of words in that spell's name."
//
// The words are those of the name the spell had as it was cast (the
// trigger's last-known object), counted between spaces. The target player is
// chosen as the trigger goes on the stack; the "you may" is asked as it
// resolves.
func init() {
	t := effects.Optional(effects.WheneverYouCast(nil, "How Is This a Par Three?! — target player mills X cards, X the words in that spell's name",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			obj := ctx.Trigger().Object
			if obj == nil {
				return nil
			}
			for _, tg := range ctx.LegalTargets() {
				if tg.Kind == game.TargetPlayer {
					return effects.MillCards{Player: tg.ID, N: effects.NameWordCount(obj.Name)}.Apply(ctx)
				}
			}
			return nil
		}), "How Is This a Par Three?! — have target player mill cards equal to the words in that spell's name?")
	t.Targets = effects.TargetPlayer("target player")
	effects.Register(effects.Spec{
		OracleID:     "98e3fbaa-ee44-43fe-97b5-7bae966d62d3",
		Name:         "How Is This a Par Three?!",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
