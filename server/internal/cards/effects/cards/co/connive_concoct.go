package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Connive // Concoct — split card, oracle 6e07e7ae-1bb7-4831-adb9-a5e71b7d79e3:
//
//	Connive {2}{U/B}{U/B} Sorcery: "Gain control of target creature with
//	 power 2 or less."
//	Concoct {3}{U}{B} Sorcery: "Surveil 3, then return a creature card from
//	 your graveyard to the battlefield."
//
// Two specs, Concoct under "<oracle_id>#1" as Dusk // Dawn is.
//
// Connive is Entrancing Melody's control change: no stated duration, so it
// lasts until the game ends (CR 611.2a); "power 2 or less" is judged at
// announce and again as the spell resolves (CR 608.2b).
//
// Concoct's pick is not targeted and is made after the surveil has put its
// cards into the graveyard (Surveil.ThenTail), so a creature card just
// surveilled away is on offer. It is mandatory (Min 1, Max 1) and the
// creature enters untapped under the caster's control.
//
// No simplification.
func init() {
	const oracle = "6e07e7ae-1bb7-4831-adb9-a5e71b7d79e3"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Connive",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Steals: true}, // #7782: its pick is taken for good, so a pick of its own does nothing
		Targets:      effects.TargetCreature("target creature with power 2 or less", effects.PowerLE(2)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if err := (effects.GainControl{
					Target:     t.ID,
					Controller: item.Controller,
					Duration:   game.IndefiniteDuration(),
					Label:      "Connive — gain control (no stated duration)",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Concoct",
		Purpose:      game.Purpose{SurveilsThenReturnsCreature: true},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.Surveil{Player: item.Controller, N: 3, ThenTail: ctx.ItemTail(cmdr2S39ConcoctReturn)}.Apply(ctx)
		},
	})
}

// cmdr2S39ConcoctReturn is "then return a creature card from your graveyard
// to the battlefield". An on-disk key: never renamed, never reused.
var cmdr2S39ConcoctReturn = effects.CardTail("cmdr2-s39/concoct-return", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.ReturnChosenFromGraveyard{
		Question: "Concoct — return a creature card from your graveyard to the battlefield",
		Match:    game.Card.IsCreature,
		Min:      1,
		Max:      1,
	}.Apply(ctx)
})
