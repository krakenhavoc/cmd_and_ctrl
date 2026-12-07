package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Viconia, Disciple of Arcana — Legendary Creature — Elf Cleric {1}{U}{B},
// 3/4 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam S8-34,
// #6479), the blue specialization of Viconia, Nightsinger's Disciple:
//
//	"When this creature specializes, choose up to one target creature card
//	 and up to one target instant or sorcery card from among cards exiled
//	 with this creature. Conjure a duplicate of each of those cards into
//	 your hand. The duplicates perpetually gain prismatic.
//	 {1}: Exile target card from a graveyard."
//
// Two "up to one" clauses over the cards exiled with this very object
// (ExiledWithThis); each one still legal is duplicated (S7-13) with
// prismatic (S8-34).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91fffc09-cb01-4705-afff-84a462e99e9e",
		Name:         "Viconia, Disciple of Arcana",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ViconiaExileFromAGraveyard()},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisSpecializes("Viconia, Disciple of Arcana — conjure duplicates of up to one creature card and up to one instant or sorcery card exiled with it",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						for _, t := range ctx.LegalTargets() {
							if t.Kind != game.TargetCard {
								continue
							}
							if _, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, t.ID); err != nil {
								return err
							}
						}
						return nil
					}),
				effects.Clauses(
					effects.ExiledWithThis(effects.TargetCardInExile("up to one target creature card exiled with this creature", effects.Creature()).WithCount(0, 1)),
					effects.ExiledWithThis(effects.TargetCardInExile("up to one target instant or sorcery card exiled with this creature",
						effects.Or(effects.Instant(), effects.Sorcery())).WithCount(0, 1)),
				),
			),
		},
	})
}
