package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Wizardly Barge — {2}{U}{R} Legendary Kindred Artifact — Wizard Vehicle
// 3/5 (Unknown Event, GAP8 batch g012, #6479):
//
//	"Other Wizards you control get +1/+1.
//	 Whenever the Wizardly Barge attacks, create a token that's a copy of a
//	 random tournament-legal Wizard creature.
//	 Crew 1"
//
// The anthem is the tribal lord (Kindred Artifact — Wizard makes the Barge a
// Wizard itself, hence "other"; it reads creatures, so it pumps the Barge
// only while it is a crewed creature, and never, as "other"). The attack
// trigger draws one catalog Wizard creature card legal in a paper-sanctioned
// format (effects.TournamentLegal) on the keyed pick stream and makes a
// token copy of it (CR 707.2, seam S8-03; the owner's Q2 a makes the C2
// catalog the pool). Crew 1 is the shared crew ability. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e110cb22-e984-4975-bba0-3882f7e32850",
		Name:         "The Wizardly Barge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Wizard"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Wizardly Barge — create a token that's a copy of a random tournament-legal Wizard creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateTokenCopyOfRandomCatalogCard(ctx,
						game.CatalogCardFilter{CardType: "creature", Subtype: ctx.TextSubtype("Wizard"), LegalIn: effects.TournamentLegal})
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 1",
			Cost:    effects.CrewCost(1),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("The Wizardly Barge"),
		}},
	})
}
