package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drix Interlacer — Artifact {1} (Alchemy: Edge of Eternities; S82 GAP7
// batch f188, #6479):
//
//	"Starting intensity 0
//	 Whenever another artifact you control enters, this artifact
//	 intensifies by 1.
//	 {T}, Sacrifice this artifact: Draw X cards, where X is half this
//	 artifact's intensity, rounded down. Activate only as a sorcery."
//
// Intensity is seam S7-14 (game/intensity.go). The sacrifice is a cost,
// so X is read off the card in the graveyard as the ability resolves: an
// intensity is the card's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "c1d9e7c8-008b-4043-908e-cf64d690628f",
		Name:              "Drix Interlacer",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Triggered: []game.TriggeredAbility{
			effects.WithEntryArtifact(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && c.IsArtifact()
			}, "Drix Interlacer — this artifact intensifies by 1", effects.Do(effects.IntensifySelf{N: 1})), true),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}, Sacrifice this artifact: Draw X cards, where X is half this artifact's intensity, rounded down. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.DrawCards{Player: item.Controller, N: effects.SourceIntensity(ctx) / 2}.Apply(ctx)
			},
		}},
	})
}
