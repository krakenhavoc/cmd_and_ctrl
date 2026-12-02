package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Processing Plant — Land — Ulamog's Power-Plant (Mystery Booster 2
// playtest, #5465):
//
//	"Processing Plant enters the battlefield tapped.
//	 When Processing Plant enters the battlefield, you may put a card an
//	 opponent owns from exile into that player's graveyard. If you do, untap
//	 Processing Plant. Otherwise, exile the top card of each opponent's
//	 library.
//	 {T}: Add {W}, {U}, {B}, or {C}."
//
// The processing is Mind Raker's (an opponent-owned card in exile goes to its
// owner's graveyard), with the "Otherwise" branch run whenever no card got
// there: nothing to process, a declined "you may", or a replacement that sent
// the card elsewhere (CR 608.2c). The untap reaches only the land that
// entered (CR 400.7). Exiling the top card of a library is not a mill.
//
// No simplification.
func init() {
	const name = "Processing Plant"
	effects.Register(effects.Spec{
		OracleID:     "d48c87ee-8bc0-4a50-b38f-5653e491c66c",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.Seam6FWhenThisEntersMayProcessElse(name, "processing-plant",
				"untap Processing Plant", "exile the top card of each opponent's library",
				func(ctx *effects.Context) error {
					return effects.UntapThisPermanentEffect(ctx.Game, ctx.Item)
				},
				func(ctx *effects.Context) error {
					for _, opp := range ctx.Opponents() {
						if err := (effects.MillToZone{Player: opp, N: 1, To: game.ZoneExile}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|C}",
			Label:    "Add {W}, {U}, {B}, or {C}",
		}},
	})
}
