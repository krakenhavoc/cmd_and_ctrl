package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarevok, Deadly Usurper — Legendary Creature — Human Knight {3}{B}{B}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Sarevok the Usurper (S7-07):
//
//	"When this creature specializes, seek a creature card and put it into your
//	 graveyard, then conjure two duplicates of it into your graveyard.
//	 At the beginning of combat on your turn, target creature you control gets
//	 +X/+0 until end of turn, where X is the number of creature cards in your
//	 graveyard."
//
// The seek (S7-03) takes the creature card from the library straight into the
// graveyard; the two duplicates (S7-13) are new cards with its printed
// characteristics. X is counted as the pump resolves.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87457642-5036-48c6-9806-68a053cc8e57",
		Name:         "Sarevok, Deadly Usurper",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Sarevok, Deadly Usurper — seek a creature card and put it into your graveyard, then conjure two duplicates of it into your graveyard", effects.SarevokDeadlySeekAndConjure),
			effects.Targeting(
				effects.AtBeginningOfYourCombat("Sarevok, Deadly Usurper — target creature you control gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard", effects.SarevokCombatPump),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
