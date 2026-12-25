package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Propagator Primordium — Creature — Fungus {1}{G}, 3/3 (Alchemy):
//
//	"When Propagator Primordium enters, conjure two cards named
//	 Propagator Primordium into your graveyard.
//	 At the beginning of your upkeep, put a spore counter on Propagator
//	 Primordium.
//	 Remove three spore counters from Propagator Primordium: Return
//	 target Fungus creature card from your graveyard to the battlefield."
//
// Two real copies are conjured into the graveyard (a conjure into a
// graveyard is a zone move from no zone). The spore counters are Spore
// Flower's, and the return is Strands of Night's body with a Fungus target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba399fe7-3597-49e2-a291-6051e52d27aa",
		Name:         "Propagator Primordium",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Propagator Primordium — conjure two cards named Propagator Primordium into your graveyard",
				effects.Do(effects.CheckConjure("Propagator Primordium",
					effects.Conjure{Names: []string{"Propagator Primordium", "Propagator Primordium"}, Zone: game.ZoneGraveyard}))),
			effects.S82OldB853SporeUpkeep("Propagator Primordium"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove three spore counters from Propagator Primordium: Return target Fungus creature card from your graveyard to the battlefield.",
			Purpose: effects.ForTargets(effects.Reanimates(0)), // #7625
			Cost:    effects.S82OldB853SporeCost(),
			Targets: effects.TargetCardInGraveyard("target Fungus creature card from your graveyard",
				effects.Creature(), effects.HasSubtype("Fungus"), effects.YouOwn()),
			Effect: effects.OldB775ReturnTargetCreatureCardToBattlefield,
		}},
	})
}
