package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Govern the Guildless — Sorcery {5}{U} (Dissension, S82 OLD gap d071, #5598):
//
//	"Gain control of target monocolored creature.
//	 Forecast — {1}{U}, Reveal this card from your hand: Target creature becomes
//	 the color or colors of your choice until end of turn. (Activate only during
//	 your upkeep and only once each turn.)"
//
// The spell is Ritual of the Machine's GainControl over a monocolored target
// (exactly one colour, CR 105.2b). The forecast ability works from the hand
// (CR 702.57a): Piercing Rays' cost shape, with Quickchange's choose-colours
// prompt and set-colours effect run when it resolves. The colour is chosen on
// resolution, from any combination of the five colours (CR 105.1), and the
// effect needs its target still legal.
//
// No simplification.
func init() {
	const forecast = "Forecast — {1}{U}, Reveal this card from your hand: Target creature becomes the color or colors of your choice until end of turn."
	effects.Register(effects.Spec{
		OracleID:     "a9a0605d-295a-47e6-9f49-3c82a7ef1e7b",
		Name:         "Govern the Guildless",
		Purpose:      game.Purpose{Steals: true}, // #7022: its pick leaves with its owner
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target monocolored creature", govGuildlessMonocolored),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.GainControl{Target: id, Duration: game.IndefiniteDuration(), Label: "Govern the Guildless — gain control"}.Apply(ctx)
		},
		Activated: []effects.ActivatedAbility{{
			Label:     forecast,
			Purpose:   game.Purpose{Answers: game.AnswerProtect},
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{1}{U}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(forecast)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if len(ctx.LegalTargets()) == 0 {
					return nil
				}
				effects.ChooseColorsTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID,
					"Govern the Guildless — choose one or more colors", ctx.ItemTail(governTheGuildlessColors))
				return nil
			},
		}},
	})
}

// govGuildlessMonocolored is "monocolored": exactly one colour.
func govGuildlessMonocolored(_ *game.Game, _ uuid.UUID, c game.Card) bool {
	return len(c.EffectiveColors()) == 1
}

var governTheGuildlessColors = effects.CardTail("then/s82-old-d071-govern-the-guildless-colors", func(ctx *effects.Context, o game.TailOutcome) error {
	if colors := game.ColorSetLetters(o.Tail.Word); len(colors) > 0 {
		return effects.Gap2B05TargetBecomesColor(ctx, colors, "Govern the Guildless — "+game.ColorSetName(o.Tail.Word)+" until end of turn")
	}
	return nil
})
