package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// autotap_topup.go is ADR 0118 §1's pool top-up, which amends ADR 0011
// §7. The auto-tapper plans only what the floating pool is missing, so
// mana already in the pool is spent first and the plan pays the rest.
//
// Before this, every auto-tap payer asked one question of the pool,
// "does it cover the WHOLE cost?", and when the answer was no it asked
// the planner for the whole cost as if the pool were empty. With {G}
// floating and one untapped Forest, a {1}{G} creature was refused: the
// pool alone was short and the Forest alone was short, and nobody
// asked whether the two together paid. The legal-move enumerator asked
// the same two questions, so the bot and the ready ring called the
// card uncastable.
//
// One function now answers it for every payer, autoTapTopUpLocked:
//
//   - the cast (applyAutoTapLocked);
//   - an activation, a special action and an attack tax, which all pay
//     through payAbilityManaCostLocked;
//   - a pay-unless prompt (payCostLocked);
//   - the attack-tax affordability check (attackTaxAffordableLocked);
//   - and, through AutoTapTopUpForEffectExcluding, the enumerator's
//     canPayExcluding and its attack-tax probe, and the lobby's
//     /autotap preview through AutoTapPlanToppingUp.
//
// The planner itself is unchanged and still knows nothing about the
// pool. What changes is the cost it is asked to plan: the shortfall
// poolShortfalls computes. It stays read-only, and the plan still
// materialises under the payer's write lock. materializePlanLocked
// colour-picks against the shortfall rather than the whole cost, since
// the shortfall is what the plan was built to pay.
//
// What may pay from the pool is decided by the payment's own spend
// context (#352), so Ancient Ziggurat's creature-only {G} is credited
// toward a creature spell and toward nothing else, exactly as the
// payment that follows will spend it.
//
// A payer that carries the plan out asks autoTapFundedLocked, which is
// this planner, the #2461 clone check and ADR 0074's fallback in one call.

// maxPoolShortfalls caps how many ways of crediting the pool against
// a cost are offered to the planner. Only a hybrid or a widened symbol
// gives more than one way at all, so every ordinary cost has exactly
// one shortfall; the cap bounds a pathological cost of many hybrids,
// where the first shortfalls found are the ones that spend the most
// pool mana.
const maxPoolShortfalls = 16

