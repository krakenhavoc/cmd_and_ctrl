package game

import (
	"strings"

	"github.com/google/uuid"
)

// autotap_held_float_costed.go — tap76, #8734's costed rows. tap74's
// floatOneMoreLocked taps one more source so that a bounce land's spare
// floats for a held card, but it runs only on the ordinary planner's
// plans. A costed source makes two mana the same way: Inspiring Vantage
// funds Rugged Prairie for {W}{W}, and Godless Shrine funds Orzhov Signet,
// whose {B} funds Simic Signet. Each paid a two-mana cost exactly and
// stranded a held card that one more tap keeps castable. Selfless Spirit's
// {1}{W} took the Prairie's {W}{W} and left Danitha's {2}{W} with Mind Stone
// and Sol Ring and no {W}. With Mind Stone paying the {1}, the spare {W}
// floats and Sol Ring makes the rest. Sylvan Library's {1}{G} from
// Shrine → Simic Signet left Swords to Plowshares with two unfunded
// Signets. Shrine → Orzhov → Simic pays the {1}{G} and floats the {W}.
//
// floatCostedOneMoreLocked is the same step for a costed plan, after
// betterCostedLocked. It also runs for a plain plan that floatOneMoreLocked
// could not lengthen, because only a funded source makes the bigger cost:
// the Prairie paid with its own {T}: Add {C} beside the Vantage's {W}. For
// each held card the player can cast in this step (heldCard.now), it asks
// the costed planner once for the payment's cost plus that card's coloured
// pips, and weighs that plan and betterCostedLocked's climb of it. The
// bounds are floatOneMoreLocked's: at most one more tap than the plan it
// replaces (#7038), nothing else dearer (heldThrift), no restricted or dear
// source (floatBooksPlainOnly), and no fewer held cards payable from the
// untapped sources.
//
// What decides is the clone, not the judge's model of the float
// (castableAfterLocked): the plan is carried out, the cost is paid from the
// pool as the cast pays it (SpendPreserveColors: colourless, then W U B R
// G), and the held cards castable in this step are asked for as the move
// list asks. A plan is taken only when strictly more of them are payable
// than after the plan it replaces. The pool's spend need not spend the
// mana a plan booked for the cost: Azorius Signet's {W} paid a {2}{B}'s
// generic and floated the {U} a held {1}{G}{W} can't use. And floating
// mana may fund a Signet the judge reads as unfunded: the {U} the chain
// floats funds Boros Signet, whose {W} pays for Swords.
//
// ORDERING ONLY: the same candidates, the caller's locks and exclusions
// kept, and the plan still pays the cost it was asked for.
//
// Caller must hold g.mu.
func (g *Game) floatCostedOneMoreLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, ctx ManaSpendContext, excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, bool) {
	if p == nil || len(plan) == 0 || cost.folded.n > 0 || cost.LandDrops > 0 || g.producesManaReplacementsExistLocked() {
		return nil, false
	}
	held := wish.heldCards(g, p.ID)
	if len(held) == 0 {
		return nil, false
	}
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	if len(costed) == 0 {
		return nil, false
	}
	plain := gatherWishedSources(g, p.ID, excluded, wish)
	all := append(append([]tapSource(nil), plain...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: wish.landDropColors(g, p.ID), base: excluded, paid: paidWithX(cost, xValue),
		sources: heldSourceMemo(g, wish)}
	score, first := j.judge(plan, all)
	if score.floatPayable == len(held) {
		return nil, false
	}
	var now []ParsedCost
	for _, h := range held {
		if h.now {
			now = append(now, h.cost)
		}
	}
	if len(now) == 0 {
		return nil, false
	}
	bound := first
	bound.taps++
	before := -1
	var next tapPlan
	var nextScore heldScore
	var nextThrift heldThrift
	nextNow := 0
	consider := func(alt tapPlan) {
		if samePlan(alt, plan) || !floatBooksPlainOnly(alt, all) {
			return
		}
		sc, th := j.judge(alt, all)
		if sc.payable < score.payable || !th.noDearerThan(bound) {
			return
		}
		if before < 0 {
			before = g.castableAfterLocked(p, plan, cost, xValue, ctx, now)
		}
		n := g.castableAfterLocked(p, alt, cost, xValue, ctx, now)
		if n <= before {
			return
		}
		if next != nil && (n < nextNow || (n == nextNow && (th.taps > nextThrift.taps || (th.taps == nextThrift.taps && !sc.better(nextScore))))) {
			return
		}
		next, nextScore, nextThrift, nextNow = alt, sc, th, n
	}
	// weighAs is the costed planner's plan for `want` with `ex` left out,
	// and betterCostedLocked's climb of it, under the wish `w`.
	weighAs := func(want ParsedCost, ex map[uuid.UUID]bool, w *autoTapWish) {
		alt, ok := g.autoTapCostedLocked(p, want, xValue, ex, w)
		if !ok {
			return
		}
		consider(alt)
		// The costed planner funds the chain from whichever source its
		// order meets first (Sol Ring for the {1}, floating a {C} too);
		// betterCostedLocked's climb over the bigger cost may leave it.
		if better, bok := g.betterCostedLocked(p, alt, want, xValue, ex, w); bok {
			consider(better)
		}
	}
	weigh := func(want ParsedCost, ex map[uuid.UUID]bool) { weighAs(want, ex, wish) }
	// leaveOut is `ex` with one more permanent left out.
	leaveOut := func(ex map[uuid.UUID]bool, id uuid.UUID) map[uuid.UUID]bool {
		out := make(map[uuid.UUID]bool, len(ex)+1)
		for k, v := range ex {
			out[k] = v
		}
		out[id] = true
		return out
	}

	for _, h := range held {
		if !h.now || len(h.cost.Required) == 0 || h.cost.folded.n > 0 {
			continue
		}
		bigger := cost
		bigger.Required = append(append([]ColorRequirement(nil), cost.Required...), h.cost.Required...)
		weigh(bigger, excluded)
		// tap83 (#9189): and the cost plus the held card's whole cost,
		// generic too. Sol Ring funds Simic Signet for {1}{G} and floats
		// the {U}, which a held {1}{U} needs one more mana beside: the
		// cost plus its {U} is {1}{G}{U}, which that one Signet already
		// pays, so the second Signet was never asked for. Sol Ring's two
		// {C} funding both Signets pay the {1}{G} and float two. The
		// bounds above still decide: one more tap at most.
		if h.cost.Generic > 0 {
			whole := bigger
			whole.Generic += h.cost.Generic
			weigh(whole, excluded)
		}
	}
	// tap88 (#9539): an untapped one-mana source pays one of a held
	// card's symbols, and what the payment's plan floats pays the rest.
	// Gruul Turf's {R}{G} paid a {1}{G} beside a held {1}{W}, a Plains
	// and Mossfire Valley untapped, and left Mossfire unfunded and the
	// {1}{W} with the Plains alone. Asked for the cost plus the held
	// card's pips, {1}{G}{W}, the planner books the Plains too, three
	// taps. With the Plains left out and its {W} struck from the held
	// card, the cost plus the rest is {2}{G}: the Turf's {R} funds
	// Mossfire for {R}{G}, the {1}{G} is paid, one mana floats, and
	// beside the Plains it pays the {1}{W}. Each such source the plan
	// leaves untapped is tried once per held card, under the bounds
	// above.
	inPlan := make(map[uuid.UUID]bool, len(plan))
	for _, e := range plan {
		inPlan[e.CardID] = true
	}
	for _, src := range plain {
		if inPlan[src.CardID] || excluded[src.CardID] || len(src.Slots) != 1 {
			continue
		}
		for _, h := range held {
			if !h.now || h.cost.folded.n > 0 {
				continue
			}
			rest, ok := heldLessOneMana(h.cost, src.Slots[0].Options)
			if !ok {
				continue
			}
			want := cost
			want.Generic += rest.Generic
			want.Required = append(append([]ColorRequirement(nil), cost.Required...), rest.Required...)
			// tap91 (#9599): the source left out pays that symbol, so the
			// chain's funding need not keep its colour (keepFunding).
			weighAs(want, leaveOut(excluded, src.CardID), wish.keepingLess(heldStruckColour(h.cost, src.Slots[0].Options)))
		}
	}
	// tap82: the float may pay a held card's generic, not its pips. Dimir
	// Signet, an Opulent Palace, an Island and a Swamp paid a partner's
	// {B}{B} with the Palace and the Swamp, and left the other partner's
	// {1}{G} with the Signet and the Island and no {G}. The Swamp and the
	// Island funding the Signet pay the {B}{B} with one more tap and float
	// the {U}, which with the Palace's {G} pays the {1}{G}. Asked for the
	// cost plus the held card's {G}, the planner books the Palace too, two
	// taps more. So the cost alone is planned again with each permanent of
	// the plan left out in turn, under the same bounds.
	tried := map[uuid.UUID]bool{}
	for _, e := range plan {
		// A permanent the cast sacrifices (ADR 0135 §4) taps for mana
		// first, so it is never the one left out.
		if full, named := excluded[e.CardID]; tried[e.CardID] || (named && !full) {
			continue
		}
		tried[e.CardID] = true
		weigh(cost, leaveOut(excluded, e.CardID))
	}
	return next, next != nil
}

// castableAfterLocked is how many of the costs `now` (the held cards the
// player can cast in this step) are still payable once `plan`, carried
// out on a clone, has paid `cost` from the pool: from what floats and the
// sources left untapped, as the move list asks (tap76, #8734). It is -1
// when the plan does not pay the cost there, so such a plan never wins.
//
// Caller must hold g.mu.
func (g *Game) castableAfterLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, ctx ManaSpendContext, now []ParsedCost) int {
	trial, lent := g.cloneForTrialLocked()
	defer g.returnTrialLog(lent)
	tp := trial.playerByIDLocked(p.ID)
	if tp == nil {
		return -1
	}
	trial.materializePlanInLocked(tp, plan, cost, ctx)
	if _, ok := tp.ManaPool.SpendManaFor(cost, xValue, ctx); !ok {
		return -1
	}
	n := 0
	for _, c := range now {
		if trial.AutoTapTopUpForEffectExcluding(tp.ID, c, 0, ManaSpendContext{}, nil) {
			n++
		}
	}
	return n
}

