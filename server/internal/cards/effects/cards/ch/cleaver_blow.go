package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cleaver Blow — Instant {1}{B} (Mystery Booster 2 playtest, S82 seam
// S10-15, #6479):
//
//	"Multicleave {1} (You may pay an additional {1} any number of times
//	 as you cast this spell. For each time you do, choose a paired set of
//	 square brackets and remove the words in between.)
//	 Destroy target [nonblack] creature [with mana value 3 or less] [an
//	 opponent controls]. You [and its controller each] draw a card [and
//	 lose 2 life]. Create a [tapped] 1/1 white Spirit creature token with
//	 flying."
//
// Each bracket is one optional {1} cost (paying it removes that
// bracket), so a cast pays from none to all six. The three brackets in
// the target clause rewrite it together: game.PaidSetTargets carries one
// clause per combination of them (eight), read at announce, at the CR
// 608.2b re-check and by the view. The other three are read at
// resolution by key. "Its controller" is the creature's controller as it
// last existed (CR 608.2h); when that is the caster, "you and its
// controller each" is one player, who draws once.
//
// No simplification.
func init() {
	costs := []game.AdditionalCost{
		multicleaveBracket(cleaverBlowNonblack, "nonblack"),
		multicleaveBracket(cleaverBlowManaValue, "with mana value 3 or less"),
		multicleaveBracket(cleaverBlowOpponent, "an opponent controls"),
		multicleaveBracket(cleaverBlowController, "and its controller each"),
		multicleaveBracket(cleaverBlowLife, "and lose 2 life"),
		multicleaveBracket(cleaverBlowTapped, "tapped"),
	}
	table := &game.PaidSetTargets{Costs: []int{0, 1, 2}}
	for mask := 0; mask < 8; mask++ {
		table.Specs = append(table.Specs, cleaverBlowClause(mask))
	}
	costs[0].TargetsByPaidSet = table
	effects.Register(effects.Spec{
		OracleID:      "fd92bb50-de99-4f07-ad61-defc4b68515c",
		Name:          "Cleaver Blow",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerRemove, Tokens: 1},
		Targets:       cleaverBlowClause(0),
		OptionalCosts: costs,
		OnResolve:     cleaverBlowResolve,
	})
}

const (
	cleaverBlowNonblack   = "multicleave-nonblack"
	cleaverBlowManaValue  = "multicleave-mana-value"
	cleaverBlowOpponent   = "multicleave-opponent"
	cleaverBlowController = "multicleave-controller"
	cleaverBlowLife       = "multicleave-life"
	cleaverBlowTapped     = "multicleave-tapped"
)

// multicleaveBracket is one "Multicleave {1}" payment that removes the
// bracket `words`.
func multicleaveBracket(key, words string) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      key,
		ManaCost: "{1}",
		Label:    "Multicleave {1}: remove [" + words + "]",
	}
}

// cleaverBlowClause is the target clause with the brackets in `mask`
// removed: bit 0 [nonblack], bit 1 [with mana value 3 or less], bit 2
// [an opponent controls].
func cleaverBlowClause(mask int) *game.TargetSpec {
	label := "target"
	var preds []effects.CardPredicate
	if mask&1 == 0 {
		label += " nonblack"
		preds = append(preds, effects.NonBlack())
	}
	label += " creature"
	if mask&2 == 0 {
		label += " with mana value 3 or less"
		preds = append(preds, effects.ManaValueLE(3))
	}
	if mask&4 == 0 {
		label += " an opponent controls"
		preds = append(preds, effects.OpponentControls())
	}
	return effects.TargetCreature(label, preds...)
}

func cleaverBlowResolve(item *game.StackItem, ctx *effects.Context) error {
	t, ok := effects.FirstTargetCard(item)
	if !ok {
		return nil
	}
	// "Its controller" is the creature's controller as the spell
	// resolves, carried past the destroy (CR 608.2h), which the rest of
	// the text follows whether or not the creature was destroyed.
	tail := ctx.ItemTail(cleaverBlowRest)
	// The three brackets read after the destroy ride the tail, which
	// does not see the spell's payment: 1 when that bracket was removed.
	for _, key := range []string{cleaverBlowController, cleaverBlowLife, cleaverBlowTapped} {
		tail.Nums = append(tail.Nums, min(ctx.OptionalCostTimes(key), 1))
	}
	if c, ok := ctx.Game.LookupCardForEffect(t.ID); ok {
		tail.Carry = []uuid.UUID{c.Controller}
	}
	return ctx.Game.DestroyPermanentsKeyedForEffect([]uuid.UUID{t.ID}, tail)
}

// cleaverBlowRest is everything after the destroy: the draws, the life
// loss and the Spirit, each read off the brackets paid. An on-disk key:
// never renamed, never reused.
var cleaverBlowRest = effects.CardTail("then/cleaver-blow-draw-lose-spirit", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Nums) < 3 {
		return nil
	}
	removed := func(i int) bool { return o.Tail.Nums[i] > 0 }
	you := ctx.Controller()
	players := []uuid.UUID{you}
	if !removed(0) && len(o.Tail.Carry) > 0 {
		if its := o.Tail.Carry[0]; its != uuid.Nil && its != you {
			players = append(players, its)
		}
	}
	for _, p := range players {
		if err := (effects.DrawCards{Player: p, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	if !removed(1) {
		if err := ctx.Game.LoseLifeEachKeyedForEffect(ctx.Source(), players, 2, game.KeyedTail{}); err != nil {
			return err
		}
	}
	entry := game.TokenEntryOptions{Tapped: !removed(2)}
	_, err := ctx.Game.CreateTokensForEffect(you, ctx.TextToken(effects.TokenCard("1/1 white Spirit with flying")), 1, entry)
	return err
})
