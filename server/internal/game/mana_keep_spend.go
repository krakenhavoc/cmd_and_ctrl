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
// within one restriction tier, mana that this step's end takes before mana
// that stays. Payability is unchanged (ADR 0136). Colourless-first still
// holds among mana that empties alike, and a pool kept whole (Upwelling)
// or not at all is walked as before.
//
// tap118 (#9931): which mana stays is read per token from sweepToken, the
// sweep's own rule, not by colour, so a mark across colours counts too: a
// Karn {C} marked "until end of turn" beside an unmarked {G} pays {1} with
// the {G}, and in combat a firebending {R} marked "until end of combat"
// goes after an unmarked colour.
//
// own-mana (#9931 case 2, owner decision A, 2026-12-30): "empties" beats
// "restricted". All the mana this step's end takes is spent before any
// that stays, restricted or not, and only inside each of those two
// groups does restricted mana go first (ADR 0040 §4). With Leyline
// Tyrant out, a kept {R} that pays only for artifacts and an unrestricted
// {G} floating, an artifact's {1} spends the {G}, which would be lost,
// and the {R} stays for a later artifact. Manual payment still chooses.

// stepEndKeep is the forecast of the sweep that runs when the current
// step ends, for one payer (tap118, #9931): which mana stays and which
// is lost. Each token is classified by sweepToken, the rule the sweep
// itself runs, so a mark on the mana (Karn's "until end of turn",
// firebending's "until end of combat") counts as a static's colour does.
// Nil is no forecast: every pass walks its old order.
type stepEndKeep struct {
	rules               manaPoolRules
	endOfTurn, inCombat bool
}

// lasts reports whether `t` stays in the pool past this step's end. A
// conversion (Kruphix, Ozai) counts as staying: nothing is lost.
func (k *stepEndKeep) lasts(t ManaToken) bool {
	if k == nil {
		return false
	}
	_, ok := sweepToken(t, k.rules, k.endOfTurn, k.inCombat)
	return ok
}

// splits reports whether the forecast tells some of `order`'s runs apart
// from others: one stays and one is lost. Only then does a pass move.
func (k *stepEndKeep) splits(pool ManaPool, order []int) bool {
	if k == nil {
		return false
	}
	stays, goes := false, false
	for _, i := range order {
		if k.lasts(pool[i]) {
			stays = true
		} else {
			goes = true
		}
		if stays && goes {
			return true
		}
	}
	return false
}

// stepEndKeepLocked is the forecast for `p` of the sweep at the end of
// the current step, taking the next step to be the ordinary one, as
// ManaKeptAtStepEndLocked (the pool view) does. Caller must hold g.mu.
func (g *Game) stepEndKeepLocked(p *Player) *stepEndKeep {
	next := ordinaryNextStep(g.Turn.Step)
	endOfTurn := next == StepCleanup || next == StepUntap
	return &stepEndKeep{
		rules:     g.manaPoolRulesLocked(p, endOfTurn),
		endOfTurn: endOfTurn,
		inCombat:  stepPhase[next] == PhaseCombat,
	}
}

// withPoolKeepsLocked is ctx with the forecast of what `payer`'s pool
// keeps as this step ends (stepEndKeep), so the generic pass spends the
// mana that empties first. Caller must hold g.mu.
func (g *Game) withPoolKeepsLocked(ctx ManaSpendContext, payer uuid.UUID) ManaSpendContext {
	p := g.playerByIDLocked(payer)
	// The pool is not read here: an auto-paid cost stamps this before its
	// plan's mana lands in it, and each pass classifies the tokens it
	// walks.
	if p == nil {
		return ctx
	}
	ctx.poolKeeps = g.stepEndKeepLocked(p)
	return ctx
}

// spendGenericLasting is spendGeneric with the mana `kept` forecasts to
// stay past this step's end spent after the mana it forecasts to empty
// (#9877; per token since #9931), across restriction tiers as well as
// within them (#9931 case 2): restricted mana that lasts goes after
// unrestricted mana that empties. Inside each group spendGeneric keeps
// restricted mana first. When the forecast does not split `order`, it
// is spendGeneric.
func spendGenericLasting(pool ManaPool, used []int, order []int, need int, kept *stepEndKeep) int {
	if need <= 0 || !kept.splits(pool, order) {
		return spendGeneric(pool, used, order, need)
	}
	var empties, lasts []int
	for _, i := range order {
		if kept.lasts(pool[i]) {
			lasts = append(lasts, i)
		} else {
			empties = append(empties, i)
		}
	}
	need = spendGeneric(pool, used, empties, need)
	return spendGeneric(pool, used, lasts, need)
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
	if kept == nil || !hasHybridPip(cost) {
		return used, xUsed
	}
	order := tierLastOrder(p, spendOrder(p, ctx.narrowedBy(cost)), func(i int) bool {
		return kept.lasts(p[i])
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
func (p ManaPool) keptLeft(used []int, kept *stepEndKeep) int {
	n := 0
	for i, tok := range p {
		if kept.lasts(tok) {
			n += tok.N() - used[i]
		}
	}
	return n
}
