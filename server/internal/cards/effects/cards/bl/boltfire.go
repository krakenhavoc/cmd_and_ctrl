package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boltfire — Sorcery {R} (Mystery Booster 2 playtest, #5465):
//
//	"Boltfire deals 2 damage to any target.
//	 Flashforward {4}{R} (You may cast this card from exile for its
//	 flashforward cost. Then put it on the bottom of your library.)"
//
// Flashforward is flashback's shape with exile as the zone: the card's own
// text lets its owner cast it from exile, however it got there and only while
// it is face up (CastsItselfFromExile, ADR 0066 amendment 2026-12-02), and
// only for the flashforward cost (a zone-bound alternative cost). "Then put
// it on the bottom of your library" is Quintorius, Loremaster's exit: the
// card goes to the bottom of its owner's library instead of the graveyard,
// whether it resolves or is countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:             "c17c0a21-ee10-4303-9c7f-24ba3e832a32",
		Name:                 "Boltfire",
		Completeness:         effects.CompletenessFull,
		Targets:              effects.TargetAny(),
		Purpose:              effects.ForTargets(effects.DamageToTarget(0, 2)),
		OnResolve:            effects.DamageToFirstTargetStep(2),
		CastableZones:        []game.ZoneKind{game.ZoneExile},
		CastsItselfFromExile: true,
		AlternativeCosts: []game.AlternativeCost{{
			Key:                      "flashforward",
			Label:                    "Flashforward {4}{R}",
			ManaCost:                 "{4}{R}",
			FromZone:                 game.ZoneExile,
			BottomInsteadOfGraveyard: true,
		}},
	})
}
