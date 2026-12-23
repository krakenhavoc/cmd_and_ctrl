package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unleash the Flux — Phenomenon (Doctor Who, GAP7 seam S7-01, #6479):
//
//	"When you encounter Unleash the Flux, each player sacrifices a nonland
//	 permanent of their choice, then you flip a coin. If you lose the flip,
//	 repeat this process. (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). One round is an edict over
// nonland permanents (effects.EachPlayerSacrifices: each player chooses
// their own in APNAP order, and they are sacrificed together), then the
// planar controller calls a coin flip; a lost flip runs the round again, a
// won one ends it. Each step is a registered continuation, so a table
// waiting on a sacrifice or a call is a restore point. The phenomenon
// stays face up until the loop ends (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "14066888-66f6-4903-8de2-cc961aa45d8d",
		Name:         "Unleash the Flux",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdict(effects.WhenYouEncounterThis("Unleash the Flux — each player sacrifices a nonland permanent, then you flip a coin; if you lose, repeat",
				func(g *game.Game, item *game.StackItem) error {
					return unleashTheFluxRound(effects.NewContext(g, item))
				})),
		},
	})
}

// unleashTheFluxRound is one round: the edict, then the flip.
func unleashTheFluxRound(ctx *effects.Context) error {
	return effects.EachPlayerSacrifices{Match: effects.Nonland(), Label: "a nonland permanent", Keyed: unleashTheFluxSacrificed}.Apply(ctx)
}

// unleashTheFluxSacrificed and unleashTheFluxFlipped are the round's two
// continuations, registered in init because each names the other.
var (
	unleashTheFluxSacrificed effects.EdictThen
	unleashTheFluxFlipped    game.CoinFlipThen
)

func init() {
	unleashTheFluxSacrificed = effects.RegisterEdictThen("edict/unleash-the-flux", func(ctx *effects.Context, _ game.PromptedSacrifices) error {
		ctx.Game.FlipCoinForEffect(game.CoinFlipSpec{
			Flipper:  ctx.Controller(),
			Source:   ctx.Item.SourceCardID,
			Question: "Unleash the Flux — call the coin flip. If you lose, each player sacrifices a nonland permanent again.",
			ThenKey:  unleashTheFluxFlipped,
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	})
	unleashTheFluxFlipped = effects.CoinFlipThen("coin-flip/unleash-the-flux", func(ctx *effects.Context, r game.CoinFlipped) error {
		if effects.WonFirstFlip(r) {
			return nil
		}
		return unleashTheFluxRound(ctx)
	})
}
