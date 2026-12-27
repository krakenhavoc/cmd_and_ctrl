package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Omnath, Locus of Creation — Legendary Creature — Elemental {R}{G}{W}{U},
// 4/4:
//
//	"When Omnath enters, draw a card.
//	 Landfall — Whenever a land you control enters, you gain 4 life if this is
//	 the first time this ability has resolved this turn. If it's the second
//	 time, add {R}{G}{W}{U}. If it's the third time, Omnath deals 4 damage to
//	 each opponent and each planeswalker you don't control."
//
// The count is Elrond's: the per-turn tally of this Omnath's resolutions of
// this ability (Game.ResolvedThisTurn), which includes the one resolving, per
// object (CR 400.7), so an Omnath that left and came back starts again. Each
// resolution does exactly one of the three; a fourth or later does nothing. The
// third deals its 4 damage as one instruction (CR 120) to every opponent and
// every planeswalker its controller doesn't control, Omnath being the source
// whether or not it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd133d30-51ff-4114-a7d7-029345f0f0d7",
		Name:         "Omnath, Locus of Creation",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Omnath, Locus of Creation — draw a card", effects.Do(effects.DrawCards{N: 1})),
			effects.Landfall(omnathCreationLabel, omnathCreationLandfall),
		},
	})
}

const omnathCreationLabel = "Omnath, Locus of Creation — gain 4 life the first time this resolves each turn; add {R}{G}{W}{U} the second; 4 damage to each opponent and each planeswalker you don't control the third (landfall)"

// omnathCreationLandfall is a Do so the trigger-order check can read
// the first two resolutions (#8708): 4 life, then {R}{G}{W}{U}, through
// the per-turn count of this row's resolutions. The third is a closure
// in Otherwise, so a batch that can reach it still asks.
var omnathCreationLandfall = effects.Do(effects.WhileResolvedAtMost{
	N: 2,
	Then: []effects.Applier{
		effects.If{Cond: effects.CondThisResolution{Nth: 1}, Then: []effects.Applier{effects.GainLife{Amount: 4}}},
		effects.If{Cond: effects.CondThisResolution{Nth: 2}, Then: []effects.Applier{effects.AddMana{Produced: "{R}{G}{W}{U}"}}},
	},
	Otherwise: effects.Instruction(omnathCreationThird),
})

// omnathCreationThird is the third resolution: 4 damage to each
// opponent and each planeswalker you don't control. A fourth does
// nothing.
func omnathCreationThird(ctx *effects.Context) error {
	g, item := ctx.Game, ctx.Item
	if g.ResolvedThisTurn(item.SourceCardID, omnathCreationLabel) != 3 {
		return nil
	}
	var targets []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsPlaneswalker() && c.Controller != ctx.Controller() {
			targets = append(targets, c)
		}
	}
	return g.DamageInstanceForEffect(func() error {
		for _, opp := range ctx.Opponents() {
			if err := (effects.DealDamage{Source: item.SourceCardID, Target: opp, Amount: 4}).Apply(ctx); err != nil {
				return err
			}
		}
		for _, c := range targets {
			if err := (effects.DealDamage{Source: item.SourceCardID, Target: c.InstanceID, Amount: 4}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
