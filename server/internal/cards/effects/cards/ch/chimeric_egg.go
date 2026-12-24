package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chimeric Egg — Artifact {3} (Darksteel, S82 OLD, #5605):
//
//	"Whenever an opponent casts a nonartifact spell, put a charge counter on this
//	 artifact.
//	 Remove three charge counters from this artifact: This artifact becomes a 6/6
//	 Construct artifact creature with trample until end of turn."
//
// Citanul Druid's opponent-cast trigger over nonartifact spells, and Xanthic
// Statue's animation (Creature type and Construct subtype, trample, base 6/6; it
// stays an artifact). The three counters are paid as the ability is activated
// (CR 602.2b), so a response cannot spend them twice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3fd23519-ef40-4c84-9407-2626d0c0d792",
		Name:         "Chimeric Egg",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnOpponentCast(effects.Not(effects.Artifact())), "Chimeric Egg — put a charge counter on this artifact",
				effects.Do(effects.CounterOnThis{Kind: "charge", N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove three charge counters from this artifact: This artifact becomes a 6/6 Construct artifact creature with trample until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.RemoveCountersFromThis("charge", 3),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ScopedEffectFor{
					Target: item.SourceCardID,
					Mods: append([]game.Mod{
						game.AddTypesMod("Artifact", "Creature"),
						game.AddSubtypesMod(ctx.TextSubtypes("Construct")...),
						game.AddKeywordsMod("trample"),
					}, game.SetBasePTMods(6, 6)...),
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    "Chimeric Egg — a 6/6 Construct artifact creature with trample until end of turn",
				}.Apply(ctx)
			},
		}},
	})
}
