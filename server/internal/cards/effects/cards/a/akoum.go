package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Akoum — Plane — Zendikar (Planechase Anthology, S82 gap7, #6479):
//
//	"Players may cast enchantment spells as though they had flash.
//	 Whenever chaos ensues, destroy target creature that isn't enchanted."
//
// A plane (ADR 0216 §6). The static is a cast-timing statement about every
// player (CR 702.8, CR 901.7): the cast-timing read now walks the face-up
// planar cards beside the battlefield, so it works from the command zone
// and stops when the plane is planeswalked away from. The chaos ability
// (CR 311.7) is Brainspoil's clause: the target must be a creature with no
// Aura (a Role included) attached, judged as the ability goes on the stack
// and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	flash := effects.CastKindAsThoughFlash(game.PermissionFilter{CardType: "Enchantment"}, "Players may cast enchantment spells as though they had flash.")
	flash.Affects = game.TimingAffectsEachPlayer
	effects.Register(effects.Spec{
		OracleID:     "25650a32-4014-4065-ad01-7357c3ad3995",
		Name:         "Akoum",
		Completeness: effects.CompletenessFull,
		CastTimings:  []game.CastTimingRule{flash},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Akoum — destroy target creature that isn't enchanted", effects.DestroyFirstLegalCardTarget),
				effects.TargetCreature("target creature that isn't enchanted", effects.Not(effects.Enchanted()))),
		},
	})
}
