package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Archaeologist — Creature — Goblin Artificer {1}{R}, 1/2 (Darksteel, S82 OLD, #5605):
//
//	"{R}, {T}: Flip a coin. If you win the flip, destroy target artifact and
//	 untap this creature. If you lose the flip, sacrifice this creature."
//
// Boompile's keyed coin flip, the activator calling it as the ability resolves. The
// target was chosen on activation; a won flip destroys it if it is still legal (CR
// 608.2b) and untaps the Archaeologist if it is still the same object, a lost flip
// sacrifices it. With the target illegal the whole ability does nothing, flip included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d61dd63-7c39-4d43-ba8e-a4e1b98c2192",
		Name:         "Goblin Archaeologist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}: Flip a coin. If you win the flip, destroy target artifact and untap this creature. If you lose the flip, sacrifice this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Goblin Archaeologist — call the coin flip",
					ThenKey:  goblinArchaeologistFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

// goblinArchaeologistFlipped is the rest of the ability. An on-disk key: never
// renamed, never reused.
var goblinArchaeologistFlipped = effects.CoinFlipThen("coin-flip/s82-old-d064-goblin-archaeologist", func(ctx *effects.Context, r game.CoinFlipped) error {
	if ctx.IsNewSourceObject(ctx.Source()) {
		return nil
	}
	if !effects.WonFirstFlip(r) {
		return effects.SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
	}
	if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
		if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	if effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return ctx.Game.UntapTargetForEffect(ctx.Source())
	}
	return nil
})
