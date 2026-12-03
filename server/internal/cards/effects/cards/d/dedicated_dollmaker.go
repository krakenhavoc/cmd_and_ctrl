package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dedicated Dollmaker — Creature — Dwarf Artificer {1}{W}, 2/2 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f101, #6479):
//
//	"When Dedicated Dollmaker enters, exile up to one other target nonland,
//	 nontoken permanent. Its controller creates a token that's a copy of it,
//	 except it's not legendary and it's an artifact in addition to its other
//	 types.
//	 {1}{W}: Tokens you control gain indestructible until end of turn.
//	 Activate only once."
//
// The permanent's controller is read before it is exiled (the token is
// theirs, not the Dollmaker's), and the copy is made only if the exile landed
// (Fractured Identity's shape). With no target, or one that is illegal as
// the trigger resolves, nothing happens. "Activate only once" is the OnlyOnce
// bit (CR 602.5b).
//
// No simplification.
func init() {
	const label = "Dedicated Dollmaker — exile up to one other target nonland, nontoken permanent; its controller creates a token copy of it, except it's not legendary and it's an artifact in addition"
	effects.Register(effects.Spec{
		OracleID:     "7ffbf523-f63c-49a9-b1d9-f4bf1f06baf3",
		Name:         "Dedicated Dollmaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					controller, ok := effects.ControllerOfTarget(ctx, t.ID)
					if !ok {
						return nil
					}
					return effects.ExileTarget{
						Target:   t.ID,
						ThenTail: effects.WithCarry(ctx.ItemTail(dedicatedDollmakerExiled), t.ID, controller),
					}.Apply(ctx)
				}
				return nil
			}), effects.Another(effects.TargetPermanent("up to one other target nonland, nontoken permanent",
				effects.Nonland(), effects.Not(effects.IsTokenPredicate()))).WithCount(0, 1)),
		},
		Activated: []effects.ActivatedAbility{{
			Label:    "{1}{W}: Tokens you control gain indestructible until end of turn. Activate only once.",
			Purpose:  game.Purpose{Answers: game.AnswerProtect},
			Cost:     effects.ManaCost("{1}{W}"),
			OnlyOnce: true,
			Effect: effects.Do(effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.IsTokenPredicate(), effects.YouControl()),
				Keywords: []string{"indestructible"},
				Label:    "Dedicated Dollmaker — tokens you control gain indestructible until end of turn",
			}),
		}},
	})
}

// dedicatedDollmakerExiled is the clause after the exile: its controller
// creates the token copy, if the exile happened. An on-disk key.
var dedicatedDollmakerExiled = effects.CardTail("dedicated-dollmaker/after-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 1 || len(o.Tail.Carry) < 2 {
		return nil
	}
	copyOf, owner := o.Tail.Carry[0], o.Tail.Carry[1]
	return effects.CreateTokenCopy{
		Controller: owner,
		Copy:       copyOf,
		N:          1,
		Except: func(t *game.Card) {
			t.TypeLine = effects.RemoveLegendaryFromTypeLine(t.TypeLine)
			effects.TokenCopyIsAlsoAnArtifact(t)
		},
	}.Apply(ctx)
})
