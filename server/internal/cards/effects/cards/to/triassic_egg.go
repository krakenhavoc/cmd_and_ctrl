package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Triassic Egg — Artifact {4} (Legends, S82 OLD batch 873, #5639):
//
//	"{3}, {T}: Put a hatchling counter on this artifact.
//	 Sacrifice this artifact: Choose one. Activate only if there are two or more
//	 hatchling counters on this artifact.
//	 • You may put a creature card from your hand onto the battlefield.
//	 • Return target creature card from your graveyard to the battlefield."
//
// Sacrificing is the cost, so the mode and its target are announced with the
// activation (ADR 0065) while the Egg still has its counters; the count is
// checked at announcement only (CR 602.5b). The hand mode is an optional put,
// not a cast; the graveyard mode reanimates under its owner's control, as the
// printed "your graveyard" makes it.
func init() {
	const kind = "hatchling"
	effects.Register(effects.Spec{
		OracleID:     "4f27abe8-3e98-4bb8-afdb-e4b718d83032",
		Name:         "Triassic Egg",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}, {T}: Put a hatchling counter on this artifact.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Effect:  effects.Do(effects.CounterOnThis{Kind: kind, N: 1}),
			},
			{
				Label:     "Sacrifice this artifact: Choose one. Activate only if there are two or more hatchling counters on this artifact. • You may put a creature card from your hand onto the battlefield. • Return target creature card from your graveyard to the battlefield.",
				Purpose:   game.Purpose{Answers: game.AnswerMakesBlocker},
				Cost:      effects.SacrificeThis(),
				Condition: effects.SourceHasCountersAtLeast(kind, 2),
				Modes: effects.ChooseOne(
					effects.ModeDoing("You may put a creature card from your hand onto the battlefield.", nil,
						func(_ *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.PutFromHandOntoBattlefield{Match: effects.Creature(), Optional: true, Label: "Triassic Egg — you may put a creature card from your hand onto the battlefield"}.Apply(ctx)
						}),
					effects.ModeDoing("Return target creature card from your graveyard to the battlefield.",
						effects.TargetCardInGraveyard("target creature card in your graveyard", effects.YouOwn(), effects.Creature()),
						effects.ReturnTheModesTargetToBattlefield),
				),
			},
		},
	})
}
