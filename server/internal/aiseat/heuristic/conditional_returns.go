package heuristic

import (
	"reflect"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// conditional_returns.go is Config.PriceConditionalReturns (#8543): a
// declared reanimation with terms (TargetPurpose.ReturnTerms), priced with
// them. Victimize returns two creature cards, tapped, only for a creature
// sacrificed as it resolves; Footsteps of the Goryo's creature is
// sacrificed at the next end step, without haste; Sheoldred's Restoration
// gains its life when kicked; Dose of Dawnglow blights 2 outside its
// caster's main phase; Proclamation of Rebirth takes mana value 1 or less.
// They declared no return, so the cast was a mana-value proxy and every
// plan that asks "does this card reanimate?" said no.
//
// `reanimates` and `purposeReanimates` still answer no for such a card: a
// reader that knows nothing of terms must not count the return. The ones
// that read them:
//
//   - the cast (returnTermsPick, returnTermsCost): the picks, less the
//     cheapest creature Victimize would take, by the price the bot's own
//     answer to that sacrifice uses (edictPickLoss). With no creature to
//     give up the cast does nothing and is declined, and it is not made
//     for returns worth less than the creature;
//   - the plans around it: a card put into the graveyard
//     (graveyardPlan.conditional) or spent out of it (reanimationFuel), a
//     discard (discardGains, keepsDiscardToReturn), a card returned to
//     hand (reanimationTargetLoss) or exiled (exileLendsValue), and a
//     tutor (tutorReanimationValue);
//   - an opponent's such spell on the stack (reanimatedThreat).
//
// Off (the baseline and `heuristic-without:PriceConditionalReturns`) the
// view loses the declarations (withoutReturnTerms), as before #8543.

// purposeReturnTerms is the terms of ps's declared reanimation, nil when it
// declares none or an unconditional one.
func purposeReturnTerms(ps *protocol.PurposeView) *protocol.ReturnTermsView {
	if ps == nil || ps.Targets == nil {
		return nil
	}
	for i := range *ps.Targets {
		if e := &(*ps.Targets)[i]; e.Reanimates && e.ReturnTerms != nil {
			return e.ReturnTerms
		}
	}
	return nil
}

// cardReturnTerms is purposeReturnTerms for what card c does as it resolves.
func cardReturnTerms(c *protocol.CardView) *protocol.ReturnTermsView {
	if c == nil || c.Unimplemented || isLand(c) {
		return nil
	}
	return purposeReturnTerms(c.Purpose)
}

// returnCount is how many cards a return with terms rt must name.
func returnCount(rt *protocol.ReturnTermsView) int { return max(rt.Cards, 1) }

// enteredOnlyValue is what creature card c does by entering and nothing
// else: its enters effect and removal, and the bot's creature-enter payoffs.
func (p *Policy) enteredOnlyValue(st *state, c *protocol.CardView) float64 {
	v := p.entersValue(st, c, cardPurpose(c)) + p.enterRemovalValue(st, entersRemoves(c))
	if p.cfg.ReturnsPayEnters {
		v += st.creatureEnterPayoff(p.cfg)
	}
	return v
}

// returnTermsWorth is what creature card c, worth `worth` on the
// battlefield, is worth to a return with terms rt, before any sacrifice:
// nothing over its mana value limit, and only its entering when it is
// sacrificed at the end step.
func (p *Policy) returnTermsWorth(st *state, rt *protocol.ReturnTermsView, c *protocol.CardView, worth float64) float64 {
	if !isCreature(c) || rt.MaxManaValue > 0 && manaValue(c.ManaCost, 0) > rt.MaxManaValue {
		return 0
	}
	if rt.SacrificedAtEndStep {
		return min(worth, p.enteredOnlyValue(st, c))
	}
	return worth
}

// cheapestSacrifice is what the creature the bot would give up to its own
// spell's sacrifice costs it, by the price its answer to that prompt uses
// (the edict pick in choices.go). False with no creature to give up.
func (p *Policy) cheapestSacrifice(st *state) (float64, bool) {
	best, found := 0.0, false
	for _, c := range st.bfCards() {
		id := c.InstanceID
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		ids := []string{id}
		cost := max(p.edictPickLoss(st, ids, func(id string) *protocol.CardView { return st.bf[id] })-p.sacrificePickPayoffs(st, ids), 0)
		if !found || cost < best {
			best, found = cost, true
		}
	}
	return best, found
}

// returnTermsTotal is the most a spell with terms rt would bring back from
// `cards`, each priced by worth, less the creature it sacrifices, after
// `skip` better returns have taken theirs. Zero when it can't name enough
// cards, has nothing to sacrifice, or would lose by it.
func (p *Policy) returnTermsTotal(st *state, rt *protocol.ReturnTermsView, cards []*protocol.CardView, skip int, worth func(*protocol.CardView) float64) float64 {
	var worths []float64
	for _, c := range cards {
		if v := p.returnTermsWorth(st, rt, c, worth(c)); v > 0 {
			worths = append(worths, v)
		}
	}
	n := returnCount(rt)
	if len(worths) < skip+n {
		return 0
	}
	slices.Sort(worths)
	slices.Reverse(worths)
	total := 0.0
	for _, v := range worths[skip : skip+n] {
		total += v
	}
	if rt.SacrificesCreature {
		cost, ok := p.cheapestSacrifice(st)
		if !ok {
			return 0
		}
		total -= cost
	}
	return max(total, 0)
}

// graveyardCards are the graveyard cards ids name, `without` left out.
func (st *state) graveyardCards(ids []string, without string) []*protocol.CardView {
	var out []*protocol.CardView
	for _, id := range ids {
		if c := st.graveyard[id]; c != nil && id != without {
			out = append(out, c)
		}
	}
	return out
}

// returnTermsReady is the terms and the legal targets now of hand card id,
// a reanimation with terms the bot has the mana for; nil otherwise. It is
// reanimationReady's reading for such a spell.
func (st *state) returnTermsReady(cfg Config, id string) (*protocol.ReturnTermsView, []string) {
	c := st.mine[id]
	rt := cardReturnTerms(c)
	if rt == nil || c.AdditionalCost != nil || st.manaShort(cfg, c, st.manaSources(), "") > 0 {
		return nil, nil
	}
	if c.LegalTargets != nil {
		return rt, c.LegalTargets.Cards
	}
	// It can't be cast now: one creature card short of Victimize's two.
	var ids []string
	for _, g := range st.myGraveyardCards() {
		if isCreature(g) {
			ids = append(ids, g.InstanceID)
		}
	}
	return rt, ids
}

// returnTermsDiscardGain is what discarding creature card c adds to what
// hand card `by` would bring back.
func (p *Policy) returnTermsDiscardGain(st *state, by string, c *protocol.CardView) float64 {
	rt, ids := st.returnTermsReady(p.cfg, by)
	if rt == nil {
		return 0
	}
	yard := st.graveyardCards(ids, "")
	return p.returnTermsTotal(st, rt, append(slices.Clone(yard), c), 0, st.returnedWorth) -
		p.returnTermsTotal(st, rt, yard, 0, st.returnedWorth)
}

// returnTermsKeepGain is what graveyard card c adds to what hand card `by`
// would bring back.
func (p *Policy) returnTermsKeepGain(st *state, by string, c *protocol.CardView) float64 {
	rt, ids := st.returnTermsReady(p.cfg, by)
	if rt == nil || !slices.Contains(ids, c.InstanceID) {
		return 0
	}
	return p.returnTermsTotal(st, rt, st.graveyardCards(ids, ""), 0, st.returnedWorth) -
		p.returnTermsTotal(st, rt, st.graveyardCards(ids, c.InstanceID), 0, st.returnedWorth)
}

// returnTermsTargetLoss is targetLoss for hand spell h, a return with
// terms.
func (p *Policy) returnTermsTargetLoss(st *state, h, c *protocol.CardView) float64 {
	rt := cardReturnTerms(h)
	if rt == nil || h.LegalTargets == nil || !slices.Contains(h.LegalTargets.Cards, c.InstanceID) {
		return 0
	}
	worth := func(g *protocol.CardView) float64 { return p.returnedPermanentValue(st, g) }
	return p.returnTermsTotal(st, rt, st.graveyardCards(h.LegalTargets.Cards, ""), 0, worth) -
		p.returnTermsTotal(st, rt, st.graveyardCards(h.LegalTargets.Cards, c.InstanceID), 0, worth)
}

// conditionalPlan is one return with terms among the bot's graveyard plans:
// how soon it comes (graveyardPlan.share) and its terms.
type conditionalPlan struct {
	share float64
	terms *protocol.ReturnTermsView
}

// conditionalPlans are the returns with terms the bot's graveyard plans
// hold: the spells in its hand, and at graveyardPickSoon the ones search ch
// offers.
func (st *state) conditionalPlans(ch *protocol.PendingChoiceView) []conditionalPlan {
	var out []conditionalPlan
	add := func(cards []protocol.CardView, share float64) {
		for i := range cards {
			if rt := cardReturnTerms(&cards[i]); rt != nil {
				out = append(out, conditionalPlan{share: share, terms: rt})
			}
		}
	}
	add(st.seatHand(), graveyardSearchReady)
	if ch != nil {
		add(ch.Options, graveyardPickSoon)
	}
	return out
}

// conditionalPlanShare is what creature card c, worth `worth(c)` on the
// battlefield, is worth to plan cp in the bot's graveyard: its own share of
// the return, less its share of the sacrifice. The second result is the
// card it would take the place of, the worst the plan already names. False
// when the plan can't return it.
func (p *Policy) conditionalPlanShare(st *state, cp conditionalPlan, c *protocol.CardView, worth func(*protocol.CardView) float64) (float64, float64, bool) {
	w := p.returnTermsWorth(st, cp.terms, c, worth(c))
	n := returnCount(cp.terms)
	var others []float64
	for _, g := range st.myGraveyardCards() {
		if g.InstanceID == c.InstanceID || p.cfg.GraveyardLeaversWorthless && g.LeavesGraveyard {
			continue
		}
		if v := p.returnTermsWorth(st, cp.terms, g, worth(g)); v > 0 {
			others = append(others, v)
		}
	}
	if w <= 0 || len(others) < n-1 {
		return 0, 0, false
	}
	var each float64
	if cp.terms.SacrificesCreature {
		cost, ok := p.cheapestSacrifice(st)
		if !ok {
			return 0, 0, false
		}
		each = cost / float64(n)
	}
	if w <= each {
		return 0, 0, false
	}
	had := 0.0
	if len(others) >= n {
		slices.Sort(others)
		had = max(others[len(others)-n]-each, 0)
	}
	return w - each, had, true
}

// withConditionalReturns adds the bot's returns with terms to pl.
func (p *Policy) withConditionalReturns(st *state, ch *protocol.PendingChoiceView, pl graveyardPlan) graveyardPlan {
	plans := st.conditionalPlans(ch)
	if len(plans) == 0 {
		return pl
	}
	pl.conditional = func(c *protocol.CardView) float64 {
		worth := func(g *protocol.CardView) float64 { return pl.worthOf(st, g) }
		best := 0.0
		for _, cp := range plans {
			if w, had, ok := p.conditionalPlanShare(st, cp, c, worth); ok {
				best = max(best, cp.share*(max(w-had, 0)+graveyardPickBackup*min(w, had)))
			}
		}
		return best
	}
	return pl
}

// conditionalReturnFuel is what graveyard card c, spent, costs the bot's
// returns with terms, before reanimationFuelShare.
func (p *Policy) conditionalReturnFuel(st *state, c *protocol.CardView) float64 {
	best := 0.0
	for _, cp := range st.conditionalPlans(nil) {
		if w, _, ok := p.conditionalPlanShare(st, cp, c, st.w.CreatureValue); ok {
			best = max(best, cp.share*w)
		}
	}
	return best
}

// conditionalReturnLoss is reanimationLoss for the bot's returns with
// terms: what exiling c leaves the best of them short.
func (p *Policy) conditionalReturnLoss(st *state, c *protocol.CardView) float64 {
	if c.Owner != st.me || !isCreature(c) {
		return 0
	}
	yard := st.myGraveyardCards()
	rest := slices.DeleteFunc(slices.Clone(yard), func(g *protocol.CardView) bool { return g.InstanceID == c.InstanceID })
	worst := 0.0
	for _, cp := range st.conditionalPlans(nil) {
		worst = max(worst, p.returnTermsTotal(st, cp.terms, yard, 0, st.w.CreatureValue)-
			p.returnTermsTotal(st, cp.terms, rest, 0, st.w.CreatureValue))
	}
	return worst
}

// returnTermsPick prices graveyard pick id of an entry whose terms change
// what the card is worth there: one sacrificed at the end step by its
// entering, and one that enters tapped without the block
// reanimatedBlockerValue credits. False for any other entry.
func (p *Policy) returnTermsPick(st *state, id string, e *protocol.TargetPurposeView) (float64, bool) {
	if e == nil || !e.Reanimates || e.ReturnTerms == nil {
		return 0, false
	}
	c := st.graveyard[id]
	if c == nil || !isCreature(c) {
		return 0, false
	}
	switch rt := e.ReturnTerms; {
	case rt.SacrificedAtEndStep:
		return p.enteredOnlyValue(st, c), true
	case rt.Tapped:
		v, ok := p.returnedCardValue(st, id, e)
		if !ok {
			v, ok = p.reanimationValue(st, id, e)
		}
		if !ok {
			return 0, false
		}
		return v - p.reanimatedBlockerValue(st, p.planeswalkerBody(st.returnedBody(c))), true
	}
	return 0, false
}

// inOwnMainPhase reports whether it is seat's own main phase.
func (st *state) inOwnMainPhase(seat string) bool {
	return st.isActive(seat) && (st.step == "precombat_main" || st.step == "postcombat_main")
}

// returnTermsCost is what the cast of card takes from the bot by its
// return's terms: the creature it sacrifices, the blight outside its main
// phase, less the life a kicked cast gains. A non-empty reason declines the
// cast, which would do nothing.
func (p *Policy) returnTermsCost(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	rt := cardReturnTerms(card)
	if rt == nil {
		return 0, ""
	}
	var cost float64
	if rt.SacrificesCreature {
		c, ok := p.cheapestSacrifice(st)
		if !ok {
			return 0, "cast declined: it returns nothing with no creature to sacrifice (#8543)"
		}
		cost += c
	}
	picks := make([]string, 0, len(cp.Targets))
	for _, t := range cp.Targets {
		picks = append(picks, t.ID)
	}
	if rt.OffMainBlight > 0 && !st.inOwnMainPhase(st.me) {
		cost += st.offMainBlightCost(rt.OffMainBlight, st.me, st.graveyardCards(picks, ""))
	}
	if kickedGainsLife(card.Purpose, cp) && st.seat != nil && !st.seat.CantGainLife && !st.seat.LifeTotalLocked {
		gain := 0
		for _, g := range st.graveyardCards(picks, "") {
			gain += manaValue(g.ManaCost, 0)
		}
		if gain > 0 {
			cost -= st.w.LifeCostValue(st.myLife()+gain, gain)
		}
	}
	return cost, ""
}

// offMainBlightCost is what a blight of n costs seat: the least any of its
// creatures loses to the counters, the ones just returned among them.
func (st *state) offMainBlightCost(n int, seat string, returned []*protocol.CardView) float64 {
	best, found := 0.0, false
	see := func(c *protocol.CardView) {
		if !isCreature(c) {
			return
		}
		if v := st.blightCounterCost(c, n); !found || v < best {
			best, found = v, true
		}
	}
	for _, c := range st.bfCards() {
		if c.Controller == seat {
			see(c)
		}
	}
	for _, c := range returned {
		see(c)
	}
	return best
}

// kickedGainsLife reports whether cast cp of a card that declares pu gains
// the life its target's mana value would otherwise cost.
func kickedGainsLife(pu *protocol.PurposeView, cp castParams) bool {
	rt := purposeReturnTerms(pu)
	return rt != nil && rt.KickedGainsLife && len(cp.OptionalCosts) > 0
}

// blightCounters is how many -1/-1 counters blight prompt ch puts on its
// pick: what the resolving spell declares, else one, since the prompt does
// not say.
func (st *state) blightCounters(cfg Config, ch *protocol.PendingChoiceView) int {
	if cfg.PriceConditionalReturns {
		for _, c := range []*protocol.CardView{st.stack[ch.Source], st.graveyard[ch.Source]} {
			if rt := cardReturnTerms(c); rt != nil && rt.OffMainBlight > 0 {
				return rt.OffMainBlight
			}
		}
	}
	return 1
}

// threatUnderTerms is what an opponent's return with terms, worth `total`
// in bodies, leaves its caster: nothing it keeps when the creatures are
// sacrificed at the end step or it has none to sacrifice now, else less the
// creature it gives up and the blight.
func (st *state) threatUnderTerms(rt *protocol.ReturnTermsView, caster string, returned []*protocol.CardView, total float64) float64 {
	if rt.SacrificedAtEndStep {
		return 0
	}
	if rt.SacrificesCreature {
		cost, found := 0.0, false
		for _, c := range st.bfCards() {
			if c.Controller != caster || !isCreature(c) {
				continue
			}
			if v := st.permanentValue(c); !found || v < cost {
				cost, found = v, true
			}
		}
		if !found {
			return 0
		}
		total -= cost
	}
	if rt.OffMainBlight > 0 && !st.inOwnMainPhase(caster) {
		total -= st.offMainBlightCost(rt.OffMainBlight, caster, returned)
	}
	return max(total, 0)
}

// withoutReturnTerms is v with every reanimation that carries terms taken
// off the cards and their rows, for Config.PriceConditionalReturns off.
func withoutReturnTerms(v protocol.GameView) protocol.GameView {
	return withoutReturnTermsWhere(v, func(*protocol.CardView, *protocol.ReturnTermsView) bool { return true })
}

// withoutReturnTermsWhere is v with the reanimations with terms that drop
// names taken off the cards and their rows.
func withoutReturnTermsWhere(v protocol.GameView, drop func(*protocol.CardView, *protocol.ReturnTermsView) bool) protocol.GameView {
	strip := func(cards []protocol.CardView) []protocol.CardView {
		copied := false
		for i := range cards {
			c := cards[i]
			if !declaresReturnTerms(&c) {
				continue
			}
			dropped := func(rt *protocol.ReturnTermsView) bool { return drop(&cards[i], rt) }
			c.Purpose = undeclaredReturnWhere(c.Purpose, dropped)
			c.AbilityRows = slices.Clone(c.AbilityRows)
			for j := range c.AbilityRows {
				c.AbilityRows[j].Purpose = undeclaredReturnWhere(c.AbilityRows[j].Purpose, dropped)
			}
			c.ActivatedAbilities = slices.Clone(c.ActivatedAbilities)
			for j := range c.ActivatedAbilities {
				c.ActivatedAbilities[j].Purpose = undeclaredReturnWhere(c.ActivatedAbilities[j].Purpose, dropped)
			}
			if !copied {
				cards, copied = slices.Clone(cards), true
			}
			cards[i] = c
		}
		return cards
	}
	v.Battlefield.Cards = strip(v.Battlefield.Cards)
	v.Stack.Cards = strip(v.Stack.Cards)
	v.Exile.Cards = strip(v.Exile.Cards)
	v.Seats = slices.Clone(v.Seats)
	for i := range v.Seats {
		s := &v.Seats[i]
		s.Hand.Cards = strip(s.Hand.Cards)
		s.Command.Cards = strip(s.Command.Cards)
		s.Graveyard.Cards = strip(s.Graveyard.Cards)
		s.Library.Cards = strip(s.Library.Cards)
	}
	v.PendingChoices = slices.Clone(v.PendingChoices)
	for i := range v.PendingChoices {
		v.PendingChoices[i].Options = strip(v.PendingChoices[i].Options)
	}
	return v
}

// declaresReturnTerms reports whether c or one of its rows declares a
// reanimation with terms.
func declaresReturnTerms(c *protocol.CardView) bool {
	return purposeReturnTerms(c.Purpose) != nil ||
		slices.ContainsFunc(c.AbilityRows, func(r protocol.AbilityRowView) bool { return purposeReturnTerms(r.Purpose) != nil }) ||
		slices.ContainsFunc(c.ActivatedAbilities, func(r protocol.ActivatedAbilityView) bool { return purposeReturnTerms(r.Purpose) != nil })
}

// undeclaredReturnWhere is ps as it read before its return was declared:
// without the entry whose terms drop names and the life loss declared with
// it, nil when nothing is left; ps itself when it holds no such entry.
func undeclaredReturnWhere(ps *protocol.PurposeView, drop func(*protocol.ReturnTermsView) bool) *protocol.PurposeView {
	rt := purposeReturnTerms(ps)
	if rt == nil || !drop(rt) {
		return ps
	}
	q := *ps
	rest := slices.DeleteFunc(slices.Clone(*ps.Targets), func(e protocol.TargetPurposeView) bool {
		return e.Reanimates && e.ReturnTerms != nil && drop(e.ReturnTerms)
	})
	q.Targets = &rest
	if len(rest) == 0 {
		q.Targets = nil
	}
	if rt.KickedGainsLife {
		q.LosesLifeTargetManaValue = false
	}
	if reflect.DeepEqual(q, protocol.PurposeView{}) {
		return nil
	}
	return &q
}
