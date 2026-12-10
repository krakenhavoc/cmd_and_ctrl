package game

import (
	"slices"

	"github.com/google/uuid"
)

// loyalty_as_mana.go — loyalty as a payment source on cast_spell (S82
// GAP12, #6479): Ashiok, Genderfear's "you may cast cards your opponents
// own in exile with deceit counters on them by spending loyalty from
// planeswalkers you control as though it were mana of any color."
//
// The grant is a cast permission's flag (CastPermission.LoyaltyAsAnyColor),
// read off the permission the cast claims, exactly as its "cost {N} less"
// is (grantReductionLocked). The payment is an announce-time list,
// CastSpellParams.LoyaltyPayments: each entry names a planeswalker the
// caster controls and how many loyalty counters it gives up. One loyalty
// pays for one mana of any colour (CR 609.4b: the spending changes how
// the cost may be paid, never the cost itself), so a point pays any
// coloured, hybrid, Phyrexian or generic symbol and any mana announced
// for {X}, and never a {C} (colourless is not a colour, CR 105.1) nor a
// snow, legendary or rainbow symbol, which only mana from such a source
// pays (CR 107.4h).
//
// Loyalty is not mana: nothing is added to a pool, no mana ability is
// activated (so a Phyrexian Revoker naming the planeswalker does not stop
// it), and no "mana spent to cast it" reader counts it. The counters come
// off as a COST (CR 118.3), through the path a loyalty ability's cost
// uses (payCostCounterLocked), in the window the
// convoke taps use, with the spell already on the stack; a planeswalker
// left with no loyalty goes to its owner's graveyard at the next state
// check (CR 704.5i).
//
// Which symbols the loyalty pays is the engine's choice, the same way a
// convoke match is (matchPayersToRequirements): the caster announces how
// much loyalty they spend, and the engine strikes the symbols that leave
// the rest of the cost payable. A cost can split one way or another
// (loyalty on {W} or on {U} of a {W}{U} spell), so the strike has
// variants; castSpellLocked picks the first variant the pool (or, with
// auto-tap, the auto-tapper's plan) can fund, and every other reader
// (the preview, the bot) reads the preferred one.

// LoyaltyPayment is one planeswalker's share of a loyalty payment: the
// permanent and the number of loyalty counters removed from it. On the
// wire as `{"permanent_id": …, "amount": …}` inside `loyalty_payments`.
type LoyaltyPayment struct {
	PermanentID uuid.UUID `json:"permanentId"`
	Amount      int       `json:"amount"`
}

// loyaltyPaymentTotal is how much loyalty a list spends.
func loyaltyPaymentTotal(pays []LoyaltyPayment) int {
	n := 0
	for _, lp := range pays {
		if lp.Amount > 0 {
			n += lp.Amount
		}
	}
	return n
}

// loyaltyPayableSlot reports whether one loyalty, spent as mana of any
// colour, may pay this symbol: any symbol a coloured mana pays, which is
// every one but a {C} and the source-only symbols.
func loyaltyPayableSlot(r ColorRequirement) bool {
	return !r.SourceOnly() && !requiresColorless(r)
}

// loyaltyReady settles the parts of a cost a loyalty strike must see
// written out: X at its announced value, and a "spend only <colour> mana"
// clause as the coloured symbols it means (loyalty spent as mana of any
// colour may be that colour). Pure.
func loyaltyReady(cost ParsedCost, x int) ParsedCost {
	if cost.SpendOnly != nil {
		cost = cost.foldSpendOnly(x).unfolded()
	}
	out := cost.SettleX(x)
	out.Required = append([]ColorRequirement(nil), cost.Required...)
	return out
}

// loyaltyCapacity is the most loyalty a cost can absorb: every symbol a
// point may pay. Pure.
func loyaltyCapacity(cost ParsedCost, x int) int {
	c := loyaltyReady(cost, x)
	n := max(c.Generic, 0)
	for _, r := range c.Required {
		if loyaltyPayableSlot(r) {
			n++
		}
	}
	return n
}

// loyaltyVariantCap bounds the strike variants a cast weighs. A printed
// cost has a handful of coloured symbols, so the bound is never reached by
// a real card; it keeps a pathological cost from costing anything.
const loyaltyVariantCap = 64

