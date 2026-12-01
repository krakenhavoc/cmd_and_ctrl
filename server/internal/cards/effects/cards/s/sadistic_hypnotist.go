package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sadistic Hypnotist — Creature — Human Minion {3}{B}{B}, 2/2 (Duel Decks:
// Jace vs. Chandra, S82 OLD gap batch c017, #5567):
//
//	"Sacrifice a creature: Target player discards two cards. Activate only
//	 as a sorcery."
//
// Mind Slash's cost and timing (CR 602.5d) with Thunderscape Battlemage's
// discard: the targeted player chooses the two cards (CR 701.9a). The
// creature sacrificed may be the Hypnotist itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "937de7f3-7f7f-4fd4-8531-0b90a11815c8",
		Name:         "Sadistic Hypnotist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "Sacrifice a creature: Target player discards two cards. Activate only as a sorcery.",
			Cost:         effects.SacrificeACreature(),
			SorcerySpeed: true,
			Targets:      effects.TargetPlayer("target player"),
			Effect:       effects.TargetPlayerDiscards(2),
		}},
	})
}
