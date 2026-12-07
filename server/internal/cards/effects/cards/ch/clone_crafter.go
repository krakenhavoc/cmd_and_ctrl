package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clone Crafter — Creature — Human Wizard {1}{U}, 1/2 (Alchemy: Innistrad;
// S82 GAP8 batch g061, seam S8-34, #6479):
//
//	"When this creature enters, conjure a duplicate of a random creature
//	 card from an opponent's library into your hand. It perpetually gains
//	 prismatic."
//
// "An opponent" is chosen by the controller as the trigger resolves (it is
// not a target); the creature card is picked from that library on the
// keyed random stream and duplicated (S7-13) with prismatic (S8-34).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78d5694e-14ec-4e6b-9519-13ba0ccb853b",
		Name:         "Clone Crafter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Clone Crafter — conjure a duplicate of a random creature card from an opponent's library",
				effects.Do(effects.ConjureRandomFromAnOpponentsLibraryWithPrismatic{
					Question: "Clone Crafter — choose an opponent whose library a random creature card is duplicated from",
					Creature: true,
				})),
		},
	})
}
