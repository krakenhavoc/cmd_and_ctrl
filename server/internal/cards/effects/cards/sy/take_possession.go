package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Take Possession — Enchantment — Aura {5}{U}{U} (Future Sight, #5594):
//
//	"Split second (As long as this spell is on the stack, players can't cast
//	 spells or activate abilities that aren't mana abilities.)
//	 Enchant permanent
//	 You control enchanted permanent."
//
// Mind Harness's layer 2 control grant over any permanent, not only a creature,
// and the printed split second keyword. The Aura's controller controls the
// enchanted permanent for as long as it stays attached (CR 613.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "112df1e4-01aa-4e01-b56f-b5ae519c87fd",
		Name:            "Take Possession",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordSplitSecond},
		Targets:         effects.EnchantPermanent(),
		Purpose:         game.Purpose{Aura: game.AuraHarm},
		Static:          []game.StaticAbility{effects.ControlAttachedBySource()},
	})
}
