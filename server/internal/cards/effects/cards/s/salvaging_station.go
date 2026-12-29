package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Salvaging Station — Artifact {6} (Fifth Dawn, #5604):
//
//	"{T}: Return target noncreature artifact card with mana value 1 or less
//	 from your graveyard to the battlefield.
//	 Whenever a creature dies, you may untap this artifact."
//
// Blasting Station's optional untap, over any creature's death.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3501ed98-473c-4a17-8b5f-1e0c00ee75da",
		Name:         "Salvaging Station",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Return target noncreature artifact card with mana value 1 or less from your graveyard to the battlefield.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCardInGraveyard("target noncreature artifact card with mana value 1 or less from your graveyard", effects.YouOwn(), effects.Artifact(), effects.Not(effects.Creature()), effects.ManaValueLE(1)),
			Effect:  effects.SheoldredReanimate,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.Optional(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, died := effects.DiedCreature(ev, g)
				return died
			}, "Salvaging Station — untap", effects.B33UntapSelf), "Salvaging Station — untap it?")),
		},
	})
}
