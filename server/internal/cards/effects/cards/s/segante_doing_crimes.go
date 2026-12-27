package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Segante, Doing Crimes — Legendary Creature — Human Wizard {2}{B}{G}, 3/3
// (Unknown Event playtest, gap7 f046, #6479):
//
//	"{X}{B}{G}: Target creature an opponent controls gets -X/-X until end of
//	 turn. Another target creature you control gets +X/+X until end of turn.
//	 Activate only as a sorcery.
//	 At the beginning of your end step, target player gains life equal to the
//	 total amount of life lost by your opponents this turn. If a player other
//	 than you gains life this way, draw a card."
//
// The activated ability has two target clauses and an announced X; each half
// is read as it resolves and one whose target is gone does nothing
// (CR 608.2b). The life is the sum of the life each opponent lost this turn
// (the turn tally: loss and damage), read as the trigger resolves. A player
// other than you "gains life this way" only when they really gain some, so a
// total of 0 draws nothing; the draw is the trigger's controller's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "88b3c559-e361-4b92-bf95-1a095c33e323",
		Name:         "Segante, Doing Crimes",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:        "{X}{B}{G}: Target creature an opponent controls gets -X/-X until end of turn. Another target creature you control gets +X/+X until end of turn. Activate only as a sorcery.",
			Cost:         effects.ManaCost("{X}{B}{G}"),
			SorcerySpeed: true,
			Purpose:      effects.ForTargets(effects.HarmUntilEOT(0, 0, 0), effects.PumpXUntilEOT(1)),
			Targets: effects.Clauses(
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
				effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl()))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				if x <= 0 {
					return nil
				}
				if t, ok := ctx.ClauseTarget(0); ok {
					if err := (effects.BoostUntilEOT{Target: t.ID, Power: -x, Toughness: -x, Label: "Segante, Doing Crimes — -X/-X"}).Apply(ctx); err != nil {
						return err
					}
				}
				if t, ok := ctx.ClauseTarget(1); ok {
					return effects.BoostUntilEOT{Target: t.ID, Power: x, Toughness: x, Label: "Segante, Doing Crimes — +X/+X"}.Apply(ctx)
				}
				return nil
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourEndStep("Segante, Doing Crimes — target player gains life equal to the total amount of life lost by your opponents this turn; if a player other than you gains life this way, draw a card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					who, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					n := effects.OpponentLifeLostThisTurn(g, ctx.Controller())
					if n <= 0 {
						return nil
					}
					if err := (effects.GainLife{Player: who, Amount: n}).Apply(ctx); err != nil {
						return err
					}
					if g.IsOpponent(ctx.Controller(), who) {
						return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
					}
					return nil
				}), effects.TargetPlayer("target player")),
		},
	})
}
