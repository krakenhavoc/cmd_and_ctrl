package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paliano Vanguard — Creature — Human Soldier {1}{W}, 2/2 (Conspiracy:
// Take the Crown, #5540):
//
//	"Draft this card face up.
//	 As you draft a creature card, you may reveal it, note its creature
//	 types, then turn this card face down.
//	 Other creatures you control of a type you noted for cards named
//	 Paliano Vanguard get +1/+1."
//
// The draft-time lines are C2's draft's (internal/draft, #6102, CR
// 905.2c), which notes the creature card's types. The anthem is a layer
// 7c static over the controller's other creatures with any noted type,
// read from their effective types. Outside a draft no type was noted and
// it pumps nothing (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6dd3be81-b6dc-42ee-9e0a-2e39e3f4e793",
		Name:         "Paliano Vanguard",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.B16Anthem(effects.OtherCreaturesYouControlOfANotedType("Paliano Vanguard"), 1, 1)},
	})
}
