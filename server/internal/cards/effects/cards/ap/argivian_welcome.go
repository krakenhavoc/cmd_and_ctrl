package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Argivian Welcome — Instant {W}{U} (Alchemy: The Brothers' War, S82 GAP7
// f118, #6479):
//
//	"Destroy up to one target creature with power 4 or greater.
//	 Choose a nonland card in your hand. It perpetually gains flash."
//
// The pick is a choice, not a target, made as the spell resolves and kept
// hidden; it happens whether or not a creature was destroyed. The flash is the
// card's own (Card.PerpetualKeywords): it stays in every zone.
//
// No simplification.
var argivianWelcomePick = effects.Gap7ChooseInHand("choose-cards/gap7-f118-argivian-welcome-flash",
	"Argivian Welcome — choose a nonland card in your hand; it perpetually gains flash",
	func(c game.Card) bool { return !c.IsLand() },
	effects.Gap7PerpetualKeyword("flash"))

func init() {
	effects.Register(effects.Spec{
		OracleID:     "eee0e016-8529-45b3-ab3d-0651ce08b6bd",
		Name:         "Argivian Welcome",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("up to one target creature with power 4 or greater", effects.PowerGE(4)).WithCount(0, 1),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if t, ok := effects.FirstLegalTarget(ctx); ok && t.Kind == game.TargetCard {
				if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
					return err
				}
			}
			return argivianWelcomePick(ctx.Game, item)
		},
	})
}