// loyaltyStrikeVariants lists the ways n loyalty can pay a ready cost, as
// the indices of the coloured symbols struck (the rest of n pays generic).
// Preferred first: more coloured symbols before fewer (a coloured symbol
// is harder for a pool to pay than {1}), plain symbols before Phyrexian
// ones (the caster may be paying those with life), narrow before wide.
// Two variants that strike the same kinds of symbol are one. Pure.
func loyaltyStrikeVariants(c ParsedCost, n int) [][]int {
	var elig []int
	for i, r := range c.Required {
		if loyaltyPayableSlot(r) {
			elig = append(elig, i)
		}
	}
	slices.SortStableFunc(elig, func(a, b int) int {
		ra, rb := c.Required[a], c.Required[b]
		if ra.Phyrexian != rb.Phyrexian {
			if ra.Phyrexian {
				return 1
			}
			return -1
		}
		return ra.width() - rb.width()
	})
	kmax := min(n, len(elig))
	kmin := max(n-max(c.Generic, 0), 0)
	var out [][]int
	seen := map[string]bool{}
	for k := kmax; k >= kmin && len(out) < loyaltyVariantCap; k-- {
		combo := make([]int, k)
		var walk func(start, depth int)
		walk = func(start, depth int) {
			if len(out) >= loyaltyVariantCap {
				return
			}
			if depth == k {
				key := ""
				for _, i := range combo {
					key += c.Required[i].String() + "|"
				}
				if !seen[key] {
					seen[key] = true
					out = append(out, append([]int(nil), combo...))
				}
				return
			}
			for i := start; i < len(elig); i++ {
				combo[depth] = elig[i]
				walk(i+1, depth+1)
			}
		}
		walk(0, 0)
	}
	return out
}

// loyaltyAdjusted is the cost a cast owes after n loyalty, struck by the
// variant'th way loyaltyStrikeVariants lists (0 when out of range). A
// cost that cannot absorb n is struck as far as it can be; the announce
// refuses such a payment before anything reads this. Pure.
func loyaltyAdjusted(cost ParsedCost, n, x, variant int) ParsedCost {
	if n <= 0 {
		return cost
	}
	c := loyaltyReady(cost, x)
	vs := loyaltyStrikeVariants(c, n)
	if len(vs) == 0 {
		return c
	}
	if variant < 0 || variant >= len(vs) {
		variant = 0
	}
	struck := vs[variant]
	kept := c.Required[:0:0]
	for i, r := range c.Required {
		if !slices.Contains(struck, i) {
			kept = append(kept, r)
		}
	}
	c.Required = kept
	c.Generic = max(c.Generic-(n-len(struck)), 0)
	return c
}

// loyaltyGrantLocked reports whether the permission this announcement
// claims lets loyalty pay for it. grantReductionLocked's question, asked
// for the flag. Caller must hold g.mu.
func (g *Game) loyaltyGrantLocked(playerID uuid.UUID, card Card, params CastSpellParams) bool {
	from, ok := castZoneFromWire(params.FromZone)
	if !ok || (from == ZoneHand && !card.CardCopy) || from == ZoneCommand {
		return false
	}
	grant := g.permissionForSpellLocked(g.CastPermissionForFaceLocked(playerID, card, from, params.AlternativeCost, params.Face), card)
	return grant != nil && grant.LoyaltyAsAnyColor
}

// costAfterLoyaltyLocked strikes the announced loyalty off a cost the
// modifiers, the taps and delve have settled. A cast that spends none, or
// whose permission grants nothing, gets the cost back unchanged. Caller
// must hold g.mu.
func (g *Game) costAfterLoyaltyLocked(cost ParsedCost, p *Player, card Card, params CastSpellParams) ParsedCost {
	n := loyaltyPaymentTotal(params.LoyaltyPayments)
	if n <= 0 || p == nil || !g.loyaltyGrantLocked(p.ID, card, params) {
		return cost
	}
	return loyaltyAdjusted(cost, n, params.XValue, params.loyaltyVariant)
}

// loyaltyCapacityLocked is how much loyalty this announcement's cost can
// absorb, read off the cost with the loyalty set aside. Caller must hold
// g.mu.
func (g *Game) loyaltyCapacityLocked(p *Player, card Card, params CastSpellParams) int {
	base, _, err := g.printedCostLocked(p, card, params)
	if err != nil {
		return 0
	}
	none := params
	none.LoyaltyPayments = nil
	pre, err := g.costAfterModifiersLocked(base, p, card, none)
	if err != nil {
		return 0
	}
	return loyaltyCapacity(pre, params.XValue)
}

// validateLoyaltyPaymentsLocked checks an announced loyalty payment
// before anything is paid: the claimed permission grants it, each entry
// names a different planeswalker the caster controls with at least that
// much loyalty, no entry is empty, and the total is no more than the cost
// can absorb (paying more than the cost is not paying it). Every refusal
// leaves the board untouched. Caller must hold g.mu.
func (g *Game) validateLoyaltyPaymentsLocked(p *Player, card Card, params CastSpellParams) error {
	pays := params.LoyaltyPayments
	if len(pays) == 0 {
		return nil
	}
	if !g.loyaltyGrantLocked(p.ID, card, params) {
		return ErrInvalidParam
	}
	leaving := unionIDList(params.SacrificeIDs, params.AltCostIDs, params.ExilePermanentIDs, params.ReturnIDs)
	seen := map[uuid.UUID]bool{}
	ids := make([]uuid.UUID, 0, len(pays))
	for _, lp := range pays {
		if lp.Amount <= 0 || seen[lp.PermanentID] {
			return ErrInvalidParam
		}
		seen[lp.PermanentID] = true
		ids = append(ids, lp.PermanentID)
		pw := g.findBattlefieldCardLocked(lp.PermanentID)
		if pw == nil {
			return ErrCardNotFound
		}
		if pw.Controller != p.ID {
			return ErrCardCallerMismatch
		}
		if !pw.IsPlaneswalker() {
			return ErrNotAPlaneswalker
		}
		if pw.Counters[CounterLoyalty] < lp.Amount {
			return ErrInsufficientLoyalty
		}
		if slices.Contains(leaving, lp.PermanentID) {
			// The same permanent can't leave and give up counters for
			// the one cast: its loyalty would be paid by an object
			// that is no longer there.
			return ErrInvalidParam
		}
	}
	if err := g.refusePausedCostCardsLocked(ids); err != nil {
		return err
	}
	if loyaltyPaymentTotal(pays) > g.loyaltyCapacityLocked(p, card, params) {
		return ErrInvalidParam
	}
	return nil
}

