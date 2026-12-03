package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Furnace Layer — Plane — New Phyrexia (Planechase Anthology, S82 gap7, #6479):
//
//	"When you planeswalk to Furnace Layer and at the beginning of your upkeep,
//	 select target player at random. That player discards a card. If that player
//	 discards a land card this way, they lose 3 life.
//	 Whenever chaos ensues, you may destroy target nonland permanent."
//
// A plane (ADR 0216 §6). The player is drawn as the ability goes on the stack
// (ChosenAtRandom, CR 603.3d), from every player including the planar
// controller, and nobody is asked. That player chooses the card they discard
// (a prompt over their hand); the keyed answer reads the card that really left
// their hand and costs them 3 life only if it was a land (CR 701.9). An empty
// hand discards nothing and loses nothing. The chaos ability (CR 311.7) is an
// optional destroy of a nonland permanent.
//
// No simplification.
func init() {
	atRandom := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Furnace Layer — a random player discards a card; if it was a land, they lose 3 life",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetPlayer {
				return nil
			}
			return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   t.ID,
				Source:   item.SourceCardID,
				N:        1,
				Question: "Furnace Layer — discard a card (a land card costs you 3 life)",
			}, furnaceLayerDiscarded, nil)
		})
	atRandom.Targets = effects.ChosenAtRandom(effects.TargetPlayer("target player chosen at random"))
	effects.Register(effects.Spec{
		OracleID:     "1799d361-85e7-4c04-aa04-6f83e6499573",
		Name:         "Furnace Layer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			atRandom,
			effects.Optional(effects.Targeting(effects.WheneverChaosEnsues("Furnace Layer — you may destroy target nonland permanent", effects.DestroyFirstLegalCardTarget),
				effects.TargetPermanent("target nonland permanent", effects.Not(effects.Land()))),
				"Furnace Layer — destroy the target nonland permanent?"),
		},
	})
}

// furnaceLayerDiscarded is the discard's answer, keyed: a land card among the
// discards costs that player 3 life.
var furnaceLayerDiscarded = game.RegisterDiscardThen("choose-cards/furnace-layer-discarded", func(g *game.Game, r game.DiscardsDone) error {
	for _, id := range r.Discarded.By(r.Player) {
		if c, ok := g.LookupCardForEffect(id); ok && c.IsLand() {
			return g.ChangePlayerLifeForEffect(r.Source, r.Player, -3)
		}
	}
	return nil
})
