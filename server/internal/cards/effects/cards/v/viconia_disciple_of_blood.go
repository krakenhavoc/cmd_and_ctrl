package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Viconia, Disciple of Blood — Legendary Creature — Elf Cleric {1}{B}{B},
// 3/4 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam S8-34,
// #6479), the black specialization of Viconia, Nightsinger's Disciple:
//
//	"When this creature specializes, conjure a duplicate of target creature
//	 card exiled with this creature into your hand. The duplicate
//	 perpetually gains prismatic and "When this creature enters, each
//	 opponent loses 2 life and you gain 2 life."
//	 {1}: Exile target card from a graveyard."
//
// The family's shared pieces (s82_gap8_g060_viconia_helpers.go). The
// gained ability is an S7-04 perpetual grant of the bundle below (Rope
// Line Attendant's shape), an enters trigger of the creature it becomes.
func init() {
	const key = "viconia-disciple-of-blood/drain-two-on-enter"
	effects.Register(effects.Spec{
		OracleID:     "d2b20eb8-b80d-4dd4-ae2a-9d5b3838e3e1",
		Name:         "Viconia, Disciple of Blood",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ViconiaExileFromAGraveyard()},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("This creature — each opponent loses 2 life and you gain 2 life",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						if err := effects.EachOpponentLosesLifeNow(g, item, 2); err != nil {
							return err
						}
						return effects.GainLife{Amount: 2}.Apply(ctx)
					}),
			},
			Text: "When this creature enters, each opponent loses 2 life and you gain 2 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.ViconiaWhenThisSpecializesDuplicate("Viconia, Disciple of Blood — conjure a duplicate of target creature card exiled with it; it perpetually gains prismatic and a drain-2 enters trigger",
				func(ctx *effects.Context, dups []game.Card) error {
					for _, d := range dups {
						if err := effects.PerpetuallyModifyCard(ctx, d.InstanceID, game.GrantAbilitiesMod(key)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
