package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Cytoshaper — Creature — Phyrexian Mutant Snake {2}{G}, 3/3
// (Unknown Event, S82 gap7 f066, #6479):
//
//	"When Phyrexian Cytoshaper enters the battlefield, incubate 1.
//	 Incubator tokens you control have artifact evolve. (Whenever a creature
//	 enters the battlefield under your control with greater power or toughness
//	 that the number of +1/+1 counters on that token, put a +1/+1 counter on
//	 that token.)"
//
// The evolve keyword compares with the evolving permanent's own power and
// toughness, and a noncreature never evolves (CR 702.100c), so the grant is a
// bundle with its own trigger: an entering creature is compared with the
// number of +1/+1 counters on the Incubator, as the card's reminder text says.
// The comparison is made as the creature enters and again as the trigger
// resolves (CR 603.4); the entered creature is read as it last existed.
//
// No simplification.
func init() {
	const bundle = "phyrexian-cytoshaper/artifact-evolve"
	incubators := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsToken() && target.Controller == source.Controller && target.HasSubtype("Incubator")
	}
	evolve := effects.WheneverAnotherCreatureEntersUnderYourControl("Artifact evolve — put a +1/+1 counter on this token", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		if g.AbilitySourceIsNewObjectForEffect(item) {
			return nil
		}
		self, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || !g.Battlefield.Contains(item.SourceCardID) {
			return nil
		}
		entered, ok := ctx.TriggeringPermanent()
		if !ok {
			return nil
		}
		counters := self.Counters[game.CounterPlusOne]
		if entered.Power <= counters && entered.Toughness <= counters {
			return nil
		}
		return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
	})
	inner := evolve.AppliesTo
	evolve.AppliesTo = func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		if !inner(ev, source, ch, g) {
			return false
		}
		entered, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return false
		}
		eff := entered.Effective()
		counters := source.Counters[game.CounterPlusOne]
		return eff.Power > counters || eff.Toughness > counters
	}
	effects.Register(effects.Spec{
		OracleID:     "aff48a5e-a4ef-434b-90b9-c96a44a94b8d",
		Name:         "Phyrexian Cytoshaper",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       bundle,
			Text:      "Artifact evolve (Whenever a creature enters under your control with greater power or toughness than the number of +1/+1 counters on this token, put a +1/+1 counter on it.)",
			Triggered: []game.TriggeredAbility{evolve},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Phyrexian Cytoshaper — incubate 1", effects.Do(effects.Incubate{N: 1})),
		},
		Static: []game.StaticAbility{effects.GrantAbilities(incubators, bundle)},
	})
}
