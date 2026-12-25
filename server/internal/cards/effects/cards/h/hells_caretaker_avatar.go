package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hell's Caretaker Avatar — Vanguard (MTGO Vanguard, hand -1, life -4):
//
//	"{3}, Sacrifice a creature: Return target creature card from your
//	 graveyard to the battlefield."
//
// An activated ability of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232), any time its owner has priority. The
// sacrifice is a creature the activator controls (CR 701.21a); the target
// is chosen before the cost is paid (CR 602.2b), so the sacrificed
// creature cannot be the one returned. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b035589-31eb-49a8-9677-692547091ba7",
		Name:         "Hell's Caretaker Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, Sacrifice a creature: Return target creature card from your graveyard to the battlefield.",
			Purpose: effects.ForTargets(effects.Reanimates(0)), // #7625
			Zones:   effects.VanguardZone,
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.SacrificeACreature()),
			Targets: effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			Effect:  effects.ReturnFirstLegalGraveyardTargetToBattlefield,
		}},
	})
}
