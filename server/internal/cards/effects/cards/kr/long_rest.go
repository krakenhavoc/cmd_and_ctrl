package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Long Rest — Sorcery {X}{G}{G}{G} (Adventures in the Forgotten Realms):
//
//	"Return X target cards with different mana values from your
//	 graveyard to your hand. If eight or more cards were returned to your
//	 hand this way, your life total becomes equal to your starting life
//	 total. Exile Long Rest."
//
// Exactly X targets (CR 107.3a) with a set rule that no two share a mana
// value (Agadeem's Awakening's EachDifferentManaValue, CR 601.2c, judged
// again at resolution). A card that left the graveyard in response is not
// returned and does not count (CR 608.2b); the count is the cards that
// actually reached the hand. "Becomes equal" is a gain or a loss of the
// difference (CR 119.5), so life-gain and life-loss replacements see it.
// The last sentence exiles the spell itself, so it never reaches the
// graveyard.
//
// No simplification.
func init() {
	targets := effects.TargetCardInGraveyard("X target cards with different mana values from your graveyard", effects.YouOwn()).
		EachDifferent(effects.EachDifferentManaValue())
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:     "fc8df5c8-fda6-454c-a1ac-21c6e3d75b9c",
		Name:         "Long Rest",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      targets,
		OnResolve: effects.ResolveSteps(
			effects.Instruction(longRestReturn),
			effects.Instruction(func(ctx *effects.Context) error {
				return ctx.Game.ExileCardForEffect(ctx.Item.SourceCardID)
			}),
		),
	})
}

func longRestReturn(ctx *effects.Context) error {
	return effects.ReturnToHandThen(ctx.Game, effects.LegalTargetCardIDs(ctx), ctx.ItemTail(longRestReturned))
}

// longRestReturned counts the cards that reached the hand. An on-disk key:
// never renamed, never reused.
var longRestReturned = effects.CardTail("long-rest/returned", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) < 8 {
		return nil
	}
	p := ctx.PlayerByID(ctx.Controller())
	if p == nil {
		return nil
	}
	delta := effects.StartingLifeOfPlayer(ctx.Game, p) - p.Life
	if delta == 0 {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), delta)
})
