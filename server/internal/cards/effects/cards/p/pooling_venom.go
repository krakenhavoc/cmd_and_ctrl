package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pooling Venom — Enchantment — Aura {1}{B} (Future Sight, #5594):
//
//	"Enchant land
//	 Whenever enchanted land becomes tapped, its controller loses 2 life.
//	 {3}{B}: Destroy enchanted land."
//
// Corrupted Roots' trigger (every way the land becomes tapped; the loss is not
// damage) and Quiet Disrepair's destroy of the permanent the Aura is attached
// to. "Enchanted land" is the host as the ability resolves; an Aura that is no
// longer attached destroys nothing. The activated ability is the Aura's, so
// its controller pays, whoever controls the land.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4933c2a9-0ef7-4b59-8c55-faa1cb3abbc2",
		Name:         "Pooling Venom",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Pooling Venom — its controller loses 2 life",
			Effect:    effects.EnchantedPermanentsControllerLosesLife(2),
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{B}: Destroy enchanted land.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{3}{B}"),
			Effect:  effects.DestroyEnchantedPermanent,
		}},
	})
}
