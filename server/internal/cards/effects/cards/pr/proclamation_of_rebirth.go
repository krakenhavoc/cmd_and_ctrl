package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const proclamationOfRebirthForecast = "Forecast — {5}{W}, Reveal this card from your hand: Return target creature card with mana value 1 or less from your graveyard to the battlefield."

// Proclamation of Rebirth — Sorcery {2}{W} (Dissension, S82 gap batch d074,
// #5598):
//
//	"Return up to three target creature cards with mana value 1 or less from
//	 your graveyard to the battlefield.
//	 Forecast — {5}{W}, Reveal this card from your hand: Return target
//	 creature card with mana value 1 or less from your graveyard to the
//	 battlefield. (Activate only during your upkeep and only once each turn.)"
//
// The spell is Graceful Restoration's second mode over a mana value bound: the
// cards return together as one entry (CR 603.6a) and one that left the
// graveyard in response is skipped (CR 608.2b). A card with {X} in its cost has
// X = 0 there. Forecast (CR 702.57a) works from the hand (Piercing Rays's
// shape) and returns the one target the way Zombify does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1e5592c-3605-4069-89d0-b462dec83516",
		Name:         "Proclamation of Rebirth",
		Completeness: effects.CompletenessFull,
		// #8543. "Up to three": cast for none, it does nothing.
		Purpose: game.Purpose{EmptyWhen: game.EmptyWithoutTargets,
			Targets: game.ForTargets(effects.ReanimatesUnder(0, game.ReturnTerms{MaxManaValue: 1}))},
		Targets: effects.TargetCardInGraveyard("up to three target creature cards with mana value 1 or less from your graveyard",
			effects.Creature(), effects.ManaValueLE(1), effects.YouOwn()).WithCount(0, 3),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			return effects.ReturnFromGraveyardTogether{Targets: ids, Controller: ctx.Controller()}.Apply(ctx)
		},
		Activated: []effects.ActivatedAbility{{
			Label:   proclamationOfRebirthForecast,
			Purpose: effects.ForTargets(effects.ReanimatesUnder(0, game.ReturnTerms{MaxManaValue: 1})), // #8543
			Zones:   []game.ZoneKind{game.ZoneHand},
			Cost:    effects.Plus(effects.ManaCost("{5}{W}"), game.AbilityCost{RevealThis: true}),
			Targets: effects.TargetCardInGraveyard("target creature card with mana value 1 or less from your graveyard",
				effects.Creature(), effects.ManaValueLE(1), effects.YouOwn()),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(proclamationOfRebirthForecast)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ReanimateSingleTarget(effects.NewContext(g, item), item.Controller)
				return nil
			},
		}},
	})
}
