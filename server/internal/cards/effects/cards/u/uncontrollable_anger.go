package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uncontrollable Anger — Enchantment — Aura {2}{R}{R} (Conspiracy, S82 gap batch
// c015, #5557):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature gets +2/+2 and attacks each combat if able."
//
// Flash rides PrintedKeywords. The pump is the Aura's layer 7c bonus and the
// requirement Bloodshed Fever's (CR 508.1d), both over the attached creature, so
// both end the moment the Aura falls off.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6e3befe3-38c1-42d1-8825-c40eb0c6adec",
		Name:            "Uncontrollable Anger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraHarm, Answers: game.AnswerPump},
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 2),
			effects.AttacksEachCombatWhere(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source.AttachedTo.Kind == game.TargetCard && source.AttachedTo.ID == target.InstanceID
			}),
		},
	})
}
