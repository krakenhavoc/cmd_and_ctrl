package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Food Court — Plane — Eldraine (Unknown Event playtest, GAP10 seam
// S10-06; S82 #6479):
//
//	"Artifacts are Foods in addition to their other types (They have "{2},
//	 {T}, Sacrifice this artifact: You gain 3 life.")
//	 Sacrifice three Foods: Add {W}{U}{B}{R}{G}. Activate only once each
//	 turn and only during your turn.
//	 Chaos: You become the Monarch. If you are already the Monarch, draw a
//	 card."
//
// A plane (ADR 0216); "you" is the planar controller (CR 901.6). The first
// ability is Ragost, Deft Gastronaut's pair over every player's artifacts:
// a layer-4 Food subtype added (CR 205.1b) and a layer-6 grant of the Food
// ability as each artifact's own. The second is a mana ability of the
// face-up plane (CR 311.4, CR 605.1a), activated from the command zone by
// the planar controller alone (S10-06's plane mana abilities): it does not
// use the stack, pays with three Foods the planar controller controls (CR
// 701.21a), and its two activation restrictions are the once-each-turn
// tally and an only-during-your-turn condition (CR 602.5b). The auto-tapper
// never sacrifices permanents for a player, so it is activated by hand.
// "Chaos:" is the chaos ability (CR 311.7): if you are the monarch as it
// resolves you draw a card, and either way you become (or stay) the monarch.
//
// No simplification.
const theFoodCourtFoodGrant = "the-food-court/food-life"

func init() {
	allArtifacts := func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsArtifact() }
	effects.Register(effects.Spec{
		OracleID:     "5c28d927-7c8b-4a31-8767-ce053159dfdc",
		Name:         "The Food Court",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: theFoodCourtFoodGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}, {T}, Sacrifice this artifact: You gain 3 life.",
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
				Cost:    effects.Plus(effects.ManaCost("{2}"), game.AbilityCost{Tap: true, SacrificeSelf: true}),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "{2}, {T}, Sacrifice this artifact: You gain 3 life.",
		}},
		Static: []game.StaticAbility{
			effects.StdB3AreAlsoFood("Artifacts are Foods in addition to their other types.", allArtifacts),
			effects.Labelled(effects.GrantAbilities(allArtifacts, theFoodCourtFoodGrant),
				"Artifacts have \"{2}, {T}, Sacrifice this artifact: You gain 3 life.\""),
		},
		ManaAbilities: []effects.ManaAbility{{
			Label:       "Sacrifice three Foods: Add {W}{U}{B}{R}{G}. Activate only once each turn and only during your turn.",
			Zones:       []game.ZoneKind{game.ZoneCommand},
			Cost:        effects.ManaAbilityCost{SacrificeOther: effects.SacrificeN(3, "three Foods", effects.HasSubtype("Food")).SacrificeOther},
			Produced:    "{W}{U}{B}{R}{G}",
			OncePerTurn: true,
			Answers:     game.AnswerValue, // ADR 0142: mana answers nothing
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return effects.IsYourTurn(g, controller)
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Food Court — you become the monarch; if you already are, draw a card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if effects.YoureTheMonarch(g, item.Controller) {
						if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.BecomeTheMonarch{}.Apply(ctx)
				}),
		},
	})
}
