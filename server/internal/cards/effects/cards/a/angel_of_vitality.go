package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angel of Vitality — Creature — Angel {2}{W}, 2/2 (Foundations, #4465):
//
//	"Flying
//	 If you would gain life, you gain that much life plus 1 instead.
//	 This creature gets +2/+2 as long as you have 25 or more life."
//
// Leyline of Hope's life-gain replacement (CR 614.1a), which reaches
// every gain of yours, lifelink included, and a self pump gated on your
// life total (LifeGatedPump, read live). At a Commander table's 40
// starting life the Angel starts at 4/4.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "635fe908-6f58-4c9e-ac55-0775a7c6f278",
		Name:            "Angel of Vitality",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{
			effects.LifeGainBecomes{
				Amount:       func(n int) int { return n + 1 },
				Modification: game.ModifyAdd(1),
				Scope:        effects.LifeGainByController,
				Label:        "Angel of Vitality: gain that much life plus 1",
			}.Build(),
		},
		Static: []game.StaticAbility{
			effects.LifeGatedPump(effects.SelfWhileYourLifeAtLeast(25), 2, 2),
		},
	})
}
