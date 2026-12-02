package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Slithering Shade — Creature — Shade {B}, 0/1 (Dissension, S82 gap batch
// d075, #5598):
//
//	"Defender (This creature can't attack.)
//	 {B}: This creature gets +1/+1 until end of turn.
//	 Hellbent — This creature can attack as though it didn't have defender as
//	 long as you have no cards in hand."
//
// Nantuko Shade's pump row (SelfPumpRow) and Backstreet Bruiser's conditional
// defender waiver (CR 702.3b): the keyword stays and the waiver is read live at
// declaration from the controller's hand, hellbent's "no cards in hand".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bd50ba7a-e360-4074-99dc-e3d4c6824d77",
		Name:            "Slithering Shade",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Static: []game.StaticAbility{effects.AvB18CanAttackAsThoughNoDefenderWhile(
			"Hellbent — This creature can attack as though it didn't have defender as long as you have no cards in hand.",
			func(g *game.Game, source *game.Card) bool {
				return effects.DisHellbent(g, source.Controller)
			})},
		Activated: []effects.ActivatedAbility{effects.SelfPumpRow("Slithering Shade", "{B}", 1, 1)},
	})
}
