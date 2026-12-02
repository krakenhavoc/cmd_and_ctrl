package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bringer of the White Dawn — Creature — Bringer {7}{W}{W}, 5/5 (Fifth Dawn,
// #5604):
//
//	"You may pay {W}{U}{B}{R}{G} rather than pay this spell's mana cost.
//	 Trample
//	 At the beginning of your upkeep, you may return target artifact card
//	 from your graveyard to the battlefield."
//
// The alternative cost is the Bringer cycle's. The upkeep trigger is
// optional; its target is an artifact card in your graveyard, returned as
// the trigger resolves if it is still a legal target (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d6ee95a9-e518-49fd-bc11-02453c3220cd",
		Name:             "Bringer of the White Dawn",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.BringerAlternativeCost()},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.AtYourUpkeep("Bringer of the White Dawn — return target artifact card from your graveyard to the battlefield", effects.SheoldredReanimate),
				effects.TargetCardInGraveyard("target artifact card from your graveyard", effects.YouOwn(), effects.Artifact())),
				"Bringer of the White Dawn — return target artifact card from your graveyard to the battlefield?"),
		},
	})
}
