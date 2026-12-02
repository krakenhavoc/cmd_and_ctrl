package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dirty Wererat — Creature — Human Rat Minion {3}{B}, 2/3 (Odyssey, S82 gap
// batch d013, #5613):
//
//	"{B}, Discard a card: Regenerate this creature.
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +2/+2 and can't block."
//
// Patchwork Gnomes' discard-to-regenerate row with a mana cost, and
// Childhood Horror's threshold pair (+2/+2 at layer 7c and CantBlock at layer
// 6, both read live).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7fbd5f69-f6b4-4ad7-8e9e-47a798324f6c",
		Name:         "Dirty Wererat",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.S82OldB510RegenerateRow("{B}, Discard a card: Regenerate this creature.", effects.Plus(effects.ManaCost("{B}"), effects.DiscardACard())),
		},
		Static: []game.StaticAbility{effects.FraThresholdSelfPT(2, 2), effects.ThresholdSelfCantBlock()},
	})
}
