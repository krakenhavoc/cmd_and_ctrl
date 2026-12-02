package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skulking Knight — Creature — Zombie Knight {2}{B}, 3/3 (Time Spiral, #5596):
//
//	"Flanking
//	 When this creature becomes the target of a spell or ability, sacrifice it."
//
// Flanking is the engine keyword (CR 702.25). The second ability is Skulking
// Ghost's: a watch on EventBecomesTarget narrowed to the Knight itself, open to
// a spell or ability of any controller, its own included. It triggers as the
// targets are chosen, so the Knight is sacrificed before the spell or ability
// that targeted it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "11e4c731-4212-4aad-891f-fe066ed0436f",
		Name:            "Skulking Knight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordFlanking},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, effects.Self, "Skulking Knight — sacrifice it", effects.SacrificeThisIfStillOnBattlefield),
		},
	})
}
