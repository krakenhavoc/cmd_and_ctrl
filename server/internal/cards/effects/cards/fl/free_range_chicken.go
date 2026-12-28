package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Free-Range Chicken — Creature — Bird {3}{G}, 3/3 (Unstable, S82 gap7
// batch f022):
//
//	"{1}{G}: Roll two six-sided dice. If both results are the same, this
//	 creature gets +X/+X until end of turn, where X is that result. If the
//	 total of those results is equal to any other total you have rolled
//	 this turn for this ability, sacrifice it. (For example, if you roll
//	 two 3s, it gets +3/+3. If you roll a 4 and a 2 for this ability later
//	 that turn, sacrifice it.)"
//
// "This ability" is this Chicken's own activations: the totals are read off
// the dice this object rolled this turn (each activation is one batch of
// kept dice, CR 706.6 leaves ignored ones out), and the roll that just
// finished is the latest batch. Both parts are checked on the same roll: a
// pair of 3s that follows an earlier 6 both grows the Chicken and
// sacrifices it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e2177cdd-da89-4f7d-a161-788fa33451f9",
		Name:         "Free-Range Chicken",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}: Roll two six-sided dice. If both results are the same, this creature gets +X/+X until end of turn; sacrifice it if the total repeats this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{1}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 2, Then: freeRangeChickenRolled}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

var freeRangeChickenRolled = effects.CardTail("dice/free-range-chicken", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) < 2 {
		return nil
	}
	self := ctx.Source()
	chicken, ok := effects.BattlefieldCardForEffect(ctx.Game, self)
	if !ok {
		return nil
	}
	total := 0
	for _, r := range o.Rolls {
		total += r
	}
	if o.Rolls[0] == o.Rolls[1] {
		if err := (effects.BoostUntilEOT{Target: self, Power: o.Rolls[0], Toughness: o.Rolls[0], Label: "Free-Range Chicken — +X/+X until end of turn"}).Apply(ctx); err != nil {
			return err
		}
	}
	// The other totals this Chicken's ability rolled this turn: one batch
	// per activation, the latest being this roll.
	byBatch := map[uint64]int{}
	var latest uint64
	for _, ev := range effects.EventsOfPermanentThisTurn(ctx.Game, effects.ObjectRefOf(&chicken)) {
		if ev.Kind != game.EventRollDie || ev.Source != self || ev.Actor != ctx.Controller() || ev.PlanarFace != "" {
			continue
		}
		byBatch[ev.BatchSeq] += ev.RollResult()
		if ev.BatchSeq > latest {
			latest = ev.BatchSeq
		}
	}
	for batch, t := range byBatch {
		if batch != latest && t == total {
			return effects.SacrificePermanent{Target: self}.Apply(ctx)
		}
	}
	return nil
})