// payLoyaltyPaymentsLocked removes the announced loyalty, a cost paid
// through the cost-counter path (payCostCounterLocked) so a replacement
// that watches counters being removed sees a cost. Validated already, so
// an error here is an engine fault the caller logs. Caller must hold g.mu.
func (g *Game) payLoyaltyPaymentsLocked(playerID uuid.UUID, pays []LoyaltyPayment) error {
	for _, lp := range pays {
		if _, err := g.payCostCounterLocked(playerID, lp.PermanentID, CounterLoyalty, -lp.Amount); err != nil {
			return err
		}
	}
	return nil
}

// chooseLoyaltyVariantLocked picks how the announced loyalty splits
// across the cost: the first variant the floating pool pays, else (with
// auto-tap) the first the auto-tapper can fund, else the preferred one,
// whose payment then reports what is missing. Read-only. Caller must hold
// g.mu.
func (g *Game) chooseLoyaltyVariantLocked(p *Player, card Card, params CastSpellParams) CastSpellParams {
	n := loyaltyPaymentTotal(params.LoyaltyPayments)
	if n <= 0 || !g.loyaltyGrantLocked(p.ID, card, params) {
		return params
	}
	count := g.loyaltyVariantCountLocked(p, card, params)
	if count <= 1 {
		return params
	}
	for _, plan := range []bool{false, true} {
		if plan && !params.AutoTap {
			break
		}
		for v := range count {
			q := params
			q.loyaltyVariant = v
			if g.castFundableLocked(p, card, q, plan) {
				return q
			}
		}
	}
	return params
}

// loyaltyVariantCountLocked is how many ways this announcement's loyalty
// can split across its cost. Caller must hold g.mu.
func (g *Game) loyaltyVariantCountLocked(p *Player, card Card, params CastSpellParams) int {
	base, _, err := g.printedCostLocked(p, card, params)
	if err != nil {
		return 0
	}
	none := params
	none.LoyaltyPayments = nil
	pre, err := g.costAfterModifiersLocked(base, p, card, none)
	if err != nil {
		return 0
	}
	return len(loyaltyStrikeVariants(loyaltyReady(pre, params.XValue), loyaltyPaymentTotal(params.LoyaltyPayments)))
}

// castFundableLocked asks whether this announcement's cost is paid by the
// floating pool, or (plan) by the pool plus an auto-tap plan, the way
// applyAutoTapLocked reads it. Read-only. Caller must hold g.mu.
func (g *Game) castFundableLocked(p *Player, card Card, params CastSpellParams, plan bool) bool {
	cost, err := g.effectiveCostLocked(p, card, params)
	if err != nil {
		return false
	}
	spend := g.WithSpellNumberForEffect(ManaSpendForCastParams(card, params).PaidBy(p.ID))
	var excluded map[uuid.UUID]bool
	if plan || (cost.SpendOnly != nil && cost.SpendOnly.Distinct) {
		excluded = g.castAutoTapExclusionsLocked(p.ID, card, params)
	}
	cost = g.costAsPaidByExcludingLocked(p.ID, spend, cost, params.XValue, excluded)
	cost, _, err = g.strikePhyrexianLifeLocked(p, card.Name, cost, spend, params.PhyrexianLife, nil)
	if err != nil {
		return false
	}
	if p.ManaPool.CanPayFor(cost, params.XValue, spend) {
		return true
	}
	if !plan {
		return false
	}
	_, _, ok := g.autoTapFundedLocked(p, cost, params.XValue, spend, excluded, WantedManaSourcesFor(card))
	return ok
}

// LoyaltyPayersForEffect lists the planeswalkers `player` controls with
// any loyalty, each as the most it can pay (Amount is its loyalty), in
// battlefield order: what a loyalty payment may name, for the view.
// Caller must hold g.mu.
func (g *Game) LoyaltyPayersForEffect(player uuid.UUID) []LoyaltyPayment {
	var out []LoyaltyPayment
	if g.Battlefield == nil {
		return out
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller != player || !c.IsPlaneswalker() || c.Counters[CounterLoyalty] <= 0 {
			continue
		}
		if g.zoneChangePausedLocked(c.InstanceID) {
			continue
		}
		out = append(out, LoyaltyPayment{PermanentID: c.InstanceID, Amount: c.Counters[CounterLoyalty]})
	}
	return out
}
