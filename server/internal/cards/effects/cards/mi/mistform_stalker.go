package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Stalker — Creature — Illusion {1}{U}, 1/1 (Onslaught, S82 gap batch d047,
// #5610):
//
//	"{1}: This creature becomes the creature type of your choice until end of turn.
//	 {2}{U}{U}: This creature gets +2/+2 and gains flying until end of turn."
//
// The shared Mistform type change, and a pump with a flying grant, both locked in as
// the ability resolves (CR 611.2c). Neither depends on the creature's type.
//
// No simplification.
func init() {
	const name = "Mistform Stalker"
	effects.Register(effects.Spec{
		OracleID:     "0f9c4b56-7ad7-4262-8079-3eee5f0cdd3b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.MistformTypeAbility(name),
			{
				Label:   "{2}{U}{U}: This creature gets +2/+2 and gains flying until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant},
				Cost:    effects.ManaCost("{2}{U}{U}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					if err := (effects.BoostUntilEOT{Target: item.SourceCardID, Power: 2, Toughness: 2, Label: name + " — +2/+2"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"flying"}, Label: name + " — flying"}.Apply(ctx)
				},
			},
		},
	})
}
