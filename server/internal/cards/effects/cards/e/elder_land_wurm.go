package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elder Land Wurm — Creature — Dragon Wurm {4}{W}{W}{W}, 5/5 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender, trample
//	 When this creature blocks, it loses defender."
//
// Triggers once however many attackers it blocks (CR 509.3a, SelfBlocksOnce). Losing a keyword
// has no duration, so the Wurm stays without defender for as long as it stays this permanent
// (CR 611.2a, 400.7); a Wurm that left and came back is a new object with its defender.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5948381a-419d-4b8b-8ea2-ea623cb0d606",
		Name:            "Elder Land Wurm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, "Elder Land Wurm — it loses defender", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.ScopedEffectFor{
					Target:   item.SourceCardID,
					Mods:     []game.Mod{game.RemoveKeywordsMod("defender")},
					Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
					Label:    "Elder Land Wurm — loses defender",
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
