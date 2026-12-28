package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leaf-Crowned Elder — Creature — Treefolk Shaman {2}{G}{G}, 3/5 (Secret Lair Drop):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card of your
//	 library. If it shares a creature type with this creature, you may reveal it. If
//	 you do, you may play that card without paying its mana cost."
//
// Galvanoth's look at the top card, with the kinship test (CR 702.73 for a
// changeling) read against this creature as it is, or as it last existed if it has
// left, and the extra "may reveal" question before the free play. A card with a
// spell face is cast through the resolution-cast offer (CR 608.2g), once, without
// paying its mana cost; one with a land face that wasn't cast is played as either of
// its land faces (CR 712.12), with a land drop if one is available. A card
// that is not shared, not revealed, or not played stays on top: it was only looked at.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9416fd24-15a2-46d0-8b5f-55f5e7b65465",
		Name:         "Leaf-Crowned Elder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Leaf-Crowned Elder — look at the top card of your library; if it shares a creature type with this creature, you may reveal it and play it without paying its mana cost",
				effects.OldC002KinshipLook), "Leaf-Crowned Elder — look at the top card of your library?"),
		},
	})
}
