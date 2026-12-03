package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mindslaver Toolkit — Artifact {0} (Unknown Event playtest, gap7 f063, #6479):
//
//	"{T}: Target opponent gains control of Mindslaver Toolkit.
//	 {X}, {T}: Choose any number —
//	 • You lose X life.
//	 • You discard X cards.
//	 • You sacrifice X permanents."
//
// The first ability gives the artifact away for good (CR 611.2a, no duration), as
// Mind Control's reverse: Mindslaver Toolkit passes to the opponent, and keeps
// passing. The second is a modal activation with a minimum of no mode, each chosen
// bullet read in printed order with the X paid for the activation: the life loss,
// then a discard the player chooses (all of the hand when it holds fewer), then a
// choice of that many permanents they control, the Toolkit itself included, all
// sacrificed together (fewer when they control fewer).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8a782e99-78f8-4de4-b46e-3465fe6c8da5",
		Name:         "Mindslaver Toolkit",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Target opponent gains control of Mindslaver Toolkit.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetPlayer {
						return nil
					}
					return effects.GainControl{Target: item.SourceCardID, Controller: t.ID, Duration: game.IndefiniteDuration(),
						Label: "Mindslaver Toolkit — gains control"}.Apply(ctx)
				},
			},
			{
				Label:   "{X}, {T}: Choose any number — You lose X life; you discard X cards; you sacrifice X permanents.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
				Modes: effects.ChooseN("Choose any number", 0, 3,
					effects.ModeDoing("You lose X life.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						if ctx.X() <= 0 {
							return nil
						}
						return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -ctx.X())
					}),
					effects.ModeDoing("You discard X cards.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						if ctx.X() <= 0 {
							return nil
						}
						ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: ctx.Controller(), Source: ctx.Source(), N: ctx.X()})
						return nil
					}),
					effects.ModeDoing("You sacrifice X permanents.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						return mindslaverToolkitSacrifice(ctx)
					}),
				),
			},
		},
	})
}

// mindslaverToolkitSacrifice has the controller choose X permanents they control
// (all of them when they control fewer) and sacrifice them together.
func mindslaverToolkitSacrifice(ctx *effects.Context) error {
	x := ctx.X()
	if x <= 0 {
		return nil
	}
	var candidates []uuid.UUID
	for _, id := range effects.PermanentsControlledBy(ctx.Game, ctx.Controller()) {
		if !ctx.Game.CantBeSacrificedForEffect(id) {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	n := min(x, len(candidates))
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: ctx.Controller(),
		Source:     ctx.Source(),
		Question:   "Mindslaver Toolkit — sacrifice X permanents",
		Cards:      candidates,
		Min:        n,
		Max:        n,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    effects.SacrificeChoicePicked,
	})
	return nil
}
