package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Runecarved Obelisk — Artifact {4} (Alchemy: Outlaws of Thunder Junction,
// S82 GAP7 batch f111, #6479):
//
//	"{T}: Add {C}{C}. Put two charge counters on Runecarved Obelisk.
//	 {T}, Sacrifice Runecarved Obelisk: Seek a card with the highest mana
//	 value among cards in your library with mana value X or less, where X
//	 is the number of charge counters on Runecarved Obelisk."
//
// The first is a mana ability with a rider (the counters are put as it
// resolves, CR 605.3a). X is the sacrificed artifact's last-known charge
// counters (CR 608.2h); the seek (seek.go, seam S7-03) looks at the library
// for the greatest mana value that is X or less and takes one card of that
// value at random (nothing, when the library has no card that cheap).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "40bf6454-04a8-427c-b791-6d9afbdc43bc",
		Name:         "Runecarved Obelisk",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}{C}",
			Label:    "Add {C}{C}. Put two charge counters on this artifact",
			PreRider: func(g *game.Game, _, source uuid.UUID) error {
				_, err := g.AddCounterMustSettleNowForEffect(source, game.CounterCharge, 2)
				return err
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice Runecarved Obelisk: Seek a card with the highest mana value among cards in your library with mana value X or less, where X is the number of charge counters on Runecarved Obelisk.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				info, ok := ctx.SourcePermanent()
				if !ok {
					return nil
				}
				return effects.S82F111HighestManaValueAtMostSeek(ctx, info.Counters[game.CounterCharge])
			})),
		}},
	})
}
