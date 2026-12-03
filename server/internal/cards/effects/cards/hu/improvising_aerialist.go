package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Improvising Aerialist — Creature — Human Survivor {1}{W}, 3/2 (Alchemy:
// Duskmourn, S82 GAP7 f121, #6479):
//
//	"Survival — At the beginning of your second main phase, if Improvising
//	 Aerialist is tapped, Improvising Aerialist and the top creature card in
//	 your library without flying perpetually gain flying."
//
// Survival is the engine's (tapped as the phase begins, and again as the
// ability resolves, CR 603.4). "The top creature card without flying" is the
// first card from the top of the library that is a creature card and has no
// flying (read with its perpetual keywords), if any; both cards then have
// flying for good (S7-04, Card.PerpetualKeywords).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b305f2a-c07b-482c-859d-a3215ea85543",
		Name:         "Improvising Aerialist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Survival("Improvising Aerialist — it and the top creature card in your library without flying perpetually gain flying",
				func(g *game.Game, item *game.StackItem) error {
					if err := g.GainKeywordPerpetuallyForEffect(item.SourceCardID, "flying"); err != nil {
						return err
					}
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || p.Library == nil {
						return nil
					}
					for i := len(p.Library.Cards) - 1; i >= 0; i-- {
						c := p.Library.Cards[i]
						if c.IsCreature() && !game.HasKeyword(&c, "flying") {
							return g.GainKeywordPerpetuallyForEffect(c.InstanceID, "flying")
						}
					}
					return nil
				}),
		},
	})
}
