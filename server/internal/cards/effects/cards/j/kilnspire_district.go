package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kilnspire District — Plane — Ravnica (Planechase Anthology, S82 gap7, #6479):
//
//	"When you planeswalk to Kilnspire District and at the beginning of your first
//	 main phase, put a charge counter on Kilnspire District, then add {R} for
//	 each charge counter on it.
//	 Whenever chaos ensues, you may pay {X}. If you do, Kilnspire District deals
//	 X damage to any target."
//
// A plane (ADR 0216 §6). The first ability is one ability with two conditions
// (the planeswalk, CR 901.11b, and the planar controller's precombat main phase):
// the counter lands on the face-up plane itself (Pompeii's shape), then the
// planar controller adds that many {R}, which lasts the rest of the step
// (CR 106.4). The chaos ability (CR 311.7) asks the planar controller for X as
// it resolves and deals that much damage from the plane to the target, which is
// judged again on resolution (CR 608.2b).
//
// No simplification.
func init() {
	counters := effects.OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventBeginPrecombatMain}, youPlaneswalkedToThisOrYourMain,
		"Kilnspire District — put a charge counter on it, then add {R} for each charge counter on it",
		func(g *game.Game, item *game.StackItem) error {
			n, ok := g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, kilnspireCharge, 1)
			if !ok {
				return nil
			}
			return effects.AddMana{Amount: effects.ManaN(n, "R")}.Apply(effects.NewContext(g, item))
		})
	effects.Register(effects.Spec{
		OracleID:     "fc650404-991c-4639-b311-c35df81a254a",
		Name:         "Kilnspire District",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			counters,
			effects.Targeting(effects.WheneverChaosEnsues("Kilnspire District — you may pay {X}; if you do, it deals X damage to any target",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPayX{
						Cost:  "{X}",
						Label: "Kilnspire District",
						Buys:  "deal X damage to the target",
						Unit:  game.PayAmountDamage,
						Then:  kilnspireDistrictPaid,
					}.Apply(effects.NewContext(g, item))
				}), effects.TargetAny()),
		},
	})
}

const kilnspireCharge = "charge"

// youPlaneswalkedToThisOrYourMain is "when you planeswalk to ~" or the planar
// controller's precombat main phase.
func youPlaneswalkedToThisOrYourMain(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventPlaneswalkTo:
		return ev.CardID == source.InstanceID && ev.Actor == source.Controller
	case game.EventBeginPrecombatMain:
		return effects.ByYou(ev, source, lki, g)
	}
	return false
}

var kilnspireDistrictPaid = effects.PayUnlessBranches("pay-unless/kilnspire-district-damage",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		t, ok := effects.FirstLegalTarget(ctx)
		if !ok || r.Number <= 0 {
			return nil
		}
		return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: r.Number}.Apply(ctx)
	}, nil)
