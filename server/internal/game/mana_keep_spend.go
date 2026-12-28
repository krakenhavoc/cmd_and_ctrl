package game

import "github.com/google/uuid"

// mana_keep_spend.go — a generic cost spends the mana that empties at the
// step's end before mana of another colour the player's statics keep
// (#9877, tap101; ADR 0040 amendment 2026-12-28 extended across colours).
//
// spendOrder already spends the mana that empties soonest first, but only
// between two mana of ONE colour and only by the marks on the mana
// (ManaToken.lasting). What a static or a grant keeps (Leyline Tyrant's
// red, Omnath's green, The Last Agni Kai's red) goes by colour, so the
// generic pass's colour buckets (C W U B R G) decided it: with Leyline
// Tyrant out and {G} and {R} floating, {1} spent the {R}, and the {G} was
// lost at the next step.
//
// The fix is an ORDER, never a test: the generic pass walks the same runs,
// within one restriction tier, mana of a colour the pool rules don't keep
// before mana of a colour they do. Payability is unchanged (ADR 0136).
// Colourless-first still holds among mana that empties alike, and a pool
// the rules keep whole (Upwelling) or not at all is walked as before.

// poolKeepBits is a set of the colours a player's pool rules keep, one bit
// per symbol of keptColorSymbols.
type poolKeepBits uint8

// keptColorSymbols are the symbols poolKeepBits has a bit for, in bit order.
const keptColorSymbols = "WUBRGC"

// bitFor is the bit of a mana symbol, 0 for one it has none for.
func (poolKeepBits) bitFor(color string) poolKeepBits {
	for i := 0; i < len(keptColorSymbols); i++ {
		if keptColorSymbols[i:i+1] == color {
			return 1 << i
		}
	}
	return 0
}

// has reports whether mana of `color` is kept.
func (b poolKeepBits) has(color string) bool {
	bit := b.bitFor(color)
	return bit != 0 && b&bit != 0
}

// splits reports whether the set tells some mana apart from other mana:
// it keeps some symbols and not all of them.
func (b poolKeepBits) splits() bool {
	const all = 1<<len(keptColorSymbols) - 1
	return b != 0 && b != all
}

// keepBits is the set of colours these rules keep as the current step
// ends. Conversions (Kruphix, Ozai) are not keeps: the mana stays, but as
// another colour, so nothing is lost either way.
func (r manaPoolRules) keepBits() poolKeepBits {
	var b poolKeepBits
	for i := 0; i < len(keptColorSymbols); i++ {
		if c := keptColorSymbols[i : i+1]; r.keeps(c) {
			b |= 1 << i
		}
	}
	return b
}

// withPoolKeepsLocked is ctx with the colours `payer`'s statics and grants
// keep as this step ends, so the generic pass spends them after the mana
// that empties. A payer whose rules keep nothing, or everything, gets ctx
// back as it came. Caller must hold g.mu.
func (g *Game) withPoolKeepsLocked(ctx ManaSpendContext, payer uuid.UUID) ManaSpendContext {
	p := g.playerByIDLocked(payer)
	// The pool is not read: an auto-paid cost stamps this before its
	// plan's mana lands in it.
	if p == nil {
		return ctx
	}
	// The boundary this step ends at: from the end step it is cleanup,
	// which ends "until end of turn" grants (The Last Agni Kai's).
	endOfTurn := g.Turn.Step == StepEnd || g.Turn.Step == StepCleanup
	b := g.manaPoolRulesLocked(p, endOfTurn).keepBits()
	if !b.splits() {
		return ctx
	}
	ctx.poolKeeps = b
	return ctx
}

// spendGenericLasting is spendGeneric with, inside each restriction tier,
// the mana of a colour in `kept` spent after the rest (#9877). With
// nothing kept it is spendGeneric.
func spendGenericLasting(pool ManaPool, used []int, order []int, need int, kept poolKeepBits) int {
	if need <= 0 || !kept.splits() {
		return spendGeneric(pool, used, order, need)
	}
	for _, restricted := range [...]bool{true, false} {
		var empties, lasts []int
		for _, i := range order {
			if (len(pool[i].Restrictions) > 0) != restricted {
				continue
			}
			if kept.has(pool[i].Color) {
				lasts = append(lasts, i)
			} else {
				empties = append(empties, i)
			}
		}
		need = spendGeneric(pool, used, empties, need)
		need = spendGeneric(pool, used, lasts, need)
	}
	return need
}

// hybridLasting is allocateRest's choice for a hybrid pip whose colours
// are both floating, one of them kept by the payer's statics (tap102,
// #9930): with Leyline Tyrant out and {R} then {G} floating, the coloured
// pass's first-match walk paid {R/G} with the {R}, and the {G} was lost at
// the next step. It allocates the cost again with the kept colours' runs
// walked after the rest of their restriction tier (tierLastOrder), and
// takes that allocation only when it pays the whole cost, leaves strictly
// more kept mana, and leaves the held cards' colours no worse off
// (keepCoverage, tap84's #9303 rule, which runs first and wins a tie).
//
// ORDERING ONLY: the alternative is taken only when it pays the whole
// cost, so payability is unchanged (ADR 0136), and which colour pays a
// hybrid pip is the player's choice under CR 601.2h.
func (p ManaPool) hybridLasting(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy, used, xUsed []int) ([]int, []int) {
	kept := ctx.poolKeeps
	if !kept.splits() || !hasHybridPip(cost) {
		return used, xUsed
	}
	order := tierLastOrder(p, spendOrder(p, ctx.narrowedBy(cost)), func(i int) bool {
		return kept.has(p[i].Color)
	})
	if order == nil {
		return used, xUsed
	}
	u, x, unpaid, need := p.allocateInOrder(cost, xValue, ctx, strategy, order)
	if len(unpaid) > 0 || need > 0 {
		return used, xUsed
	}
	keep := ctx.keepColors()
	if p.keptLeft(u, kept) <= p.keptLeft(used, kept) || p.keepCoverage(u, keep) < p.keepCoverage(used, keep) {
		return used, xUsed
	}
	return u, x
}

// keptLeft is how much mana of a colour in `kept` the pool still holds
// once `used` is spent.
func (p ManaPool) keptLeft(used []int, kept poolKeepBits) int {
	n := 0
	for i, tok := range p {
		if kept.has(tok.Color) {
			n += tok.N() - used[i]
		}
	}
	return n
}