// poolShortfalls returns what an auto-tap plan has to pay once the
// floating pool has paid what it can of `cost` under `ctx`, each as a
// ParsedCost the planner can be asked for: the colored symbols no
// spendable token was credited to, in the cost's own order, and the
// generic left over after every remaining token paid for it, with X
// already multiplied in (XSlots is zero; plan it with xValue 0).
//
// Usually there is exactly one answer. A single-colour symbol is
// credited first, from a token of its colour, because a token given to
// a single-colour symbol rather than to a hybrid that also takes it
// leaves the hybrid behind, which more sources can pay. A token is
// credited to a colored symbol before generic for the same reason:
// generic is the easiest thing to leave a plan. A hybrid symbol is
// where the pool can be spent more than one way ({G/U} or {G/W} out of
// one {G}), and which way is right depends on the board, so every way
// is returned, the ones that leave the plan less to pay first, and the
// caller takes the first the planner can fund. A shortfall that asks
// for at least as much as another, symbol for symbol, is dropped,
// since any plan that pays it pays the other.
//
// Returns nil when the pool covers the cost on its own; that is the
// caller's shortcut, and nothing needs planning.
func poolShortfalls(pool ManaPool, cost ParsedCost, xValue int, ctx ManaSpendContext) []ParsedCost {
	if pool.CanPayFor(cost, xValue, ctx) {
		return nil
	}
	// #2170: mana that can't pay generic costs is credited to a
	// coloured symbol before anything else (it can pay nothing else),
	// is never counted toward the generic demand in `total`, and is
	// counted apart in ngTotal so the credit can say which kind it
	// spent.
	//
	// #5986: and snow mana is counted apart too, because only it pays an
	// {S} (CR 107.4h). A coloured symbol takes nonsnow mana of its
	// colour before snow mana, so the snow mana is left for the {S}.
	//
	// S82 #6479: legendary mana likewise, for an {L}.
	//
	// S8-19: and rainbow mana, for a {Z}.
	type creditKey struct {
		color                        string
		ng, snow, legendary, rainbow bool
	}
	buckets := map[creditKey]int{}
	total, ngTotal := 0, 0
	for _, tok := range pool {
		if ctx.allowsToken(tok) {
			n := tok.N()
			k := creditKey{color: tok.Color, ng: tok.noGeneric(), snow: tok.SourceKinds.Has(ManaSourceSnow), legendary: tok.SourceKinds.Has(ManaSourceLegendary), rainbow: tok.Rainbow}
			buckets[k] += n
			if k.ng {
				ngTotal += n
			} else {
				total += n
			}
		}
	}
	// creditOrder is the order the buckets of one colour are spent in:
	// no-generic first, then nonsnow before snow. A snow slot takes only
	// snow mana.
	//
	// The order for a slot paid by its source (an {S} or an {L}) is every
	// bucket of that source kind, plain mana first; for any other slot,
	// no-generic before generic and, within each, mana of neither kind,
	// then legendary, then snow, then both.
	creditOrder := func(c string, only sourceSlot) []creditKey {
		var out []creditKey
		for _, ng := range []bool{true, false} {
			for _, rainbow := range []bool{false, true} {
				for _, kind := range [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}} {
					k := creditKey{color: c, ng: ng, snow: kind[0], legendary: kind[1], rainbow: rainbow}
					if (only == sourceSnow && !k.snow) || (only == sourceLegendary && !k.legendary) || (only == sourceRainbow && !k.rainbow) {
						continue
					}
					out = append(out, k)
				}
			}
		}
		return out
	}
	has := func(c string, only sourceSlot) bool {
		for _, k := range creditOrder(c, only) {
			if buckets[k] > 0 {
				return true
			}
		}
		return false
	}
	// takeCredit / giveCredit move one token of colour c in and out of
	// the books, in creditOrder.
	takeCredit := func(c string, only sourceSlot) creditKey {
		for _, k := range creditOrder(c, only) {
			if buckets[k] > 0 {
				buckets[k]--
				if k.ng {
					ngTotal--
				} else {
					total--
				}
				return k
			}
		}
		return creditKey{}
	}
	giveCredit := func(k creditKey) {
		buckets[k]++
		if k.ng {
			ngTotal++
		} else {
			total++
		}
	}
	unpaid := make([]bool, len(cost.Required))
	var flexible, snow, legendary, rainbow []int
	for i, req := range cost.Required {
		if req.Snow {
			snow = append(snow, i)
			continue
		}
		if req.Legendary {
			legendary = append(legendary, i)
			continue
		}
		if req.Rainbow {
			rainbow = append(rainbow, i)
			continue
		}
		if req.AnyMana || req.SnowAny || len(req.Options) != 1 {
			flexible = append(flexible, i)
			continue
		}
		if c := req.Options[0]; has(c, anySource) {
			takeCredit(c, anySource)
			continue
		}
		unpaid[i] = true
	}
	// #5986: an {S} takes any snow mana the single-colour symbols left,
	// colourless first, the mana least use to anything else.
	for _, i := range snow {
		unpaid[i] = true
		for _, c := range genericColorOrder {
			if has(c, sourceSnow) {
				takeCredit(c, sourceSnow)
				unpaid[i] = false
				break
			}
		}
	}
	// S82 #6479: an {L} likewise takes any legendary mana left.
	for _, i := range legendary {
		unpaid[i] = true
		for _, c := range genericColorOrder {
			if has(c, sourceLegendary) {
				takeCredit(c, sourceLegendary)
				unpaid[i] = false
				break
			}
		}
	}
	// S8-19: and a {Z} any rainbow mana left.
	for _, i := range rainbow {
		unpaid[i] = true
		for _, c := range genericColorOrder {
			if has(c, sourceRainbow) {
				takeCredit(c, sourceRainbow)
				unpaid[i] = false
				break
			}
		}
	}
	need := cost.GenericWithX(xValue)

	var out []ParsedCost
	var credit func(k int)
	credit = func(k int) {
		if len(out) >= maxPoolShortfalls {
			return
		}
		if k == len(flexible) {
			out = append(out, shortfallCost(cost, unpaid, need-total))
			// tap80 (#9149): a twobrid pip no floating mana of its colour
			// paid is also two of anything (CR 107.4e), so the mana left
			// floating may pay that generic, as the pool pays it
			// (foldUnpaidTwobrid). Offered after the printed shortfall, so
			// a board that funds that one keeps its plan.
			if alt, extra, ok := twobridUnpaidAsGeneric(cost, unpaid); ok {
				out = append(out, shortfallCost(cost, alt, need+extra-total))
			}
			return
		}
		i := flexible[k]
		for _, c := range poolCreditColors(cost.Required[i]) {
			if !has(c, anySource) {
				continue
			}
			key := takeCredit(c, anySource)
			credit(k + 1)
			giveCredit(key)
		}
		// #6161: a slot widened to snow mana of any colour also takes
		// snow mana of the colours it does not print.
		if r := cost.Required[i]; r.SnowAny && !r.AnyMana {
			for _, c := range genericColorOrder {
				if containsFold(r.Options, c) || !has(c, sourceSnow) {
					continue
				}
				key := takeCredit(c, sourceSnow)
				credit(k + 1)
				giveCredit(key)
			}
		}
		unpaid[i] = true
		credit(k + 1)
		unpaid[i] = false
	}
	credit(0)
	return undominatedShortfalls(out)
}

