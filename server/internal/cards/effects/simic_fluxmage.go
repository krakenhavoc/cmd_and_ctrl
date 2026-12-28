package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// Simic Fluxmage — Creature — Merfolk Wizard {2}{U}, 1/2:
//
//	"Evolve (Whenever a creature you control enters, if that creature
//	 has greater power or toughness than this creature, put a +1/+1
//	 counter on this creature.)
//	 {1}{U}, {T}: Move a +1/+1 counter from this creature onto target
//	 creature."
//
// CR 122.5: moving a counter is removing it from the first object and
// putting it on the second, and if either can't be done neither is. So
// the Fluxmage must still be this object (CR 400.7) and still have a
// +1/+1 counter when the ability resolves, and the counter is removed
// only once the placement on the target has actually landed — a target
// that left, or that can't have counters put on it, keeps the counter
// on the Fluxmage. The placement goes through the ordinary counter
// window, so a Hardened Scales on the target's side adds one. Evolve
// is the engine's keyword trigger (game/evolve.go, #1805).
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:        "68af451d-82f9-4c78-8bb1-36503e3f2e34",
		Name:            "Simic Fluxmage",
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{game.KeywordEvolve},
		Activated: []ActivatedAbility{{
			Label:   "{1}{U}, {T}: Move a +1/+1 counter from this creature onto target creature.",
			Cost:    Plus(ManaCost("{1}{U}"), TapCost()),
			Targets: Beneficial(TargetCreature("target creature")),
			Effect:  SimicFluxmageMove,
		}},
	})
}

// simicFluxmageMove is the move: place one +1/+1 counter on the target,
// then, if it landed, take one off the Fluxmage.
func SimicFluxmageMove(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	targets := ctx.LegalTargets()
	if len(targets) == 0 || SourceIsNewObject(g, item) {
		return nil
	}
	self, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || !OnBattlefield(g, item.SourceCardID) || self.Counters[game.CounterPlusOne] <= 0 {
		return nil
	}
	then := ctx.Tail(simicFluxmageTakeOne)
	return g.AddCounterByKeyedForEffect(item.Controller, targets[0].ID, game.CounterPlusOne, 1, then)
}

// simicFluxmageTakeOne is "remove a +1/+1 counter from this creature", if the
// one onto the target landed (the outcome's Amount). An on-disk key: never
// renamed, never reused.
var simicFluxmageTakeOne = game.RegisterTail("simic-fluxmage/take-one", func(g *game.Game, o game.TailOutcome) error {
	if o.Amount <= 0 {
		return nil
	}
	return g.AddCounterForEffect(o.Tail.Source, game.CounterPlusOne, -1)
})
