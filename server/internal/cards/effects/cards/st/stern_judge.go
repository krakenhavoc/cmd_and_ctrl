package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stern Judge — Creature — Human Cleric {2}{W}, 2/2 (Torment, #5612):
//
//	"{T}: Each player loses 1 life for each Swamp they control."
//
// Each player counts the Swamps THEY control, as the ability resolves, and
// loses that much life (CR 608.2c). A player with none loses nothing. The
// land type is a word of the ability's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4fbf91c-8eed-49d5-91fa-9ae1c03966b7",
		Name:         "Stern Judge",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Each player loses 1 life for each Swamp they control.",
			Cost:    effects.TapCost(),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				swamp := ctx.TextSubtype("Swamp")
				for _, p := range g.Seats {
					if p == nil || p.Eliminated {
						continue
					}
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == p.ID && c.HasSubtype(swamp) {
							n++
						}
					}
					if n == 0 {
						continue
					}
					if err := g.ChangePlayerLifeForEffect(item.SourceCardID, p.ID, -n); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