// twobridUnpaidAsGeneric is `unpaid` with every unpaid twobrid pip
// (CR 107.4e) marked paid, and the generic those pips owe instead, when
// there is one (#9149).
func twobridUnpaidAsGeneric(cost ParsedCost, unpaid []bool) ([]bool, int, bool) {
	var alt []bool
	extra := 0
	for i, req := range cost.Required {
		if !unpaid[i] || !req.isTwobrid() || req.AnyMana {
			continue
		}
		if alt == nil {
			alt = slices.Clone(unpaid)
		}
		alt[i] = false
		extra = satAddMana(extra, req.NumericAlt)
	}
	return alt, extra, alt != nil
}

// poolCreditColors is the colours of token that may be credited to one
// colored symbol, in the order they are tried: the colours it prints,
// and for a widened slot (AnyMana, #1589) every other mana after them,
// as the pool solver pays a widened slot with its printed colour first
// and with anything in the generic pass otherwise.
func poolCreditColors(req ColorRequirement) []string {
	all := []string{"W", "U", "B", "R", "G", "C"}
	if !req.AnyMana && len(req.Options) > 0 {
		return req.Options
	}
	out := append([]string(nil), req.Options...)
	for _, c := range all {
		if !containsFold(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// shortfallCost is `cost` reduced to the colored symbols marked unpaid
// and `generic` generic mana (never below zero), with X folded into
// that generic. Every other field is kept, so the planner sees the
// same symbols the payment will.
func shortfallCost(cost ParsedCost, unpaid []bool, generic int) ParsedCost {
	out := cost
	out.Required = nil
	for i, req := range cost.Required {
		if unpaid[i] {
			out.Required = append(out.Required, req)
		}
	}
	if generic < 0 {
		generic = 0
	}
	out.Generic = generic
	out.XSlots = 0
	out.XReduced = 0
	return out
}

// undominatedShortfalls drops every shortfall that asks for at least as
// much as another one (the same or more generic, and every colored
// symbol the other has), keeping the first of two equal ones, and
// orders what is left by how much it asks for, fewest symbols first.
// Stable, so the order credit() found them in breaks ties.
func undominatedShortfalls(in []ParsedCost) []ParsedCost {
	if len(in) <= 1 {
		return in
	}
	keep := make([]bool, len(in))
	for i := range in {
		keep[i] = true
		for j := range in {
			if i == j || !shortfallCovers(in[j], in[i]) {
				continue
			}
			// in[j] asks for no more than in[i]. Drop in[i] unless the
			// two are equal and in[i] came first.
			if !shortfallCovers(in[i], in[j]) || j < i {
				keep[i] = false
				break
			}
		}
	}
	var out []ParsedCost
	for i, c := range in {
		if keep[i] {
			out = append(out, c)
		}
	}
	size := func(c ParsedCost) int { return c.Generic + len(c.Required) }
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && size(out[j]) < size(out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// shortfallCovers reports whether `small` asks for no more than `big`:
// no more generic, and each of its colored symbols matched by a
// distinct identical symbol of big's.
func shortfallCovers(small, big ParsedCost) bool {
	if small.Generic > big.Generic {
		return false
	}
	left := map[string]int{}
	for _, r := range big.Required {
		left[requirementKey(r)]++
	}
	for _, r := range small.Required {
		k := requirementKey(r)
		if left[k] == 0 {
			return false
		}
		left[k]--
	}
	return true
}

// requirementKey names one colored symbol for shortfallCovers: its
// printed shape, and whether a spend grant widened it.
func requirementKey(r ColorRequirement) string {
	var b strings.Builder
	b.WriteString(r.String())
	if r.AnyMana {
		b.WriteString("+any")
	}
	if r.SnowAny {
		b.WriteString("+snowany")
	}
	return b.String()
}

// autoTapTopUpLocked is the one auto-tap entry point every payer uses
// (see the file comment). It returns the plan and the cost the plan
// was built to pay, which is what materializePlanLocked colour-picks
// against. A pool that covers `cost` under `ctx` on its own returns
// an empty plan and true, without planning: auto-tap is idempotent on
// a funded pool.
//
// `cost` is the cost as the payer will pay it (after the spend-grant
// widening and the Phyrexian strike), and `xValue` its announced X.
// Read-only. Caller must hold g.mu.
//
// The plan counts the mana triggered mana abilities add when it taps a
// source (ADR 0074, amendment of 2026-10-30). A payer that carries a
// plan out asks autoTapFundedLocked instead, which checks it on a clone
// and falls back to a plan without trigger mana.
func (g *Game) autoTapTopUpLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) (tapPlan, ParsedCost, bool) {
	return g.autoTapTopUpWithLocked(controller, cost, xValue, ctx, excluded, prefer, true)
}

// autoTapTopUpWithLocked is autoTapTopUpLocked with the switch for
// trigger mana: `triggerMana` false plans as the planner did before ADR
// 0074's amendment of 2026-10-30, which is the payers' fallback.
//
// Caller must hold g.mu.
func (g *Game) autoTapTopUpWithLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
	triggerMana bool,
) (tapPlan, ParsedCost, bool) {
	return g.autoTapTopUpMemoLocked(controller, cost, xValue, ctx, excluded, prefer, triggerMana, nil, false)
}

// autoTapTopUpMemoLocked is autoTapTopUpWithLocked reading its source
// gathers through `memo` (#6736; nil for none). `probe` is a caller that
// asks only whether the payment can be made, so the plan is not weighed
// against the held cards (keepHeldCardsLocked, #6857): the answer is the
// same either way.
//
// Caller must hold g.mu.
func (g *Game) autoTapTopUpMemoLocked(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
	triggerMana bool,
	memo *ManaSourceMemo,
	probe bool,
) (tapPlan, ParsedCost, bool) {
	// #6227: "You can't spend mana to cast this spell" — no source
	// could pay, so there is no plan to make and nothing to exclude it
	// from. The floating pool answers on its own, and under NoMana it
	// says yes only to a cost with nothing left in it: the convoke taps
	// and the delve exiles covered the whole of the mana. Without this
	// the planner would tap a land for a cast that cannot spend what it
	// makes.
	if ctx.NoMana {
		p := g.playerByIDLocked(controller)
		if p == nil || !p.ManaPool.CanPayFor(cost, xValue, ctx) {
			return nil, ParsedCost{}, false
		}
		return nil, ParsedCost{}, true
	}
	// #2556: "Spend only mana produced by basic lands to cast this
	// spell" — the sources that could not pay are out of every plan
	// below, the pool top-up and the costed pass alike.
	excluded = g.excludeNonQualifyingSourcesLocked(controller, excluded, ctx.SourceOnly)
	// tapaudit17: and the spell itself, when it is a source in hand.
	excluded = g.excludeSpellBeingCastLocked(controller, excluded, ctx)
	// S11-08: and the cost's own (a cast permission's "only mana produced
	// by abilities that caused you to lose life"). Trigger mana is never
	// such mana (a triggered mana ability is not the ability that cost the
	// life), so it is not counted.
	ctx = ctx.narrowedBy(cost)
	if ctx.costSourceOnly != 0 {
		excluded = g.excludeNonQualifyingSourcesLocked(controller, excluded, ctx.costSourceOnly)
		triggerMana = false
	}
	// #3853: the whole wish — #1212's source kinds plus what the spell's
	// riders and colour readings prefer. Ordering only, read by the
	// planner's comparators and the pool's spend order; see
	// autotap_wish.go for the bound.
	wish := g.autoTapWishFor(controller, ctx, prefer)
	wish.noTriggerMana = !triggerMana
	wish.sources = memo
	p := g.playerByIDLocked(controller)
	if p == nil {
		plan, ok := g.autoTapWishedLocked(controller, cost, xValue, excluded, wish)
		return plan, cost.unfolded(), ok
	}
	// own-pool (#9932): lands before the mana a static keeps past this
	// step (autotap_kept_pool.go). Never for a probe: payability is the
	// full pool's.
	if !probe {
		if plan, short, ok := g.keptPoolLastLocked(p, cost, xValue, ctx, excluded, wish); ok {
			return plan, short, true
		}
	}
	return g.autoTapTopUpPoolLocked(p, cost, xValue, ctx, excluded, wish, probe)
}

// autoTapTopUpPoolLocked is autoTapTopUpMemoLocked once the sources are
// screened and the wish is built: the plan that tops up `p.ManaPool`.
// own-pool (#9932) asks it with a `p` whose pool leaves out the mana a
// static keeps (keptPoolLastLocked).
//
// Caller must hold g.mu.
func (g *Game) autoTapTopUpPoolLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	probe bool,
) (tapPlan, ParsedCost, bool) {
	controller := p.ID
	if p.ManaPool.CanPayFor(cost, xValue, ctx) {
		return nil, ParsedCost{}, true
	}
	// The planners below, and the executor that colour-picks against
	// the cost returned, work one requirement at a time, so a folded
	// run is written out for them (#3909).
	cost = cost.unfolded()
	plan, short, ok := g.autoTapTopUpPlanLocked(p, cost, xValue, ctx, excluded, wish, probe)
	if !ok || probe {
		return plan, short, ok
	}
	// tap63 (#8507): a utility source the plan keeps back for an ability
	// nothing left could use is a plain source (autotap_keep_empty.go).
	if alt, altShort, w, eok := g.emptyKeepLocked(p, plan, cost, xValue, ctx, excluded, wish); eok {
		plan, short, wish = alt, altShort, w
	}
	// #7562: a Spawn is sacrificed before a Treasure on a generic pip. An
	// ordinary plan pays `short`, X already counted; a costed one pays the
	// whole cost.
	x := 0
	if slices.ContainsFunc(plan, func(e plannedTap) bool { return e.Costed }) {
		x = xValue
	}
	// tap130 (#10361): a permanent tapped for a smaller row of its own, where its
	// fuller row pays a Treasure's share (autotap_fuller_row.go).
	if alt := g.fullerRowForSacrificeLocked(controller, plan, short, x, excluded, wish); !samePlan(alt, plan) && g.planFundsLocked(p, alt, short, cost, xValue, ctx) {
		plan = alt
	}
	if alt := g.spawnForTreasureLocked(controller, plan, short, x, excluded, wish); !samePlan(alt, plan) && g.planFundsLocked(p, alt, short, cost, xValue, ctx) {
		plan = alt
	}
	// #7919: a painland's, a Talisman's or Grand Coliseum's {C} pays where
	// its painful colour was booked beside a source that makes the colour.
	if alt := g.painlessHalfLocked(controller, plan, short, x, excluded, wish); !samePlan(alt, plan) && g.planFundsLocked(p, alt, short, cost, xValue, ctx) {
		plan = alt
	}
	// tap60 (#8466): a held card the plan strands, kept by a payment from
	// another set of permanents more than one choice away
	// (autotap_held_subset.go).
	if alt, altShort, ok := g.heldSubsetLocked(p, plan, cost, xValue, excluded, wish); ok && g.planFundsLocked(p, alt, altShort, cost, xValue, ctx) {
		plan, short = alt, altShort
	}
	return plan, short, true
}

// autoTapTopUpPlanLocked is autoTapTopUpMemoLocked's plan for an unfolded
// `cost` the floating pool cannot pay on its own: the ordinary planner's,
// weighed against its retries, else the costed planner's.
//
// Caller must hold g.mu.
func (g *Game) autoTapTopUpPlanLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	probe bool,
) (tapPlan, ParsedCost, bool) {
	plan, short, ok := g.autoTapTopUpPlanFirstLocked(p, cost, xValue, ctx, excluded, wish, probe)
	// tap70 (#8641): under a mana-burn static, the plan that floats least
	// (autotap_burn.go).
	if ok && !probe {
		plan = g.lessBurnPlanLocked(p, plan, short, cost, xValue, ctx, excluded, wish)
	}
	return plan, short, ok
}

// autoTapTopUpPlanFirstLocked is autoTapTopUpPlanLocked before tap70's
// burn step.
//
// Caller must hold g.mu.
func (g *Game) autoTapTopUpPlanFirstLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	wish *autoTapWish,
	probe bool,
) (tapPlan, ParsedCost, bool) {
	controller := p.ID
	// tap86 (#9323): the shortfalls weighed for the held cards first
	// (autotap_pool_credit_held.go).
	shorts := g.heldRankedShortfallsLocked(p, poolShortfalls(p.ManaPool, cost, xValue, ctx), cost, xValue, excluded, wish, probe)
	for _, short := range shorts {
		if plan, ok, spends := g.autoTapWishedDearLocked(controller, short, 0, excluded, wish); ok {
			firstTaps := plannedPermanents(plan)
			// #6857, #6858: a plan of the same cost that leaves more of
			// the held cards payable, or taps fewer utility sources, and
			// spends nothing more. Kept only when it funds the cost.
			if !probe {
				// tapaudit8: a plan of plain sources that spends nothing
				// dear the first plan did, where no Signet is at hand for
				// #6779's costed retry below.
				if spends.dear {
					if cheap, cok := g.fewerDearPlainLocked(controller, plan, short, excluded, wish); cok && g.planFundsLocked(p, cheap, short, cost, xValue, ctx) {
						plan, spends = cheap, spendsOf(cheap, gatherWishedSources(g, controller, excluded, wish))
					}
				}
				if better := g.keepHeldCardsLocked(controller, plan, short, excluded, wish); !samePlan(better, plan) && g.planFundsLocked(p, better, short, cost, xValue, ctx) {
					plan, spends = better, spendsOf(better, gatherWishedSources(g, controller, excluded, wish))
				}
				// tap49 (#8212): and the plan with every permanent this one
				// taps left out, which no single step of the climb reaches
				// (autotap_held_disjoint.go).
				if better := g.disjointHeldLocked(controller, plan, short, excluded, wish); !samePlan(better, plan) && g.planFundsLocked(p, better, short, cost, xValue, ctx) {
					plan, spends = better, spendsOf(better, gatherWishedSources(g, controller, excluded, wish))
				}
				// The plans that hill-climb cannot reach: every Keep
				// source left out at once, and a permanent tapped for
				// less than it makes left out (autotap_costed_better.go).
				if better, ok := g.fullerPlanLocked(controller, plan, short, excluded, wish); ok && g.planFundsLocked(p, better, short, cost, xValue, ctx) {
					plan, spends = better, spendsOf(better, gatherWishedSources(g, controller, excluded, wish))
				}
				// #7675: a dear source is unavoidable, and a {2/R} pip paid
				// with two plain mana may still spare a second
				// (autotap_twobrid.go). Asked last, so the plan it has to
				// match is the one weighed for the held cards.
				if spends.dear {
					if cheap, cok := g.lessDearTwobridLocked(controller, plan, short, excluded, wish); cok && g.planFundsLocked(p, cheap, short, cost, xValue, ctx) {
						plan = cheap
						if better := g.keepHeldCardsLocked(controller, plan, short, excluded, wish); !samePlan(better, plan) && g.planFundsLocked(p, better, short, cost, xValue, ctx) {
							plan = better
						}
						spends = spendsOf(plan, gatherWishedSources(g, controller, excluded, wish))
					}
				}
			}
			// #6834: the plan taps a utility land, a rock or a mana
			// creature (#6690's Keep), and a Signet the plain lands fund
			// might pay instead. Ask the costed planner with every Keep
			// and dear candidate left out, so its plan taps none of them,
			// and keep it when the payment would fund the cost with it.
			if spends.keep {
				if cplan, cok := g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, plainSource); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
					// tapaudit10: the costed planner books a costed ability
					// in every plan, so where plain sources alone pay it may
					// fund a filter land it does not need. The plain plan over
					// the same candidates is kept when it taps no more
					// permanents.
					if !probe {
						// tap38 (#8018): weighed for the held cards as the
						// costed plan below is. It paid Sol Ring with Flooded
						// Grove's {C} beside Delighted Halfling and stranded
						// a held Pongify the Forest and the Grove could pay.
						if alt, aok := g.plainKeepingLocked(controller, short, excluded, wish); aok && plannedPermanents(alt) <= plannedPermanents(cplan) &&
							g.keepRetryKeepsHeldLocked(p, plan, alt, keepRetryPaid(p, cost, xValue), excluded, wish) && g.planFundsLocked(p, alt, short, cost, xValue, ctx) {
							return alt, short, true
						}
						// tap20 (#7435): weighed as #6779's costed plan
						// below is. It funded Rakdos Signet from Sol Ring
						// and floated a {C} where Exotic Orchard funds it.
						if better, bok := g.betterCostedLocked(p, cplan, cost, xValue, excluded, wish); bok && g.planFundsLocked(p, better, cost, cost, xValue, ctx) {
							cplan = better
						}
						// tap76 (#8734): one more tap that floats a costed
						// source's spare for a held card.
						if more, mok := g.floatCostedOneMoreLocked(p, cplan, cost, xValue, ctx, excluded, wish); mok {
							cplan = more
						}
					}
					// tap32 (#7815): a costed plan that leaves fewer held
					// cards payable than the plan it replaces is not taken
					// (autotap_keep_held.go).
					if probe || g.keepRetryKeepsHeldLocked(p, plan, cplan, keepRetryPaid(p, cost, xValue), excluded, wish) {
						return cplan, cost, true
					}
				}
				// tap20: one Keep source is unavoidable, and a Signet may
				// still spare a second (autotap_keep_second.go).
				if !probe && !spends.dear {
					if cplan, cok := g.fewerKeepCostedLocked(p, plan, cost, xValue, excluded, wish); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
						return cplan, cost, true
					}
				}
			}
			// #6779: the plan spends a Treasure, life or the like, and
			// the costed planner is asked only when no plan exists, so a
			// Signet that could pay instead was never considered. Ask it
			// with every dear candidate left out, and keep its plan when
			// the payment would fund the cost with it.
			if spends.dear {
				if cplan, cok := g.autoTapCostedKeepingLocked(p, cost, xValue, excluded, wish, cheapSource); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
					// tap12 (#7163): the costed plan is weighed for the
					// held cards as the fallback's is: it took a
					// Talisman's {C} where a Mountain pays the same.
					if !probe {
						if better, bok := g.betterCostedLocked(p, cplan, cost, xValue, excluded, wish); bok && g.planFundsLocked(p, better, cost, cost, xValue, ctx) {
							cplan = better
						}
					}
					return cplan, cost, true
				}
				// tapaudit7 (#7030): one dear candidate is unavoidable, and
				// a Signet may still spare a second.
				if !probe {
					if cplan, cok := g.lessDearCostedLocked(p, plan, cost, xValue, excluded, wish); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
						// tap16 (#7293): weighed as the cheap costed plan
						// above is. It funded a Signet from a Swamp and
						// floated a bounce land's spare.
						if better, bok := g.betterCostedLocked(p, cplan, cost, xValue, excluded, wish); bok && g.planFundsLocked(p, better, cost, cost, xValue, ctx) {
							cplan = better
						}
						return cplan, cost, true
					}
				}
			}
			// tap65 (#8556): the plan leaves a held card payable only with
			// life or a Treasure, and a costed plan keeps it free
			// (autotap_held_free.go).
			if !probe && !spends.dear {
				if cplan, cok := g.freeHeldCostedLocked(p, plan, cost, xValue, excluded, wish); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
					return cplan, cost, true
				}
			}
			// #6931: the plan taps the lands a Signet needed and
			// strands it. A costed plan that funds it and leaves more
			// mana is kept when the payment would fund the cost with it.
			if !probe {
				if cplan, cok := g.unstrandCostedLocked(p, plan, firstTaps, short, cost, xValue, excluded, wish); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
					// tap86 (#9305): and one more tap that floats the
					// funded source's spare for a held card, as the Keep
					// retry's costed plan gets above.
					if more, mok := g.floatCostedOneMoreLocked(p, cplan, cost, xValue, ctx, excluded, wish); mok {
						cplan = more
					}
					return cplan, cost, true
				}
			}
			// tap76 (#8734): the plain plan leaves a held card stranded
			// that one more tap funding a filter land or a Signet keeps
			// castable with the mana it floats. Only from an empty pool,
			// where the costed plan pays the cost the plain plan paid.
			if !probe && !spends.dear && p.ManaPool.Total() == 0 {
				if cplan, cok := g.floatCostedOneMoreLocked(p, plan, cost, xValue, ctx, excluded, wish); cok {
					return cplan, cost, true
				}
			}
			return plan, short, true
		}
	}
	// #2455: no plan from the sources that owe nothing. One that funds a
	// Signet's {1} (or a filter land's {W/U}) from the plan's other
	// sources and the floating pool pays the WHOLE cost, so the cost
	// itself is what the executor colour-picks against.
	if plan, ok := g.autoTapCostedLocked(p, cost, xValue, excluded, wish); ok {
		// The checks the ordinary plan gets above (Keep, held cards,
		// overshoot), for the costed plan: autotap_costed_better.go.
		if !probe {
			// tap11 (#7143): #6779's and #7030's retries, which the
			// ordinary plan gets above, for a costed plan that spends
			// a Treasure or the like: a longer Signet chain may pay
			// without it.
			if cplan, cok := g.lessDearFallbackLocked(p, plan, cost, xValue, excluded, wish); cok && g.planFundsLocked(p, cplan, cost, cost, xValue, ctx) {
				plan = cplan
			}
			if better, bok := g.betterCostedLocked(p, plan, cost, xValue, excluded, wish); bok && g.planFundsLocked(p, better, cost, cost, xValue, ctx) {
				plan = better
			}
			// tap76 (#8734): one more tap that floats a costed source's
			// spare for a held card (autotap_held_float_costed.go).
			if more, mok := g.floatCostedOneMoreLocked(p, plan, cost, xValue, ctx, excluded, wish); mok {
				plan = more
			}
		}
		return plan, cost, true
	}
	// #7326: the last resort, a permanent tapped for mana and then
	// sacrificed for more (a Ramos artifact): autotap_paired.go.
	return g.autoTapPairedLocked(controller, pairedAsk{shorts: poolShortfalls(p.ManaPool, cost, xValue, ctx),
		p: p, pool: p.ManaPool, cost: cost, xValue: xValue, probe: probe}, excluded, wish)
}

