package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mycosynthwave — Plane — Secret Lair (Secret Lair planes, S82 gap8 g003,
// #6479):
//
//	"All permanents are artifacts in addition to their other types.
//	 All cards that aren't on the battlefield, spells, and permanents are
//	 colorless.
//	 Players may spend mana as though it were mana of any color.
//	 Whenever chaos ensues, the next spell you cast this turn has affinity for
//	 artifacts."
//
// The first three sentences are Mycosynth Lattice's, word for word, so they are its
// statics (layer 4's artifact type on every permanent; layer 5's colourless on
// every permanent and, through AffectsZones, on every card and spell in the other
// zones; the any-colour spend), read from the face-up plane (CR 901.7, the zone
// layer step and the spend reader both walk it). They end when the plane is
// planeswalked away from. The chaos ability is a next-spell promise (Saheeli,
// the Gifted's shape) for the planar controller, "you", which ends with the turn:
// the next spell they cast this turn costs {1} less for each artifact they control
// as they cast it (CR 702.41a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "422f0c13-6bd5-40d1-af03-00af5c01780e",
		Name:          "Mycosynthwave",
		Completeness:  effects.CompletenessFull,
		AnyColorSpend: effects.PlayersMaySpendManaAsAnyColor(),
		Static: []game.StaticAbility{
			{
				Layer: game.Layer4Type,
				Label: "All permanents are artifacts in addition to their other types.",
				AppliesTo: func(_ *game.Card, _ *game.Game, _ *game.Card) bool {
					return true
				},
				Apply: effects.AddTheArtifactTypeOnce,
			},
			{
				Layer: game.Layer5Color,
				Label: "All permanents are colorless.",
				AppliesTo: func(_ *game.Card, _ *game.Game, _ *game.Card) bool {
					return true
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Colors = nil
				},
			},
			{
				Layer:        game.Layer5Color,
				Label:        "All cards that aren't on the battlefield and spells are colorless.",
				AffectsZones: effects.OffTheBattlefield(),
				AppliesTo: func(_ *game.Card, _ *game.Game, _ *game.Card) bool {
					return true
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Colors = nil
				},
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Mycosynthwave — the next spell you cast this turn has affinity for artifacts",
				effects.Do(effects.GrantNextSpellPromise{From: "Mycosynthwave", Promise: game.NextSpellPromise{
					AffinityFor: "Artifact",
					Text:        "The next spell you cast this turn has affinity for artifacts.",
				}})),
		},
	})
}
