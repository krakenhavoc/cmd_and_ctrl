package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bin Chicken — Creature — Bird Pest {3}{B}{B}, 3/2 (Unknown Event):
//
//	"You may treat Food tokens as though they were Junk tokens and vice
//	 versa.
//	 When this creature enters, choose one—
//	 • Create a Food Token.
//	 • Amass Birds X, where X is the number of Foods you control.
//	 {3}{B}{B}, Exile an artifact card from your graveyard: Return this
//	 card from your graveyard to the battlefield."
//
// The first ability is the token-treatment static (S82 GAP12,
// game/token_treatment.go): every Food and Junk check made for its
// controller reads a Junk token as a Food token and a Food token as a Junk
// token, while they leave it on (a standing choice, on by default, switched
// with a free row on this permanent any time they hold priority). CR
// 111.10b and 111.10t define the two tokens by their ability as well as
// their subtype, so a Food token they control has the Junk token's ability
// and a Junk token has the Food token's (the two grants below, layer 6),
// while the treatment is on.
//
// The modal enters trigger counts the Foods as it resolves, through the
// same read. The third ability works from the graveyard (CR 113.6); the
// exiled artifact card is a cost chosen at announcement, and if the card
// has left the graveyard by resolution nothing returns (CR 400.7).
//
// No simplification.
const (
	binChickenJunkGrant = "bin-chicken/junk-ability"
	binChickenFoodGrant = "bin-chicken/food-ability"
)

func init() {
	enters := effects.WhenThisEnters("Bin Chicken — choose one", func(*game.Game, *game.StackItem) error { return nil })
	enters.Modes = effects.ChooseOne(
		effects.ModeDoing("Create a Food Token.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Controller: item.Controller, Template: effects.FoodToken(), N: 1}.Apply(ctx)
		}),
		effects.ModeDoing("Amass Birds X, where X is the number of Foods you control.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			x := effects.CountControlled(ctx.Game, item.Controller, func(c game.Card) bool { return effects.FoodFor(ctx.Game, item.Controller, c) })
			return effects.Amass{Subtype: "Bird", N: x}.Apply(ctx)
		}),
	)
	effects.Register(effects.Spec{
		OracleID:        "1aaff371-bf7b-4abb-bdf6-3799f57a06a6",
		Name:            "Bin Chicken",
		Completeness:    effects.CompletenessFull,
		TokenTreatments: []game.TokenTreatment{{A: "Food", B: "Junk"}},
		Grants: []effects.AbilityGrant{
			{
				Key:  binChickenJunkGrant,
				Text: "{T}, Sacrifice this token: Exile the top card of your library. You may play that card this turn. Activate only as a sorcery.",
				Activated: []effects.ActivatedAbility{{
					Label:        "{T}, Sacrifice this token: Exile the top card of your library. You may play that card this turn. Activate only as a sorcery.",
					Cost:         effects.Plus(effects.TapCost(), effects.SacrificeThis()),
					SorcerySpeed: true,
					Effect: func(g *game.Game, item *game.StackItem) error {
						_, err := effects.B12ImpulseExileForTurn(g, item, 1)
						return err
					},
				}},
			},
			{
				Key:  binChickenFoodGrant,
				Text: "{2}, {T}, Sacrifice this token: You gain 3 life.",
				Activated: []effects.ActivatedAbility{{
					Label:   "{2}, {T}, Sacrifice this token: You gain 3 life.",
					Purpose: game.Purpose{Answers: game.AnswerValue},
					Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
					},
				}},
			},
		},
		Static: []game.StaticAbility{
			effects.GrantAbilities(binChickenTreatedAs("Food", "Junk"), binChickenJunkGrant),
			effects.GrantAbilities(binChickenTreatedAs("Junk", "Food"), binChickenFoodGrant),
		},
		Triggered: []game.TriggeredAbility{enters},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{B}{B}, Exile an artifact card from your graveyard: Return this card from your graveyard to the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost: effects.Plus(effects.ManaCost("{3}{B}{B}"),
				effects.ExileFromGraveyard(1, "an artifact card", effects.MatchArtifact)),
			Zones: []game.ZoneKind{game.ZoneGraveyard},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				return effects.ReturnFromGraveyard{
					Target:     item.SourceCardID,
					Dest:       game.ZoneBattlefield,
					Controller: item.Controller,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// binChickenTreatedAs is "<have> tokens you control", which the
// controller treats as <as> tokens while the treatment is on: they have
// the <as> token's ability. A token that already is both has its own,
// and of two Bin Chickens only the first grants it (a token is one Junk
// token however many permanents let you treat it as one).
func binChickenTreatedAs(have, as string) func(*game.Card, *game.Game, *game.Card) bool {
	return func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsToken() &&
			target.HasSubtype(have) && !target.HasSubtype(as) &&
			g.TreatsTokensForEffect(source.Controller, "Food", "Junk") &&
			g.TokenTreatmentSourceForEffect(source.Controller, "Food", "Junk") == source.InstanceID
	}
}