// AutoTapTopUpForEffectExcluding reports whether `controller` can pay
// `cost` from the floating pool and an auto-tap plan together (ADR
// 0118 §1), the question the engine's auto-tap payers ask. It is the
// legal-move enumerator's affordability probe, so the move list, the
// ready ring and the payment agree.
//
// `cost` is the cost as paid (CostAsPaidByForEffect), and `spend` the
// context the payment spends the pool under. For callers already
// under g.mu (the enumerator runs inside ReadSnapshot). Read-only.
func (g *Game) AutoTapTopUpForEffectExcluding(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
) bool {
	_, _, ok := g.autoTapTopUpMemoLocked(controller, cost, xValue, spend, excluded, 0, true, nil, true)
	return ok
}

// AutoTapTopUpForEffectExcludingMemo is AutoTapTopUpForEffectExcluding
// with the pass's source memo (#6736): the same answer, with the seat's
// mana sources gathered once per pass instead of once per question. A
// nil memo is AutoTapTopUpForEffectExcluding.
func (g *Game) AutoTapTopUpForEffectExcludingMemo(
	memo *ManaSourceMemo,
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
) bool {
	_, _, ok := g.autoTapTopUpMemoLocked(controller, cost, xValue, spend, excluded, 0, true, memo, true)
	return ok
}

