package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brushstroke Paintermage — Creature — Human Wizard {3}{U}, 2/3 (Unhinged,
// S82 gap11 k004, #6479):
//
//	"{T}: Target permanent's artist becomes the artist of your choice until
//	 end of turn."
//
// S82 seam S11-04: the artist is chosen as the ability resolves from the
// artists the card database credits (the S8-35 artist prompt), and the
// permanent's art is credited to that artist until end of turn
// (game.PrintingOverride): every "art by" reader sees the new credit, and
// the table sees it on the permanent. A permanent with no printing (a
// token) has art by the chosen artist for the turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b5a2a995-ccbc-4c5d-a055-cbe2497f7740",
		Name:         "Brushstroke Paintermage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target permanent's artist becomes the artist of your choice until end of turn.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target permanent"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				effects.ArtistBecomesChosenUntilEOT(ctx, id, "Brushstroke Paintermage")
				return nil
			},
		}},
	})
}
