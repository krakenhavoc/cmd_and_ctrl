package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Acornelia, Fashionable Filcher — Legendary Creature — Squirrel {3}{B},
// 3/3 (Unfinity, S82 GAP9 h013, seam S9-06):
//
//	"Whenever you cast a spell with a squirrel in its art, you get {A}
//	 (an acorn counter).
//	 Whenever a Squirrel you control enters or dies, you get {A}.
//	 {2}{B}, Pay X {A}: Target creature gets -X/-X until end of turn.
//	 {G}, Pay X {A}: Target creature gets +X/+X until end of turn."
//
// {A} is an acorn counter on the PLAYER (effects.CounterAcorn), given through the
// ADR 0056 window like energy. "A squirrel in its art" reads the spell's
// Tagger slug "squirrel" (S7-31); an artwork whose contents are not known
// does not trigger it. "A Squirrel you control" is the creature type, and
// Acornelia herself is one: she gets you {A} as she enters and as she dies.
// "Pay X {A}" is PayXPlayerCounters: X is announced with the activation and
// may not exceed your acorn counters (CR 118.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c4edcdc0-91de-410c-95dd-219efcef692a",
		Name:         "Acornelia, Fashionable Filcher",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastASpellWithArt("squirrel"),
				"Acornelia, Fashionable Filcher — you get {A}", effects.Do(effects.GetPlayerCounters{Kind: effects.CounterAcorn, N: 1})),
			effects.OnAny([]game.EventKind{game.EventETB, game.EventLTB}, effects.ASubtypeYouControlEnteredOrDied("Squirrel"),
				"Acornelia, Fashionable Filcher — you get {A}", effects.Do(effects.GetPlayerCounters{Kind: effects.CounterAcorn, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}, Pay X {A}: Target creature gets -X/-X until end of turn.",
			Purpose: effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.ManaCost("{2}{B}"), effects.PayXPlayerCounters(effects.CounterAcorn)),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				return effects.VsPumpTheTarget(ctx, -x, -x, "Acornelia, Fashionable Filcher — -X/-X")
			},
		}, {
			Label:   "{G}, Pay X {A}: Target creature gets +X/+X until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.PayXPlayerCounters(effects.CounterAcorn)),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				return effects.VsPumpTheTarget(ctx, x, x, "Acornelia, Fashionable Filcher — +X/+X")
			},
		}},
	})
}