// AutoTapPlanToppingUp is AutoTapPlanPreferringExcluding with the pool
// top-up: the sources the engine's auto-tapper would spend once the
// floating pool has paid what it can, each described. An empty plan
// with true means the pool covers the cost on its own. The lobby's
// /autotap preview is the caller, so the preview names exactly the
// taps the auto-tapped cast will make.
func (g *Game) AutoTapPlanToppingUp(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) ([]AutoTapPlanEntry, bool) {
	var (
		out []AutoTapPlanEntry
		ok  bool
	)
	g.ReadSnapshot(func() {
		var plan tapPlan
		plan, _, ok = g.autoTapTopUpLocked(controller, cost, xValue, spend, excluded, prefer)
		if ok {
			out = g.describePlanLocked(controller, plan, spend)
		}
	})
	return out, ok
}

// AutoTapPlanToppingUpForEffect is AutoTapPlanToppingUp for a caller
// already under g.mu (the legal-move enumerator runs inside
// ReadSnapshot), with no source wish. Read-only: the enumerator asks it
// what a cast's payment would spend (#6677, #6678), never to pay.
func (g *Game) AutoTapPlanToppingUpForEffect(
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
) ([]AutoTapPlanEntry, bool) {
	return g.AutoTapPlanToppingUpForEffectMemo(nil, controller, cost, xValue, spend, excluded)
}

