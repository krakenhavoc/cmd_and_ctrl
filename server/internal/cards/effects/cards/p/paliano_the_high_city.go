package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Paliano, the High City — Legendary Land (Conspiracy: Take the Crown,
// #5557):
//
//	"Reveal this card as you draft it. The player to your right chooses a
//	 color, you choose another color, then the player to your left
//	 chooses a third color.
//	 {T}: Add one mana of any color chosen as you drafted cards named
//	 Paliano, the High City."
//
// The draft-time line is C2's draft's (internal/draft/conspiracy_colors.go,
// #6102, CR 905.2b). The mana ability offers the colours its controller
// noted for Paliano, read as it is activated (ProducedAChosenColor).
// Outside a draft none was chosen and it taps for nothing (#5724's blank
// value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf682012-de36-4ab4-ad94-c3c0fd7bce3f",
		Name:         "Paliano, the High City",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{W|U|B|R|G}",
			ProducedFunc: effects.ProducedAChosenColor("Paliano, the High City"),
			Label:        "{T}: Add one mana of any color chosen as you drafted cards named Paliano, the High City.",
		}},
	})
}
