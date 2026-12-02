package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stoic Ephemera — Creature — Spirit {2}{W}, 5/5 (Dissension, S82 gap batch d075,
// #5598):
//
//	"Defender (This creature can't attack.)
//	 Flying
//	 When this creature blocks, sacrifice it at end of combat."
//
// Fog Elemental's delayed sacrifice, scheduled for the beginning of the end of
// combat step (CR 511.2) as the creature is declared as a blocker (the first of
// its blocks, CR 509.3a). It is sacrificed only if it is still the same object.
//
// No simplification.
func init() {
	const label = "Stoic Ephemera — sacrifice it at end of combat"
	effects.Register(effects.Spec{
		OracleID:        "eee83439-2dee-47d7-97f8-d75bef70c40e",
		Name:            "Stoic Ephemera",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, label, effects.SacrificeThisAtEndOfCombat(label)),
		},
	})
}
