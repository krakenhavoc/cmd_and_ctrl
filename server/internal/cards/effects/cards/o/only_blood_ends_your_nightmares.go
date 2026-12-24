package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Only Blood Ends Your Nightmares — Scheme (Archenemy: Nicol Bolas, GAP7
// batch f221, seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent sacrifices a creature
//	 of their choice. Then each opponent who didn't sacrifice a creature
//	 discards two cards."
//
// Momentum Breaker's edict: the sacrifice is EachPlayerSacrifices, whose
// continuation runs once every opponent has answered and the creatures have
// gone. An opponent who was never asked (no creature) or whose creature did
// not leave did not sacrifice one, and gets a discard prompt of their own
// (CR 701.9a: they choose the two cards).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "147895ee-c438-4ebb-bf3c-a5ab522fd3fc",
		Name:         "Only Blood Ends Your Nightmares",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictOpponents, effects.WhenYouSetThisSchemeInMotion("Only Blood Ends Your Nightmares — each opponent sacrifices a creature; each who didn't discards two cards",
				func(g *game.Game, item *game.StackItem) error {
					return effects.EachPlayerSacrifices{
						ExceptController: true,
						Match:            effects.Creature(),
						Label:            "a creature",
						Keyed:            onlyBloodEndsYourNightmaresEdicted,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// onlyBloodEndsYourNightmaresEdicted is the discard for each opponent who did
// not sacrifice a creature, keyed (#4290). An on-disk key: never renamed,
// never reused.
var onlyBloodEndsYourNightmaresEdicted = effects.RegisterEdictThen("prompt-run/only-blood-ends-your-nightmares-discard", func(ctx *effects.Context, sacrificed game.PromptedSacrifices) error {
	var didNot []uuid.UUID
	for _, opp := range ctx.Opponents() {
		if !sacrificed.Sacrificed(opp) {
			didNot = append(didNot, opp)
		}
	}
	if len(didNot) == 0 {
		return nil
	}
	ctx.Game.PlayersDiscardForEffect(didNot, game.DiscardPrompt{
		Source:   ctx.Source(),
		N:        2,
		Question: "Only Blood Ends Your Nightmares — discard two cards",
	})
	return nil
})
