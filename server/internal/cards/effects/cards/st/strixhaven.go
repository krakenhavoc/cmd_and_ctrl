package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Strixhaven — Plane — Arcavios (March of the Machine Commander, S82 gap7
// f003, #6479):
//
//	"Instant and sorcery spells players cast have demonstrate. (Whenever a
//	 player casts an instant or sorcery spell, they may copy it. If they
//	 do, they choose an opponent to also copy it. Players may choose new
//	 targets for their copies.)
//	 Whenever chaos ensues, return up to one target instant or sorcery
//	 card from a graveyard to its owner's hand."
//
// A plane (ADR 0216 §6): its abilities function only while it is face up
// in the command zone (CR 901.7). The first gives demonstrate to every
// player's instant and sorcery spells (F003PlayersSpellsHaveDemonstrate):
// the caster controls the keyword's trigger (CR 702.144a). A spell that
// prints demonstrate too triggers twice. The chaos ability (CR 311.7)
// targets up to one card in any graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "022e38c3-fcea-428f-a0d0-a6cca057faa3",
		Name:         "Strixhaven",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F003PlayersSpellsHaveDemonstrate("Strixhaven"),
			effects.Targeting(effects.WheneverChaosEnsues("Strixhaven — return up to one target instant or sorcery card from a graveyard to its owner's hand",
				effects.ReturnFirstLegalGraveyardTargetToHand),
				effects.TargetCardInGraveyard("up to one target instant or sorcery card in a graveyard", effects.Or(effects.Instant(), effects.Sorcery())).WithCount(0, 1)),
		},
	})
}