// AutoTapPlanToppingUpForEffectMemo is AutoTapPlanToppingUpForEffect
// gathering through `memo` (#7005; nil for none): the same plan, with a
// cast's sources gathered once for all of one cast move's keep-lock
// probes (NewCastManaSourceMemo) instead of once per probe.
func (g *Game) AutoTapPlanToppingUpForEffectMemo(
	memo *ManaSourceMemo,
	controller uuid.UUID,
	cost ParsedCost,
	xValue int,
	spend ManaSpendContext,
	excluded map[uuid.UUID]bool,
) ([]AutoTapPlanEntry, bool) {
	plan, _, ok := g.autoTapTopUpMemoLocked(controller, cost, xValue, spend, excluded, 0, true, memo, false)
	if !ok {
		return nil, false
	}
	return g.describePlanLocked(controller, plan, spend), true
}

// planFundsLocked reports whether carrying out `plan` would leave
// `p`'s pool able to pay `cost` under `ctx` (#2461). It carries the
// plan out on a throwaway clone of the game (cloneLocked, the undo
// stack's deep copy) and asks the clone's pool, so the live game is
// untouched whatever the answer.
//
// Every auto-tap payer asks it between planning and materialising, so
// a payment the plan cannot fund is refused BEFORE anything is tapped:
// CastSpellParams.AutoTap's all-or-nothing promise. The planner and
// the executor are two halves that have to agree on which slot pays
// which pip, and when they did not (#2461: a bounce land's {U} booked
// twice) the cast tapped the land, floated its mana and then refused.
// The planner is fixed; this keeps the next disagreement from
// stranding a board.
//
// The clone runs the real executor, so it sees what the live run will
// see: the CR 614 window on the production, the triggered mana
// abilities, a sacrifice, a pain rider. An effect error raised inside
// it is logged and counted for the clone as well; nothing else leaves
// the clone.
//
// An empty plan is not cloned for. Caller must hold g.mu.
func (g *Game) planFundsLocked(p *Player, plan tapPlan, short, cost ParsedCost, xValue int, ctx ManaSpendContext) bool {
	if len(plan) == 0 {
		return p.ManaPool.CanPayFor(cost, xValue, ctx)
	}
	trial, lent := g.cloneForTrialLocked()
	defer g.returnTrialLog(lent)
	tp := trial.playerByIDLocked(p.ID)
	if tp == nil {
		return false
	}
	trial.materializePlanInLocked(tp, plan, short, ctx)
	return tp.ManaPool.CanPayFor(cost, xValue, ctx)
}

