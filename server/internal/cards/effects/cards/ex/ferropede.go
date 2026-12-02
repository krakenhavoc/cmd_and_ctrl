package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ferropede — Artifact Creature — Insect {3}, 1/1 (Fifth Dawn, #5604):
//
//	"This creature can't be blocked.
//	 Whenever this creature deals combat damage to a player, you may remove
//	 a counter from target permanent."
//
// The trigger is optional and targets any permanent; the counter's kind is
// the controller's choice when the permanent carries several (Glissa
// Sunslayer's counter question, limited to one).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ade7c7b-7d28-4d79-94b8-20c9c5b8369a",
		Name:         "Ferropede",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.WheneverThisDealsCombatDamageToAPlayer("Ferropede — remove a counter from target permanent", ferropedeRemoveCounter),
				effects.TargetPermanent("target permanent", effects.B64HasAnyCounter())),
				"Ferropede — remove a counter from target permanent?"),
		},
	})
}

func ferropedeRemoveCounter(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return effects.GlissaSunslayerRemoves.Choose(ctx, t.ID, nil, 1, "Ferropede — remove a counter")
		}
	}
	return nil
}
