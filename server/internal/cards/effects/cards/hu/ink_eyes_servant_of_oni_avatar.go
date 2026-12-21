package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ink-Eyes, Servant of Oni Avatar — Vanguard (MTGO Vanguard, hand +0, life -3):
//
//	"At the beginning of the game, look at target opponent's hand and
//	 choose a nonland card from it. That player discards that card.
//	 {X}, Pay X life: Put target creature card with mana value X from an
//	 opponent's graveyard onto the battlefield under your control."
//
// A triggered and an activated ability of a vanguard (CR 902.7, ADR 0232).
// "At the beginning of the game" is game.EventBeginGame: the hands are
// final and the opening-hand actions are on their way. The activated
// ability announces X, pays X life and takes a creature card whose mana
// value is X from an opponent's graveyard, re-checked as it resolves
// (CR 608.2b). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea8a4fe4-d595-4d82-acb9-17f8734f3fe2",
		Name:         "Ink-Eyes, Servant of Oni Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtTheBeginningOfTheGame("Ink-Eyes, Servant of Oni Avatar — look at target opponent's hand, choose a nonland card from it; that player discards it",
				effects.TargetRevealsYouChooseDiscardAbility(effects.Nonland(), "nonland card")),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, Pay X life: Put target creature card with mana value X from an opponent's graveyard onto the battlefield under your control.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Targets: game.ForTargets(effects.Reanimates(0)), Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.PayXLife()),
			Targets: effects.TargetCardInGraveyard("target creature card with mana value X from an opponent's graveyard", effects.Creature(), effects.Not(effects.YouOwn())).WithManaValueEqualsX(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					return effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Controller: item.Controller}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