// autoTapFundedLocked is the plan an auto-tap payer carries out: the
// top-up plan (autoTapTopUpLocked) that the clone check (planFundsLocked)
// says funds `cost`, or false. Every payer that materialises a plan asks
// this, so a refusal leaves nothing tapped (#2461).
//
// ADR 0074, amendment of 2026-10-30, item 8: the plan counts trigger
// mana, judged against the board before the payment, and the executor
// judges each trigger at its own tap. The two differ only when an earlier
// step of the same payment changes a trigger's condition, such as a
// sacrifice in the plan that removes the trigger's permanent. When the
// plan does not fund the cost (or none was found) and a mana trigger
// exists, the payer plans once more without trigger mana, which is
// exactly the planner before the amendment, and checks that plan instead.
// Every board that paid before still pays, and trigger mana is counted
// whenever it really arrives.
//
// `cost`, `xValue` and `ctx` are what the payer pays: they are both the
// cost planned and the cost the clone must fund.
//
// Caller must hold g.mu.
func (g *Game) autoTapFundedLocked(
	p *Player,
	cost ParsedCost,
	xValue int,
	ctx ManaSpendContext,
	excluded map[uuid.UUID]bool,
	prefer ManaSourceKinds,
) (tapPlan, ParsedCost, bool) {
	plan, short, ok := g.autoTapTopUpLocked(p.ID, cost, xValue, ctx, excluded, prefer)
	if ok && g.planFundsLocked(p, plan, short, cost, xValue, ctx) {
		return plan, short, true
	}
	// On a board with no mana trigger the second plan would be the first.
	if !g.manaTriggersExistLocked() {
		return nil, ParsedCost{}, false
	}
	plan, short, ok = g.autoTapTopUpWithLocked(p.ID, cost, xValue, ctx, excluded, prefer, false)
	if ok && g.planFundsLocked(p, plan, short, cost, xValue, ctx) {
		return plan, short, true
	}
	return nil, ParsedCost{}, false
}

// sourceSlot is which source kind a pool credit must come from: any
// (an ordinary slot or generic), a snow source (an {S}, or a slot widened
// to snow mana), or a legendary source (an {L}, S82 #6479).
type sourceSlot uint8

const (
	anySource sourceSlot = iota
	sourceSnow
	sourceLegendary
	// sourceRainbow is a {Z}'s: mana from a source that could add two or
	// more colours (S8-19).
	sourceRainbow
)
