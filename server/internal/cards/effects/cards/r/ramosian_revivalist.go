package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ramosian Revivalist — Creature — Human Rebel Cleric {3}{W}, 2/2 (Future
// Sight, #5594):
//
//	"{6}, {T}: Return target Rebel permanent card with mana value 5 or less
//	 from your graveyard to the battlefield."
//
// A graveyard-to-battlefield return (Balthor's ReturnFromGraveyardTogether)
// of one card of your own graveyard: a permanent card with the Rebel subtype
// (read off the card's printed types, CR 109.3) and a mana value of 5 or
// less. The target is judged again as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f62b38d5-0bf9-4805-814a-d15689114817",
		Name:         "Ramosian Revivalist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{6}, {T}: Return target Rebel permanent card with mana value 5 or less from your graveyard to the battlefield.",
			Cost:  effects.Plus(effects.ManaCost("{6}"), effects.TapCost()),
			Targets: effects.TargetCardInGraveyard("target Rebel permanent card with mana value 5 or less from your graveyard",
				effects.YouOwn(), effects.HasSubtype("Rebel"), effects.ManaValueLE(5),
				func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return effects.IsPermanentCard(c) }),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstTargetCard(item)
				if !ok || !ctx.IsTargetLegal(t) {
					return nil
				}
				return effects.ReturnFromGraveyardTogether{Targets: []uuid.UUID{t.ID}}.Apply(ctx)
			},
		}},
	})
}
