package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thorna and Twigtooth — Legendary Creature — Giant Treefolk {1}{R}{W}{B},
// 6/7 (Alchemy: Eldraine, S82 gap8 g004, #6479):
//
//	"Thorna and Twigtooth enters with two -1/-1 counters on it.
//	 Whenever Thorna and Twigtooth attacks, remove all counters from target
//	 creature you control. Each opponent loses X life, you gain X life, and the
//	 topmost creature card in your library perpetually gets +X/+X, where X is
//	 the number of counters removed this way."
//
// X is the number of counters that really came off the target (the difference
// between its counters before and after, so a counter a replacement kept on is
// not counted), all kinds together, read as the ability resolves. The target is
// chosen on attack and rechecked as it resolves (CR 608.2b): with no legal
// target the ability does nothing. The perpetual change lands on the top
// creature card of the controller's library only, and none is made when the
// library has no creature card or X is 0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "302be741-0bf0-4fe7-817f-6a3f3511c28e",
		Name:         "Thorna and Twigtooth",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterMinusOne, 2, "Thorna and Twigtooth: enters with two -1/-1 counters on it"),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisAttacks("Thorna and Twigtooth — remove all counters from target creature you control; each opponent loses X life, you gain X life, and the topmost creature card in your library perpetually gets +X/+X",
				thornaAndTwigtoothDrain),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}

func thornaAndTwigtoothDrain(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	total := func() int {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return 0
		}
		n := 0
		for _, v := range c.Counters {
			if v > 0 {
				n += v
			}
		}
		return n
	}
	before := total()
	if err := effects.RemoveEveryCounterFrom(ctx, id); err != nil {
		return err
	}
	x := before - total()
	if x <= 0 {
		return nil
	}
	if err := effects.EachOpponentLosesLifeNow(g, item, x); err != nil {
		return err
	}
	if err := (effects.GainLife{Amount: x}).Apply(ctx); err != nil {
		return err
	}
	p := g.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Library == nil {
		return nil
	}
	for i := len(p.Library.Cards) - 1; i >= 0; i-- {
		if c := p.Library.Cards[i]; c.IsCreature() {
			return effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.ModifyPTMod(x, x))
		}
	}
	return nil
}
