package cardsap

import (
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Auntie Ant, Ant Auntie — Legendary Creature — Goblin Warlock {3}{R}{R}, 7/7
// (Unknown Event playtest, S82 GAP8 g047, S8-29, #6479):
//
//	"When Auntie Ant enters, multiblight 4. (Distribute four -1/-1 counters
//	 among creatures you control.)
//	 Whenever Auntie Ant attacks, for each creature you control, you may
//	 remove a counter from it. Create a 1/1 green Insect creature token for
//	 each counter removed this way."
//
// Multiblight is the reminder text's instruction: the four counters are
// distributed as the trigger resolves among the creatures you control then
// (Auntie Ant included), not targeted. It is asked as four keyed picks of a
// creature, each counter one pick, so any split of four is reachable; the
// picks are made first and the counters are then put on, one placement per
// creature chosen, by you. With no creature, nothing happens.
//
// The attack trigger walks the creatures you control as it resolves, one
// question each for a creature that has a counter: keep its counters, or
// remove one counter of a kind it has. Then one Insect for each counter
// removed. A creature that has left by its turn is skipped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f00656a7-9684-4538-bc76-18e08c2fd465",
		Name:         "Auntie Ant, Ant Auntie",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Auntie Ant — multiblight 4 (distribute four -1/-1 counters among creatures you control)",
				func(g *game.Game, item *game.StackItem) error {
					return auntieAntBlightAsk(effects.NewContext(g, item), 4, nil)
				}),
			effects.WheneverThisAttacks("Auntie Ant — for each creature you control, you may remove a counter from it; create an Insect for each counter removed",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() {
							ids = append(ids, c.InstanceID)
						}
					}
					return auntieAntRemoveAsk(ctx, ids, 0)
				}),
		},
	})
}

// auntieAntBlightAsk asks for the next of `left` counters; `picked` are
// the creatures chosen so far, one entry per counter.
func auntieAntBlightAsk(ctx *effects.Context, left int, picked []uuid.UUID) error {
	var opts []game.ChoiceOption
	if left > 0 {
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.Controller == ctx.Controller() && c.IsCreature() {
				opts = append(opts, game.ChoiceOption{Label: c.PublicName(), Cards: []uuid.UUID{c.InstanceID}})
			}
		}
	}
	if len(opts) == 0 {
		return auntieAntBlightPut(ctx, picked)
	}
	return effects.PickOption{
		Question: fmt.Sprintf("Auntie Ant — multiblight: choose a creature you control to get a -1/-1 counter (%d of 4)", 5-left),
		Options:  opts,
		ThenKey:  auntieAntBlightPicked,
		Carry:    picked,
		Nums:     []int{left - 1},
	}.Apply(ctx)
}

// auntieAntBlightPicked records one pick and asks for the next. An on-disk
// key: never renamed, never reused. Set in init: it names itself.
var auntieAntBlightPicked game.OptionPickThen

func init() {
	auntieAntBlightPicked = effects.OptionPickThen("option-pick/auntie-ant-multiblight", func(ctx *effects.Context, r game.OptionPicked) error {
		picked := slices.Clone(r.Carry)
		left := 0
		if len(r.Nums) > 0 {
			left = r.Nums[0]
		}
		if r.Option == nil || len(r.Option.Cards) == 0 {
			return auntieAntBlightPut(ctx, picked)
		}
		return auntieAntBlightAsk(ctx, left, append(picked, r.Option.Cards[0]))
	})
}

// auntieAntBlightPut puts the distributed counters on, one placement per
// creature still on the battlefield.
func auntieAntBlightPut(ctx *effects.Context, picked []uuid.UUID) error {
	n := map[uuid.UUID]int{}
	var order []uuid.UUID
	for _, id := range picked {
		if n[id] == 0 {
			order = append(order, id)
		}
		n[id]++
	}
	for _, id := range order {
		if !effects.OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (effects.AddCounter{Target: id, Kind: game.CounterMinusOne, N: n[id]}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// auntieAntRemoveAsk asks about the first of `ids` that still has a counter;
// removed counts the counters taken off so far.
func auntieAntRemoveAsk(ctx *effects.Context, ids []uuid.UUID, removed int) error {
	for i, id := range ids {
		c, ok := effects.BattlefieldCardForEffect(ctx.Game, id)
		if !ok || c.Controller != ctx.Controller() || !c.IsCreature() {
			continue
		}
		var kinds []string
		for k, v := range c.Counters {
			if v > 0 {
				kinds = append(kinds, k)
			}
		}
		if len(kinds) == 0 {
			continue
		}
		slices.Sort(kinds)
		opts := []game.ChoiceOption{{Label: "Keep its counters"}}
		for _, k := range kinds {
			opts = append(opts, game.ChoiceOption{Label: "Remove a " + k + " counter", Cards: []uuid.UUID{id}})
		}
		return effects.PickOption{
			Question: "Auntie Ant — remove a counter from " + c.PublicName() + "?",
			Options:  opts,
			ThenKey:  auntieAntRemovePicked,
			Carry:    slices.Clone(ids[i+1:]),
			Words:    kinds,
			Nums:     []int{removed},
		}.Apply(ctx)
	}
	if removed == 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: removed}.Apply(ctx)
}

// auntieAntRemovePicked removes the chosen counter and asks about the next
// creature. An on-disk key: never renamed, never reused. Set in init: it
// names itself.
var auntieAntRemovePicked game.OptionPickThen

func init() {
	auntieAntRemovePicked = effects.OptionPickThen("option-pick/auntie-ant-remove-counter", func(ctx *effects.Context, r game.OptionPicked) error {
		removed := 0
		if len(r.Nums) > 0 {
			removed = r.Nums[0]
		}
		if r.Option != nil && len(r.Option.Cards) > 0 && r.Index >= 1 && r.Index-1 < len(r.Words) {
			id, kind := r.Option.Cards[0], r.Words[r.Index-1]
			if c, ok := effects.BattlefieldCardForEffect(ctx.Game, id); ok && c.Counters[kind] > 0 {
				if err := (effects.AddCounter{Target: id, Kind: kind, N: -1}).Apply(ctx); err != nil {
					return err
				}
				removed++
			}
		}
		return auntieAntRemoveAsk(ctx, r.Carry, removed)
	})
}
