package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Servitude — Instant {2}{B} (Alchemy: Kamigawa; S82 GAP8 batch g062,
// seam S8-34, #6479):
//
//	"Target player sacrifices a nontoken creature of their choice. When
//	 they do, you may discard a card. If you do, conjure a duplicate of the
//	 sacrificed creature into your hand. It perpetually gains prismatic."
//
// The sacrifice is the keyed one-seat run; once a creature really went,
// "when they do" is a CR 603.12 reflexive trigger carrying it. As that
// trigger resolves, its controller may discard a card (a keyed "up to one"
// discard); a discard conjures a duplicate (S7-13) of the sacrificed card
// with prismatic (S8-34). No sacrifice, no trigger.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8949341-7a8e-402c-a05e-cf26c270cf36",
		Name:         "Soul Servitude",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				return ctx.SacrificeThen(t.ID,
					effects.SacrificeSpec("a nontoken creature", effects.Creature(), effects.Not(effects.IsTokenPredicate())),
					"Soul Servitude — sacrifice a nontoken creature", 1, soulServitudeWhenTheyDo)
			}
			return nil
		},
	})
}

// soulServitudeWhenTheyDo is "When they do, …": the reflexive trigger,
// queued only for a creature that was sacrificed. An on-disk key.
var soulServitudeWhenTheyDo = effects.RunThen("s82-gap8-g062/soul-servitude-when-they-do", func(ctx *effects.Context, r game.RunDone) error {
	cards := r.Sacrifices().Cards()
	if len(cards) == 0 {
		return nil
	}
	return effects.ReflexiveTrigger{
		Label: "Soul Servitude — you may discard a card to conjure a duplicate of the sacrificed creature",
		Cards: cards[:1],
		Body:  soulServitudeBody,
	}.Apply(ctx)
})

// soulServitudeBody is the reflexive trigger: "you may discard a card".
var soulServitudeBody = game.ReflexiveBody("s82-gap8-g062/soul-servitude-discard", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	sacrificed := ctx.PayloadCards()
	if len(sacrificed) == 0 {
		return nil
	}
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: ctx.Controller(), Source: ctx.Source(), N: 1, UpTo: true,
		Question: "Soul Servitude — you may discard a card. If you do, conjure a duplicate of the sacrificed creature into your hand",
		Asked:    game.NewAskedItem(item),
	}, soulServitudeIfYouDo, []uuid.UUID{sacrificed[0]})
}), nil)

// soulServitudeIfYouDo is "If you do, conjure a duplicate of the sacrificed
// creature into your hand. It perpetually gains prismatic." An on-disk key.
var soulServitudeIfYouDo = game.RegisterDiscardThen("choose-cards/s82-gap8-g062-soul-servitude-if-you-do", func(g *game.Game, r game.DiscardsDone) error {
	if r.Discarded.Count() == 0 || r.Item == nil || len(r.Carry) == 0 {
		return nil
	}
	ctx := effects.NewContext(g, r.Item)
	_, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, r.Carry[0])
	return err
})
