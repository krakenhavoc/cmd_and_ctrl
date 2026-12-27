package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// venturesFireCounted reports whether a triggered row may declare Ventures
// beside a frequency only the venture reader counts (#8338): Delver's
// Torch's host attacking, Zalto being dealt damage, Immovable Rod untapping,
// Sefris's creature cards, Thorough Investigation's Clues, and an end step
// with a condition (Zombie Ogre, Wandering Troubadour).
func venturesFireCounted(p game.Purpose) bool {
	switch p.Fires {
	case game.FiresHostAttacks, game.FiresSelfDamaged, game.FiresSelfUntaps, game.FiresYourCreatureCardBinned, game.FiresYouSacrificeClue:
		return true
	case game.FiresYourEndStep:
		return p.FiresIf != ""
	}
	return false
}

// checkFiresIf is the guard for Purpose.FiresIf: a known condition on a
// Fires row that only ventures. No other reader looks at it, so a card
// drawn or a token made beside it would be counted at every firing.
func checkFiresIf(p game.Purpose, fail func(string)) {
	if p.FiresIf == "" {
		return
	}
	if !p.FiresIf.Known() {
		fail(fmt.Sprintf("sets FiresIf to %q, which is not a known condition (#8338)", p.FiresIf))
	}
	if p.Fires == "" {
		fail("sets FiresIf without Fires — it is what a firing also needs (#8338)")
	}
	if only := (game.Purpose{Fires: p.Fires, FiresIf: p.FiresIf, OncePerTurn: p.OncePerTurn, Ventures: p.Ventures}); p.Ventures == 0 || p != only {
		fail("sets FiresIf beside anything but Ventures — only the venture price reads it (#8338)")
	}
}
