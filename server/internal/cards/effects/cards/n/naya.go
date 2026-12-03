package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Naya — Plane — Alara (Planechase Anthology, S82 gap7, #6479):
//
//	"You may play any number of lands on each of your turns.
//	 Whenever chaos ensues, target red, green, or white creature you control gets
//	 +1/+1 until end of turn for each land you control."
//
// A plane (ADR 0216 §6). The static is Fastbond's unlimited land plays
// (game.UnlimitedLandPlays), the planar controller's own (CR 901.6); the land
// plays now read the face-up planar cards (CR 901.7). The chaos ability
// (CR 311.7) counts the lands the planar controller controls as it resolves and
// pumps the target by that much until end of turn, judged again then (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "5ed6be01-af06-4f3d-8b43-ef8993c52c97",
		Name:                "Naya",
		Completeness:        effects.CompletenessFull,
		AdditionalLandPlays: game.UnlimitedLandPlays,
		Purpose:             game.Purpose{ExtraLandDrops: game.UnlimitedLandPlays},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Naya — target red, green, or white creature you control gets +1/+1 until end of turn for each land you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					n := len(g.LandsControlledForEffect(item.Controller))
					return effects.BoostUntilEOT{Target: id, Power: n, Toughness: n, Label: "Naya — +1/+1 for each land you control"}.Apply(ctx)
				}),
				effects.TargetCreature("target red, green, or white creature you control", effects.YouControl(), effects.Or(effects.OfColor("R"), effects.OfColor("G"), effects.OfColor("W")))),
		},
	})
}
