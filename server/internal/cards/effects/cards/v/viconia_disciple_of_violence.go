package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Viconia, Disciple of Violence — Legendary Creature — Elf Cleric
// {1}{B}{R}, 3/4 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060,
// seam S8-34, #6479), the red specialization of Viconia, Nightsinger's
// Disciple:
//
//	"When this creature specializes, conjure a duplicate of target creature
//	 card exiled with this creature into your hand. The duplicate
//	 perpetually gets +1/+0 and gains haste and prismatic.
//	 {1}: Exile target card from a graveyard."
//
// The family's shared pieces (s82_gap8_g060_viconia_helpers.go); +1/+0 is
// an S7-04 perpetual change and haste a perpetual keyword.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c81aef10-a012-4e8a-9490-1686faeacb20",
		Name:         "Viconia, Disciple of Violence",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ViconiaExileFromAGraveyard()},
		Triggered: []game.TriggeredAbility{
			effects.ViconiaWhenThisSpecializesDuplicate("Viconia, Disciple of Violence — conjure a duplicate of target creature card exiled with it; it perpetually gets +1/+0 and gains haste and prismatic",
				func(ctx *effects.Context, dups []game.Card) error {
					for _, d := range dups {
						if err := effects.PerpetuallyModifyCard(ctx, d.InstanceID, game.ModifyPTMod(1, 0)); err != nil {
							return err
						}
						if err := ctx.Game.GainKeywordPerpetuallyForEffect(d.InstanceID, "haste"); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
