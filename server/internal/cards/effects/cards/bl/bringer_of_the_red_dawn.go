package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bringer of the Red Dawn — Creature — Bringer {7}{R}{R}, 5/5 (Fifth Dawn,
// #5604):
//
//	"You may pay {W}{U}{B}{R}{G} rather than pay this spell's mana cost.
//	 Trample
//	 At the beginning of your upkeep, you may untap target creature and gain
//	 control of it until end of turn. That creature gains haste until end of
//	 turn."
//
// The alternative cost is the Bringer cycle's. The upkeep trigger is
// optional and targets any creature; the theft, the untap and the haste are
// Act of Treason's body (OldB208ThreatenTarget), locked as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "2ac11645-1290-4026-af19-e47e59c277b2",
		Name:             "Bringer of the Red Dawn",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.BringerAlternativeCost()},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.AtYourUpkeep("Bringer of the Red Dawn — untap target creature and gain control of it until end of turn; it gains haste",
					effects.OldB208ThreatenTarget("Bringer of the Red Dawn")),
				effects.TargetCreature("target creature")),
				"Bringer of the Red Dawn — untap target creature and gain control of it until end of turn?"),
		},
	})
}
