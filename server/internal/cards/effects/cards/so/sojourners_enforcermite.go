package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sojourner's Enforcermite — Artifact Creature — Frog Myr Salamander {6},
// 6/6 (Unknown Event playtest, S8-31, #6479):
//
//	"Affinity for Affinity (This card costs {1} less to cast for each
//	 permanent you control with affinity.)
//	 Affinitycycling {2} ({2}, Discard this card: Search your library for a
//	 card with affinity, reveal it, put it into your hand, then shuffle.)"
//
// "With affinity" is effects.Seam831HasAffinity: the card's catalog entry
// declares an affinity ability (AffinityFor's "Affinity for …" line),
// printed or perpetually gained, and a permanent that lost all its
// abilities has none. Affinitycycling is a typecycling ability (CR
// 702.29e), so it is a cycling ability too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b00d4b1a-bd7a-438c-9986-bd02282cb9f0",
		Name:         "Sojourner's Enforcermite",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.AffinityFor("Affinity for Affinity", effects.Seam831WithAffinity()),
		},
		Activated: []effects.ActivatedAbility{
			effects.Typecycling("Affinitycycling", "{2}", "a card with affinity", effects.Seam831HasAffinity),
		},
	})
}
