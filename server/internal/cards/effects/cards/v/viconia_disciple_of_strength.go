package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Viconia, Disciple of Strength — Legendary Creature — Elf Cleric {1}{B}{G},
// 3/4 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam S8-34,
// #6479), the green specialization of Viconia, Nightsinger's Disciple:
//
//	"When this creature specializes, conjure a duplicate of target creature
//	 card exiled with this creature into your hand. The duplicate
//	 perpetually gets +2/+2 and gains prismatic.
//	 {1}: Exile target card from a graveyard."
//
// The family's shared pieces (s82_gap8_g060_viconia_helpers.go); the +2/+2
// is an S7-04 perpetual change.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ca9701f0-20c0-409c-9cb0-5872c8549af4",
		Name:         "Viconia, Disciple of Strength",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ViconiaExileFromAGraveyard()},
		Triggered: []game.TriggeredAbility{
			effects.ViconiaWhenThisSpecializesDuplicate("Viconia, Disciple of Strength — conjure a duplicate of target creature card exiled with it; it perpetually gets +2/+2 and gains prismatic",
				func(ctx *effects.Context, dups []game.Card) error {
					for _, d := range dups {
						if err := effects.PerpetuallyModifyCard(ctx, d.InstanceID, game.ModifyPTMod(2, 2)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
