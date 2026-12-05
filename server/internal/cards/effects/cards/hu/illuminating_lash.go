package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Illuminating Lash — Sorcery {U}{R} (Alchemy: Tarkir, S82 GAP7
// f100, #6479):
//
//	"Illuminating Lash deals 3 damage to any target.
//	 You get a one-time boon with "When you cast a noncreature spell, draw a
//	 card.""
//
// The damage, then the boon (EmblemSpec{Boon: true}, ADR 0099 amendment
// 2026-11-24): its one trigger fires on your next noncreature spell, draws a
// card and is gone. A target that is illegal on resolution fizzles the whole
// spell (CR 608.2b), so no boon either.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b1048f8-0d56-424f-a7a1-40d91d681956",
		Name:         "Illuminating Lash",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 3)),
		OnResolve:    effects.ResolveSteps(effects.DamageTheClauseTarget(0, 3), effects.CreateEmblem{}),
		Emblem: &effects.EmblemSpec{
			Label: "Illuminating Lash boon",
			Text:  "When you cast a noncreature spell, draw a card.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventCast, effects.YouCast(effects.Noncreature()), "Illuminating Lash boon — draw a card",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{N: 1}.Apply(effects.NewContext(g, item))
					}),
			},
		},
	})
}
