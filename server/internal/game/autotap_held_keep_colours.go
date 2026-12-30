package game

import (
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// autotap_held_keep_colours.go — tap78, #8987. A plan can tap the right
// sources and still float the wrong colour, which strands a held card the
// same taps could have kept. Two choices made that colour, and neither read the
// held cards:
//
//  1. The pool's generic spend (SpendPreserveColors): colourless, then
//     W U B R G. Selesnya Sanctuary and Dimir Aqueduct paid a {2}{U} with
//     {W}{B} and floated the {G}, where {G}{W} floats the {B} a held {1}{B}
//     needs and Boros Garrison pays its {1}.
//  2. The executor's pick for mana the cost books no colour for: a filter
//     land's second mana, an any-colour source paying generic. Plains
//     funding Fetid Heath for a {B} made {W}{B} and floated the {W}; making
//     {B}{B} keeps the held {1}{B} castable with Azorius Chancery.
//
// An auto-paid cast now names the colours its controller's held cards
// need: spendWish.keep, the coloured pips of each held card the player can
// cast in this step (heldCard.now), the most any one of them asks for of
// each colour. The pool's generic pass spends those colours last
// (spendGenericKeeping), and the executor's free pick makes one of them
// when the source offers it (keepPick).
//
// ORDERING ONLY, under #761's and #3853's contract: the coloured pass is
// untouched and the generic pass walks every run either way, so a cost is
// payable exactly when it was (attemptSpend). The executor changes a
// colour only for mana that pays no still-unpaid coloured requirement and
// funds no costed entry, so the plan pays what it paid. Manual payment is
// untouched: only a cast sent with AutoTap names the held cards.

// keepFromHeld is the most of each colour (W U B R G) that any one held
// card the player can cast in this step asks for (heldCardsFor), by its
// coloured pips.
//
// tap126 (#10283): a two-colour hybrid pip ({W/U}) counts toward each of
// its colours. It used to be left out because either colour pays it, but
// that holds only while the other colour is still to be had: Mountain
// funding Rugged Prairie for a {W/U} made {R}{W} and floated the {R}
// beside a held {W/U}, and Simic Growth Chamber and a Mountain paid a
// {1}{G} with the {U}, which strands a held {W/U} the {U} pays. Keeping
// both colours is still ORDERING ONLY: the kept colours are the ones the
// generic pass spends last and the free pick makes first.
func keepFromHeld(held []heldCard) [5]int {
	var keep [5]int
	for _, h := range held {
		if !h.now {
			continue
		}
		var n [5]int
		for _, r := range h.cost.Required {
			if len(r.Options) > 1 && (r.AnyMana || r.HasNumericAlt) {
				continue
			}
			for _, opt := range r.Options {
				if k := strings.Index("WUBRG", opt); len(opt) == 1 && k >= 0 {
					n[k]++
				}
			}
		}
		for k := range keep {
			keep[k] = max(keep[k], n[k])
		}
	}
	return keep
}

// withHeldKeepLocked is ctx with the colours `controller`'s held cards
// need (keepFromHeld) on its wish, for an auto-paid cast. A context
// with no wish (not a cast) is returned as it came, and so is one where
// nothing held asks for a colour.
//
// Caller must hold g.mu.
func (g *Game) withHeldKeepLocked(ctx ManaSpendContext, controller uuid.UUID) ManaSpendContext {
	if ctx.wish == nil {
		return ctx
	}
	held := heldCardsFor(g, controller, ctx.wish.paidID)
	keep, keepC := keepFromHeld(held), keepColourlessFromHeld(held)
	if keep == ([5]int{}) && keepC == 0 {
		return ctx
	}
	w := *ctx.wish
	w.keep = keep
	w.keepC = keepC
	w.remake = remakeColors(g, controller)
	ctx.wish = &w
	return ctx
}

// remakeColors is, for each colour (W U B R G), how many of `controller`'s
// untapped mana sources can make it (spendWish.remake, tap86 #9323).
//
// Caller must hold g.mu.
func remakeColors(g *Game, controller uuid.UUID) [5]int {
	var out [5]int
	for _, s := range gatherSources(g, controller, nil, nil, false) {
		var makes [5]bool
		for _, slot := range s.Slots {
			for _, o := range slot.Options {
				if k := strings.Index("WUBRG", o); len(o) == 1 && k >= 0 {
					makes[k] = true
				}
			}
		}
		for k, m := range makes {
			if m {
				out[k]++
			}
		}
	}
	return out
}

// keepColourlessFromHeld is the most {C} pips any one held card the
// player can cast in this step asks for (tap102, #9822): Eldritch
// Immunity's {C}. Only {C} itself pays such a pip, so the generic pass
// spends that much floating colourless mana last (spendGenericKeeping).
// A hybrid pip is left out, as in keepFromHeld.
func keepColourlessFromHeld(held []heldCard) int {
	most := 0
	for _, h := range held {
		if !h.now {
			continue
		}
		n := 0
		for _, r := range h.cost.Required {
			if len(r.Options) == 1 && r.Options[0] == "C" {
				n++
			}
		}
		most = max(most, n)
	}
	return most
}

// keepColors is the wish's held-card colours, zero with no wish.
func (ctx ManaSpendContext) keepColors() [5]int {
	if ctx.wish == nil {
		return [5]int{}
	}
	return ctx.wish.keep
}

// remakeColors is the wish's remake counts (spendWish.remake), zero with
// no wish.
func (ctx ManaSpendContext) remakeColors() [5]int {
	if ctx.wish == nil {
		return [5]int{}
	}
	return ctx.wish.remake
}

// poolOffersColourChoice reports whether the pool's generic pass has a
// colour to choose: two or more colours floating, colourless counted as
// one of them (tap102, #9822: {C} beside a {W}). Only then is reading the
// held cards worth it.
func poolOffersColourChoice(p ManaPool) bool {
	seen := ""
	for _, tok := range p {
		if (tok.Color != "C" && !isColorSymbol(tok.Color)) || tok.N() == 0 {
			continue
		}
		if seen != "" && seen != tok.Color {
			return true
		}
		seen = tok.Color
	}
	return false
}

// spendGenericKeeping is spendGeneric with the colours in `keep` spent
// last (#8987): up to keep[k] mana of colour k are held back while any
// other mana in `order` can pay, then spent like the rest. Every run is
// walked either way, so how much is paid does not change.
//
// tap86 (#9323): the held-back mana is spent in the order of `remake`,
// the colour more untapped sources can make again first, inside each
// restriction tier. {U}{W} floating beside an Island and a held {W}{U}
// pays a {1} with the {U}: the Island makes it again, and nothing makes
// the {W}. Equal counts keep `order`.
//
// `kept` is the colours the payer's pool rules keep (#9877): each pass
// spends them after the mana that empties (spendGenericLasting), and
// among the held-back runs that beats `remake` (tap118): mana lost at
// the step's end is a sure loss, a source's next tap only a likely one.
//
// `keepC` is the floating {C} the held cards need (tap102, #9822), held
// back the same way, so a {1} paid beside a floating {W} leaves the {C}
// for a held Eldritch Immunity.
func spendGenericKeeping(pool ManaPool, used []int, order []int, need int, keep [5]int, keepC int, remake [5]int, kept *stepEndKeep) int {
	if need <= 0 || (keep == ([5]int{}) && keepC <= 0) {
		return spendGenericLasting(pool, used, order, need, kept)
	}
	held := make([]int, len(pool))
	for k, n := range append(keep[:], keepC) {
		color := "WUBRGC"[k : k+1]
		for j := len(order) - 1; j >= 0 && n > 0; j-- {
			i := order[j]
			if pool[i].Color != color || pool[i].noGeneric() {
				continue
			}
			t := min(n, pool[i].N()-used[i]-held[i])
			if t > 0 {
				held[i] += t
				n -= t
			}
		}
	}
	for i := range used {
		used[i] += held[i]
	}
	need = spendGenericLasting(pool, used, order, need, kept)
	for i := range used {
		used[i] -= held[i]
	}
	need = spendHeldByRemake(pool, used, order, need, held, remake, kept)
	return spendGenericLasting(pool, used, order, need, kept)
}

// spendHeldByRemake spends the runs `held` held back, in `order`'s
// restriction tiers and, inside each, the colour more untapped sources can
// make again first (`remake`), ties in spendGeneric's colour order. What
// it leaves of `need` is returned for spendGeneric to finish, so how much
// is paid does not change. Inside a tier, a colour `kept` keeps goes
// after one that empties, before `remake` is read.
func spendHeldByRemake(pool ManaPool, used []int, order []int, need int, held []int, remake [5]int, kept *stepEndKeep) int {
	if need <= 0 || (remake == ([5]int{}) && kept == nil) {
		return need
	}
	type run struct {
		i, tier, count, colour int
		lasts                  bool
	}
	var runs []run
	tier := 0
	for j, i := range order {
		if j > 0 && len(pool[i].Restrictions) != len(pool[order[j-1]].Restrictions) {
			tier++
		}
		k := strings.Index("WUBRG", pool[i].Color)
		if held[i] == 0 || len(pool[i].Color) != 1 || k < 0 {
			continue
		}
		runs = append(runs, run{i: i, tier: tier, count: remake[k], colour: slices.Index(genericColorOrder[:], pool[i].Color), lasts: kept.lasts(pool[i])})
	}
	sort.SliceStable(runs, func(a, b int) bool {
		if runs[a].tier != runs[b].tier {
			return runs[a].tier < runs[b].tier
		}
		if runs[a].lasts != runs[b].lasts {
			return runs[b].lasts
		}
		if runs[a].count != runs[b].count {
			return runs[a].count > runs[b].count
		}
		return runs[a].colour < runs[b].colour
	})
	for _, r := range runs {
		if need == 0 {
			break
		}
		take := min(need, pool[r.i].N()-used[r.i])
		used[r.i] += take
		need -= take
	}
	return need
}

// keepPick is the colour the executor makes for mana that pays nothing
// the cost still needs a colour for (#8987): a colour in `keep` the slot
// offers, the first in W U B R G order with any left, or "" when the slot
// offers none. The pick uses one of that colour up.
func keepPick(options []string, keep *[5]int) string {
	if keep == nil {
		return ""
	}
	for k := range keep {
		if keep[k] <= 0 {
			continue
		}
		color := "WUBRG"[k : k+1]
		if colorOffered(options, color) {
			keep[k]--
			return color
		}
	}
	return ""
}

// keepRecolor is the colour for mana that pays nothing the cost still
// needs a colour for, given the colour the plan or the picker chose:
// that colour when a held card needs it (using one up), else keepPick's,
// else the chosen colour.
func keepRecolor(chosen string, options []string, keep *[5]int) string {
	if keep == nil {
		return chosen
	}
	if k := strings.Index("WUBRG", chosen); len(chosen) == 1 && k >= 0 && keep[k] > 0 {
		keep[k]--
		return chosen
	}
	if c := keepPick(options, keep); c != "" {
		return c
	}
	return chosen
}

// castKeep is the colours the pool's spend keeps for this judge's
// payment (keepFromHeld): its held cards' for a cast, nothing for an
// activation, whose spend reads no held card.
func (j *heldJudge) castKeep() [5]int {
	if j.wish == nil || j.wish.spend.wish == nil {
		return [5]int{}
	}
	return keepFromHeld(j.held)
}

// castKeepC is the floating {C} the pool's spend keeps for this judge's
// payment (keepColourlessFromHeld, #9822): its held cards' for a cast,
// none for an activation (tap120, #9947).
func (j *heldJudge) castKeepC() int {
	if j.wish == nil || j.wish.spend.wish == nil {
		return 0
	}
	return keepColourlessFromHeld(j.held)
}

// poolKeeps is the payer's step-end forecast the payment's spend reads
// (ManaSpendContext.poolKeeps, #9877), nil with no wish (tap120, #9947).
func (j *heldJudge) poolKeeps() *stepEndKeep {
	if j.wish == nil {
		return nil
	}
	return j.wish.spend.poolKeeps
}
