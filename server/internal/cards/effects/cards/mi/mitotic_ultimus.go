package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mitotic Ultimus — Legendary Creature — Ooze Giant {7}{G}{G}, 8/8 (Year of the
// Duskmourn Aftermath, Arena Alchemy; #6479):
//
//	"This spell costs {X} less to cast, where X is the greatest power among
//	 creatures you control.
//	 Trample
//	 When Mitotic Ultimus dies, conjure two cards named Mitotic Slime onto the
//	 battlefield."
//
// The discount is the spell's own cost modifier (CR 601.2f), priced from the
// greatest power among the caster's creatures as the cast is priced; it takes
// generic mana only. The dies trigger looks back at the Ultimus (CR 603.10a)
// and conjures both Slimes in one entry.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "75f0241c-d838-44c5-8d41-926ea50b7fb9",
		Name:            "Mitotic Ultimus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.GreatestPowerAmongCreaturesYouControl(),
				"This spell costs {X} less to cast, where X is the greatest power among creatures you control."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Mitotic Ultimus — conjure two cards named Mitotic Slime onto the battlefield",
				effects.Do(effects.CheckConjure("Mitotic Ultimus", effects.Conjure{Names: []string{"Mitotic Slime", "Mitotic Slime"}, Zone: game.ZoneBattlefield}))),
		},
	})
}
