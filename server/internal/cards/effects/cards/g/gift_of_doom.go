package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gift of Doom — Enchantment — Aura {4}{B} (Commander 2019, #5517):
//
//	"Enchant creature
//	 Enchanted creature has deathtouch and indestructible.
//	 Morph—Sacrifice another creature. (You may cast this card face down
//	 as a 2/2 creature for {3}. Turn it face up any time for its morph
//	 cost.)
//	 As this Aura is turned face up, you may attach it to a creature."
//
// Cast normally it is an ordinary Aura granting deathtouch and
// indestructible (layer 6). Cast face down it is a 2/2 creature for {3}
// (CR 702.37c); its morph cost is the S82 sacrifice cost
// (game.FaceDownCast.FaceUpSacrificeAnotherCreature): a creature its
// controller controls other than this one is sacrificed as the special
// action is taken (CR 702.37e, 701.21a). As it turns face up its
// controller may attach it to a creature it could enchant (CR 708.11,
// not targeted); the choice rides the special action, and an effect that
// turns it face up asks. Left unattached, the state-based actions put the
// Aura into its owner's graveyard (CR 704.5m).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "2dd1450e-902e-480a-9c42-1c47549d2eeb",
		Name:             "Gift of Doom",
		Completeness:     effects.CompletenessFull,
		Targets:          effects.EnchantCreature(),
		Purpose:          game.Purpose{Aura: game.AuraBenefit},
		AlternativeCosts: []game.AlternativeCost{effects.AsTurnedFaceUpMayAttach(effects.MorphSacrificeAnother())},
		Static: []game.StaticAbility{
			effects.GrantToAttached("deathtouch"),
			effects.GrantToAttached("indestructible"),
		},
	})
}
