package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Scholar of Seas — {1}{W}{U}{G} Legendary Creature — Merfolk Advisor 2/2
// (Unknown Event, GAP7 batch f275, #6479):
//
//	"Other Merfolk you control get +1/+1.
//	 When The Scholar of Seas enters the battlefield, choose one of the
//	 following cards at random and create a token that's a copy of it:
//	 • Judge of Currents • Merrow Reejerey • Lord of Atlantis
//	 • Merfolk Sovereign • Sygg, River Guide • Kumena, Tyrant of Orazca"
//
// The lord clause is the tribal anthem. The random choice is one draw from the
// keyed pick stream over the six cards' catalog entries
// (CreateTokenCopyOfRandomOneOf); the token has the chosen card's printed
// values and abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc347aad-d6b2-494c-95b7-90c356692a7a",
		Name:         "The Scholar of Seas",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Merfolk"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Scholar of Seas — choose one of six Merfolk cards at random and create a token that's a copy of it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"b4eafd12-5f3e-43e6-aa0a-6bb5f4f5782b", // Judge of Currents
						"6b7e6ae4-2ee1-44bf-ac93-79fc87494515", // Merrow Reejerey
						"cc7f290f-ca00-4285-9bdb-4b4402444f30", // Lord of Atlantis
						"16aba9af-7a12-4c3d-87eb-06278921cb7c", // Merfolk Sovereign
						"73f6da1e-b8ce-4b5a-9da0-84ca67adaf1c", // Sygg, River Guide
						"e7125493-febc-4e8e-abdc-5fc4f94a281c", // Kumena, Tyrant of Orazca
					})
				}),
		},
	})
}
