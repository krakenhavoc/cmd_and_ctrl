package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battering Ram — Artifact Creature — Construct {2}, 1/1 (Antiquities, S82 OLD
// batch 889, #5640):
//
//	"At the beginning of combat on your turn, this creature gains banding
//	 until end of combat.
//	 Whenever this creature becomes blocked by a Wall, destroy that Wall at
//	 end of combat."
//
// Banding is the engine's (CR 702.22), granted for the combat phase it was
// made in (CR 511.3). The second trigger is Rock Basilisk's pair trigger, kept
// to the pairs where the Ram is the attacker and the blocker is a Wall as it
// stands.
//
// No simplification.
func init() {
	const gainLabel = "Battering Ram — gains banding until end of combat"
	const wallLabel = "Battering Ram — destroy that Wall at end of combat"
	becameBlockedByWall := effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat(wallLabel,
		func(foe game.Card) bool { return foe.HasSubtypeWord("Wall") })
	pair := becameBlockedByWall.AppliesTo
	becameBlockedByWall.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return ev.Target == source.InstanceID && pair(ev, source, lki, g)
	}
	effects.Register(effects.Spec{
		OracleID:     "e7b91fba-8d96-4040-95e8-f0023b65c497",
		Name:         "Battering Ram",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventStepBegan, effects.StepBegan(game.StepBeginCombat, true), gainLabel,
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					d, ok := effects.DurationUntilEndOfCombat(ctx)
					if !ok || ctx.IsNewSourceObject(item.SourceCardID) || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   item.SourceCardID,
						Mods:     []game.Mod{game.AddKeywordsMod(game.KeywordBanding)},
						Duration: d,
						Label:    gainLabel,
					}.Apply(ctx)
				}),
			becameBlockedByWall,
		},
	})
}
