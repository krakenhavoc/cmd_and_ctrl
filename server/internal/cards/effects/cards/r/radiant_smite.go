package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Radiant Smite — Instant {1}{W} (Alchemy: Aetherdrift, S82 GAP7 f096,
// #6479):
//
//	"Destroy target creature with power 4 or greater. If you weren't the
//	 starting player, you gain 4 life.
//	 Cycling {W}
//	 When you cycle Radiant Smite, if you weren't the starting player, you
//	 gain 2 life."
//
// The life gain on the spell is read as it resolves and needs a legal
// target (a spell with no legal target does nothing, CR 608.2b). The cycling
// trigger is Solar Blast's shape (it triggers from the graveyard), with an
// intervening "if" checked as it triggers and as it resolves (CR 603.4).
//
// No simplification.
func init() {
	cycled := effects.InterveningIf(effects.CondNotStartingPlayer{},
		effects.On(game.EventCycle, effects.Self, "Radiant Smite — cycled: if you weren't the starting player, gain 2 life",
			effects.Do(effects.GainLife{Amount: 2})))
	was := cycled.AppliesTo
	cycled.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		if was != nil && !was(ev, source, lki, g) {
			return false
		}
		return !effects.OldF096WasStartingPlayer(g, source.Controller)
	}
	effects.Register(effects.Spec{
		OracleID:     "7c3bf598-070a-4f34-bcfb-7530aa58405a",
		Name:         "Radiant Smite",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature with power 4 or greater", effects.PowerGE(4)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DestroyTheTargetPermanent(item, ctx); err != nil {
				return err
			}
			return effects.OldF096GainLifeIfNotStartingPlayer(ctx, 4)
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{W}")},
		Triggered: []game.TriggeredAbility{effects.InGraveyard(cycled)},
	})
}