// heldLessOneMana is a held card's cost with one mana a source of
// `options` makes struck from it: the first coloured symbol that mana
// pays, or else one generic (tap88, #9539). ok is false when the
// source pays none of it, or the cost is that one mana alone.
func heldLessOneMana(cost ParsedCost, options []string) (ParsedCost, bool) {
	out := cost
	for i, req := range cost.Required {
		if req.SourceOnly() || req.Phyrexian {
			continue
		}
		for _, o := range options {
			if matchColor(o, req.Options) {
				out.Required = append(append([]ColorRequirement(nil), cost.Required[:i]...), cost.Required[i+1:]...)
				return out, len(out.Required) > 0 || out.Generic > 0
			}
		}
	}
	if cost.Generic > 0 && len(options) > 0 {
		out.Generic--
		return out, len(out.Required) > 0 || out.Generic > 0
	}
	return cost, false
}

// heldStruckColour is the colour index (W U B R G) of the symbol
// heldLessOneMana strikes from `cost` for a source of `options`, or -1
// when it strikes a generic mana or nothing (tap91, #9599).
func heldStruckColour(cost ParsedCost, options []string) int {
	for _, req := range cost.Required {
		if req.SourceOnly() || req.Phyrexian {
			continue
		}
		for _, o := range options {
			if matchColor(o, req.Options) {
				if c := strings.Index("WUBRG", o); len(o) == 1 && c >= 0 {
					return c
				}
				return -1
			}
		}
	}
	return -1
}

// keepingLess is the wish with one less of colour c kept for the held
// cards (spendWish.keep), for a plan asked with the source that pays it
// left out (tap91, #9599). Forest, Simic Signet, Simic Growth Chamber and
// Dimir Signet paid {2}{G} beside a held {G}{B}: tap88's ask leaves the
// Forest out for the {G}, and keepFunding, still keeping a {G}, moved the
// Chamber's {G} off Simic Signet's funding, so a {G} floated where the
// Chamber's {U} had and the {B} did not. The wish is w itself when c is
// -1 or nothing of c is kept.
func (w *autoTapWish) keepingLess(c int) *autoTapWish {
	if w == nil || c < 0 || w.spend.wish == nil || w.spend.wish.keep[c] == 0 {
		return w
	}
	sw := *w.spend.wish
	sw.keep[c]--
	out := *w
	out.spend.wish = &sw
	return &out
}
