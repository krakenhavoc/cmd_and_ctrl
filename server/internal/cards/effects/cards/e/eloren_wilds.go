package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eloren Wilds — Plane — Shandalar (Planechase Anthology, S82 GAP8 seam
// S8-07, #6479):
//
//	"Whenever a player taps a permanent for mana, that player adds one mana
//	 of any type that permanent produced.
//	 Whenever chaos ensues, target player can't cast spells until a player
//	 planeswalks."
//
// A plane (ADR 0216 §6). The first ability is a triggered mana ability (CR
// 605.1b) working from the command zone (CR 901.7): Mana Flare's shape over
// every permanent, not lands alone, and the mana goes to whoever tapped it.
// The chaos ability targets any player, the planar controller included, and
// gives them Silence's cast ban with the duration "until a player
// planeswalks" (CR 901.11).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23fe1c21-c396-4ebf-a8b0-22d697952b34",
		Name:         "Eloren Wilds",
		Completeness: effects.CompletenessFull,
		ManaTriggers: []game.ManaTrigger{
			effects.WheneverAPlayerTapsAPermanentForMana(
				"Eloren Wilds — add one mana of any type that permanent produced",
				effects.AddsOneManaOfAnyTypeProduced()),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverChaosEnsues("Eloren Wilds — target player can't cast spells until a player planeswalks",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						for _, t := range ctx.LegalTargets() {
							if t.Kind != game.TargetPlayer {
								continue
							}
							return effects.RestrictCasting{
								Player:   t.ID,
								Rule:     game.CastBanRule{Kind: game.CastBanOutright},
								Label:    "Eloren Wilds — can't cast spells until a player planeswalks",
								Duration: effects.DurationUntilAPlayerPlaneswalks(),
							}.Apply(ctx)
						}
						return nil
					}),
				effects.TargetPlayer("target player")),
		},
	})
}
