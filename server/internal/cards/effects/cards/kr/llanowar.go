package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Llanowar — Plane — Dominaria (Planechase Anthology, S82 gap7, #6479):
//
//	"All creatures have "{T}: Add {G}{G}."
//	 Whenever chaos ensues, untap all creatures you control."
//
// A plane (ADR 0216 §6). The static is a layer-6 grant of a catalog mana bundle
// to every creature on the battlefield, read from the command zone while the
// plane is face up (CR 901.7); each creature's controller taps it for mana, so
// it obeys summoning sickness (CR 302.6, CR 605.1a). The chaos ability
// (CR 311.7) untaps every creature the planar controller controls.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11b3fcb2-0b66-4d8b-8e66-a21a5da1c1f5",
		Name:         "Llanowar",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			effects.TapForManaGrant(llanowarMana, "{G}{G}", "Add {G}{G}", "{T}: Add {G}{G}."),
		},
		Static: []game.StaticAbility{
			effects.GrantAbilities(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, llanowarMana),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Llanowar — untap all creatures you control",
				func(g *game.Game, item *game.StackItem) error {
					return effects.B16UntapAllYouControlMatching(effects.NewContext(g, item), item.Controller, game.Card.IsCreature)
				}),
		},
	})
}

// llanowarMana is the granted bundle's key. An on-disk key.
const llanowarMana = "llanowar/tap-for-gg"
