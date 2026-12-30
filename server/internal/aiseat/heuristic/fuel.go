package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fuel.go prices a card the seat would SPEND to a cost — the blue card
// Force of Will pitches, the Island Daze returns, the five cards an Uro
// exiles to escape (#1013, ADR 0033 §1's amendment).
//
// THE GAP IT CLOSES. `Evaluate` prices the battlefield and the seats,
// and a card in a graveyard was worth nothing to it. Two things
// followed, and they were the same missing number:
//
//   - `legal` could only enumerate ONE payment per offer
//     (maxEnumeratedCostPayments was 1), because the payments were
//     indistinguishable to the policy and a wider search would have
//     spent the whole per-source budget ranking them by index. An Uro
//     escaping over a graveyard holding a second Uro, a Snapcaster
//     target and three lands ate whichever three were oldest.
//   - `valueOfCast` priced a non-hand cast as costing no card at all
//     (#673), which was the right answer to the wrong question: what
//     it really spends is the graveyard, and charging a HAND card
//     there was what made every flashback score below passing. The
//     gap was written down in docs/bot.md as a known one.
//
// ONE function answers both, which is the point: the enumerator reads
// it through `legal.Options.OrderCostFuel` to decide which payment to
// offer, and `valueOfCast` reads it to price the payment it was
// offered. A second scorer for the ordering would eventually disagree
// with the first about what an escape costs, and the bot would choose
// a payment it then priced as a mistake.
//
// WHAT A CARD OFF THE BATTLEFIELD IS WORTH, in three cases:
//
//   - IN HAND. A resource (`Weights.Hand`, the number Evaluate already
//     charges per card in hand) plus what the card would do if it
//     resolved. Pitching a second Force of Will costs more than
//     pitching an Island, and the evaluation says so.
//   - IN A GRAVEYARD OR EXILE, and the seat can still CAST it. Escape,
//     flashback, a granted impulse — the view says so on the card
//     itself (`CastableHere`, or an alternative-cost offer stamped for
//     this seat), so the policy needs no oracle text and no catalog
//     lookup. Worth a discounted card-in-hand: it is a real card, but
//     it needs its own cost and its own window, and it may be gone
//     before either arrives.
//   - IN A GRAVEYARD OR EXILE, and it is not a cast surface. Two
//     floors, and the gap between them is the arm that makes an Uro
//     eat the lands rather than the spells: `Config.FuelFloor` for a
//     LAND, which does nothing at all from a graveyard without a
//     Crucible, and `Config.FuelIdle` for anything else, which is the
//     graveyard synergy the policy cannot see — delve, a flashback
//     granted later, a Snapcaster target. Neither is zero: a card
//     nobody can use today is still one tomorrow might want, and a
//     floor of zero would make it the first thing every cost ate.
//
// It does NOT know what the SPELL being cast is, the same limit
// TargetOrder declares: it cannot prefer to pitch a card the spell
// would rather have in the graveyard. Ranking by what the seat LOSES
// is the whole of its power, and losing least is right for every cost.

// CostFuelPricer is implemented by Policy, so the runner threads the
// price into the enumerator. See aiseat.CostFuelPricer.
var _ aiseat.CostFuelPricer = (*Policy)(nil)

// CostFuelPrice implements aiseat.CostFuelPricer. `in` carries the View
// and the Seat; Moves is empty, because this is called in order to
// build them.
//
// One state per decision, captured by the closure, so the enumerator's
// per-candidate call is a map lookup and some arithmetic rather than a
// re-scan of the zones.
func (p *Policy) CostFuelPrice(in aiseat.Input) legal.CostFuelOrder {
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	return func(c legal.TargetCandidate) float64 {
		if c.Tap {
			// ADR 0135 §1: a permanent a cost would TAP, priced as the
			// cast prices it (valueOfCast), so the payment offered first
			// is the one the bot then scores as cheapest. #3931: less the
			// generic mana a harmonize tap saves, priced as emerge's is
			// below; zero for every other tap cost.
			return p.tapFuelValue(st, c.ID.String()) - p.cfg.SpellPerMana*float64(c.Saves)
		}
		// ADR 0135 §4 (owner decision 5): an emerge payment ranks by
		// what the permanent is worth to keep LESS the generic mana it
		// saves, each mana priced at SpellPerMana, the value-per-mana
		// proxy the rest of the policy uses. Zero for every other cost.
		// #8143 (doomed_fuel.go): a permanent leaving anyway is offered first.
		id := c.ID.String()
		// #9463 (lasting_fuel.go): and one shrunk only until end of turn, or
		// the bot's commander, not before what it is worth next turn.
		// #9468 (freed_exiles.go): nor one that holds an opponent's card.
		v := p.doomedFuel(st, id, p.fuelValue(st, id)+p.lastingFuel(st, id)+st.freedExiles(p.cfg, st.bf[id])) - p.cfg.SpellPerMana*float64(c.Saves)
		if c.Discard {
			// #8544 (discard_cost_gains.go): a discard cost's card is
			// offered by what it loses less what it does in the
			// graveyard, so Survival offers the Sheoldred an Exhume in
			// hand returns, the payment discardsCost then prices.
			v -= p.discardCostGains(st, []string{id})
		}
		return v
	}
}

// fuelValue prices the card with this instance ID as something the seat
// is about to spend: HIGHER means it would rather keep it.
//
// Nil-safe in the way that matters: a card in a zone this seat cannot
// read is `Weights.Unknown`, which is deliberately small and positive.
// An unreadable card is something rather than nothing, and pricing it
// at zero would make it the first thing every cost ate.
func (p *Policy) fuelValue(st *state, id string) float64 {
	if c := st.mine[id]; c != nil {
		// A card in hand, or in the command zone: a resource AND a
		// spell. Force of Will's pitch and Daze's alternative to one.
		if isLand(c) {
			// #2016: a land in hand is worth what the seat's own mana
			// makes it — dear while it is short, cheap once it has
			// enough — the price a discard cost charges (cardValue).
			return st.w.Hand + st.cardValue(p.cfg, c)
		}
		return st.w.Hand + p.heldCardValue(st, c)
	}
	if c := st.bf[id]; c != nil {
		// Daze's Island: a permanent, priced exactly as the rest of
		// the evaluation prices it, attachment roles and all.
		return st.permanentValue(c)
	}
	c := st.graveyard[id]
	if c == nil {
		c = st.exile[id]
	}
	if c == nil {
		return st.w.Unknown
	}
	if !castableFromHere(c) {
		// Nothing the seat can do with it TODAY, and the two arms are
		// the difference between an Uro eating the lands and an Uro
		// eating the spells. A land in a graveyard does nothing at all
		// without a Crucible; anything else is the graveyard synergy
		// the policy cannot see — delve, a flashback granted later, a
		// Snapcaster target — which wants a spell far more often than
		// it wants a land. Both are floors rather than values: a card
		// off the battlefield that the seat cannot cast is not a
		// resource, it is a lottery ticket.
		//
		// resolvedValue is deliberately NOT consulted here, and the
		// reason is that it would invert the answer: it prices a LAND
		// card as a mana source (permanentValue's land arm), which is
		// what the card would be worth on the battlefield and exactly
		// not what it is worth in a graveyard.
		if isLand(c) {
			return p.cfg.FuelFloor
		}
		// #7899 (reanimation_fuel.go): a creature card the bot can bring
		// back is more than idle.
		// #9054 (graveyard_ability_fuel.go): and so is a card with an
		// ability that works from there, by its own way back or its use.
		return p.cfg.FuelIdle + max(p.reanimationFuel(st, c), p.graveyardAbilityFuel(st, c))
	}
	return p.cfg.FuelIdle + p.cfg.FuelRecast*(st.w.Hand+p.resolvedValue(st, c))
}

// castableFromHere reports whether the seat can still cast this card
// out of the zone it is in — an escape or flashback card in its own
// graveyard, a foretold or impulsed card in exile, a permission's
// grant.
//
// Read off the view's own stamps rather than re-derived: the server
// already answers "is this a cast surface for this seat" when it builds
// the projection (`CastableHere`, ADR 0066), and an offer list is
// stamped only for the seat the offers were computed for. A policy that
// re-derived it would be a second reader of the cast gate, which is the
// thing ADR 0033 §3 exists to prevent.
func castableFromHere(c *protocol.CardView) bool {
	return c.CastableHere || len(c.AlternativeCosts) > 0
}

// resolvedValue is what a card is worth once it RESOLVES: a permanent's
// body, or a mana-value proxy for an instant or sorcery whose text the
// wire does not carry.
//
// Lifted out of valueOfCast by #1013 so the fuel price and the cast
// price agree about what a card is worth by construction. The
// announced X is zero: nobody is casting the card yet.
//
// This is the price of a card being SPENT (a pitch, an escape's fuel):
// it reads the card's own purpose, and a sweep in it counts for no less
// than nothing (purposeValue's clampSweep). A cast prices the purpose
// of the slot it names through resolvedValueFor.
func (p *Policy) resolvedValue(st *state, c *protocol.CardView) float64 {
	return p.resolvedValueFor(st, c, 0, cardPurpose(c), true, false)
}

// resolvedValueFor is resolvedValue with the purpose to price passed in
// (ADR 0126 §6, purpose.go): the card's own for a card being spent, the
// cost's or the chosen modes' for a cast. A declared purpose the Config
// prices replaces an instant's or a sorcery's mana-value proxy, and is
// added to a permanent's body as its enters effect.
//
// `targeted` is a cast that names targets. A targeted cast gets no
// SpellFloor: what it is worth is what it points at, which valueOfCast
// adds, and a floor under it would fire removal at smaller creatures
// outside ADR 0126 §5's windows, which the ADR leaves alone.
func (p *Policy) resolvedValueFor(st *state, c *protocol.CardView, x int, ps purposeSet, spent, targeted bool) float64 {
	if c == nil {
		return 0
	}
	var v float64
	switch {
	case isCreature(c) || isPermanentSpell(c):
		// What the permanent will be worth once it resolves. It
		// arrives summoning-sick and untapped; permanentValue reads
		// SummoningSick off the hand card, which is false there, so
		// discount a creature explicitly.
		body := p.countedBody(st, c) // #7653 (cast_size.go)
		if p.cfg.PriceEntryCounters && isCreature(c) && c.Purpose != nil && c.Purpose.EntryCounters != nil {
			// Price a private copy: the view and on-board evaluation retain
			// their actual P/T. Never execute catalog replacement functions.
			projected := *body
			for _, e := range *c.Purpose.EntryCounters {
				n := e.Amount
				if e.AmountIsX {
					n = x
				}
				if n <= 0 {
					continue
				}
				switch e.Kind {
				case "+1/+1":
					projected.Power += n
					projected.Toughness += n
				case "-1/-1":
					projected.Power -= n
					projected.Toughness -= n
				}
			}
			body = &projected
		}
		if n := p.castEdictXCounters(st, c, x); n > 0 {
			// #8951 (cast_edict_x.go): and those its cast trigger puts on it.
			projected := *body
			projected.Power += n
			projected.Toughness += n
			body = &projected
		}
		// #6595: a planeswalker enters with its printed loyalty, and a
		// sacrifice-outlet Altar is not a mana source (engine_value.go).
		body = p.planeswalkerBody(body)
		// #9899 (granted_mana_cast.go): and Ring of Unity is the rock
		// its grant makes it.
		body = p.grantedManaBody(st, body, c)
		// #6715: and may remove something the turn it lands.
		pv := st.w.permanentValue(body) + p.landingAbilityValue(st, c)
		// #7901 (reanimate_engine.go): and what its reanimating row and
		// its team keyword grant will do once it is out.
		pv += p.reanimatingEngineValue(st, c)
		if ov, ok := p.outletCastValue(st, c); ok {
			pv = ov
		}
		if p.cfg.PriceUtilityBodies && isCreature(c) {
			// #3615: never less than the card as a noncreature
			// permanent of its cost and rows (utility_body.go).
			pv = max(pv, st.w.utilityBodyFloor(c))
		}
		if isCreature(c) {
			pv *= st.w.SickCreature
		}
		if ps.doomedBody && !spent {
			// #7461: it dies as it enters (doomed_cast_body.go).
			pv = 0
		}
		v = pv
		if p.purposePriced(ps) {
			// Its enters effect: Wood Elves' land, Mulldrifter's two
			// cards.
			v += p.purposeValue(st, ps, x, c, spent)
		}
		v += p.unpricedRiderValue(st, ps, c)
		// #7040 (enter_removal.go): an enters trigger's removal.
		v += p.enterRemovalValue(st, entersRemoves(c))
		// #7653 (enter_edict.go): and its edict.
		v += p.enterEdictValue(st, c, pv)
		// #8951 (cast_edict_x.go): or its cast trigger's, at X.
		v += p.castEdictXValue(st, c, x)
		// #7716 (enter_destroy.go): or its artifact or enchantment removal.
		v += p.enterDestroyValue(st, c)
		// #7986 (enter_exile_each.go): or its exile of each opponent's
		// best nonland permanent.
		v += p.enterExileEachValue(st, c)
		// #8643 (team_trigger_losses.go): or the bot's own or its
		// teammate's permanent that its enters exile must take.
		v -= p.forcedOwnExileCost(st, c)
		// #9585 (bounce_trigger_own.go): or the one its enters bounce must
		// return.
		v -= p.forcedOwnBounceCost(st, c)
		// #9594 (forced_own_harm.go): or the one its enters destroy,
		// -1/-1 counters or lethal damage must take.
		v -= p.forcedOwnHarmCost(st, c)
		// #8104 (crown_cast.go): or the crown it takes.
		v += p.crownCastValue(st, c)
		// #8051 (enter_damage.go): or its damage kill.
		v += p.enterDamageValue(st, c)
		// #8300 (enters_extra_combat.go): or the combat its enters row adds.
		v += p.entersExtraCombatValue(st, c, spent)
		// #7900 (enter_reanimate.go): or its reanimation.
		v += p.enterReanimateValue(st, c)
	default:
		// An instant or sorcery: no body, so its value is a mana-value
		// proxy for whatever it does that the wire does not describe.
		// (valueOfCast adds the TARGETS on top; the fuel price does
		// not, because a card being pitched is not being pointed at
		// anything.)
		if p.purposePriced(ps) {
			// ADR 0126 §6: what it is declared to do, in place of the
			// proxy. A sweep is priced by what it removes (§4).
			v = p.purposeValue(st, ps, x, c, spent)
		} else {
			v = p.cfg.SpellPerMana * float64(manaValue(c.ManaCost, x))
			// #4978: a declared rider is added to the proxy, never
			// in place of it (riders.go).
			v += p.unpricedRiderValue(st, ps, c)
		}
		// ADR 0126 §5: an untargeted spell the engine runs is worth at
		// least a card that replaces itself and does a little more. The
		// floor stays under a declared purpose (a tutor, Entomb), and is
		// not put under a priced sweep: §4 exists to price a bad wipe
		// below zero.
		sweep := p.cfg.PriceSweeps && len(ps.sweeps) > 0
		// ADR 0188 Decision 10: nor under a skipped turn. The floor is a
		// card that replaces itself, and Meditate's turn lost is a price
		// the spell charges, not a proxy the floor may cancel.
		skips := p.cfg.Weights.Turn != 0 && ps.turns < 0
		// #6593: nor under a draw counted on this board (draw_value.go).
		// The floor is a card that replaces itself, and Pull from
		// Tomorrow for X=0 draws nothing and discards one: lifted to
		// the floor, the end step before the bot's turn cast it with
		// two lands.
		counted := ps.counted && p.cfg.PriceCountedDraws && p.purposePriced(ps)
		// #7174 (library_next_turn.go): nor under a draw refused as the
		// game it loses.
		refused := p.refusedDraw(v)
		// #7579 (each_reanimates.go): nor under a cast of Exhume, whose
		// return the graveyards count. Held, it keeps the floor.
		returns := !spent && p.cfg.PriceEachPlayerReanimation && ps.eachReanimates > 0
		// #8287 (extra_combat_cast.go): an added combat whose attackers the
		// card declares is priced by the attacks it adds, in place of the
		// proxy, and the floor would cast Overpowering Attack before combat,
		// where it untaps nothing.
		combats := false
		if ec, ok := p.extraCombatCastValue(st, ps); ok && !spent {
			if p.purposePriced(ps) {
				v += ec
			} else {
				v = ec
			}
			combats = true
		}
		if v < p.cfg.SpellFloor && !sweep && !returns && !skips && !counted && !refused && !targeted && !combats && !c.Unimplemented && untargetedSpell(c) {
			v = p.cfg.SpellFloor
		}
	}
	// #2678: an extra land drop it declares (puts.go). Not on a card
	// being spent: a pitched Exploration plays no land.
	if !spent {
		v += p.extraLandDropValue(st, ps.extraLands, c)
	}
	if c.IsCommander {
		v += p.cfg.CommanderBonus
		if st.firstCommanderCast(c) {
			v += p.cfg.CommanderFirstCastBonus
		}
	}
	if c.Unimplemented {
		// The engine will run none of this card's printed rules
		// (ADR 0037). It still costs a card.
		v -= p.cfg.SpellPerMana * float64(manaValue(c.ManaCost, x))
	}
	return v
}

// firstCommanderCast reports whether c is the bot's own commander and
// has never been cast (Config.CommanderFirstCastBonus, #3615).
func (st *state) firstCommanderCast(c *protocol.CardView) bool {
	if st == nil || st.seat == nil || !c.IsCommander || c.Owner != st.me {
		return false
	}
	return st.seat.CommanderCasts[c.InstanceID] == 0
}

// heldCardValue is what a nonland card in hand is worth once it resolves:
// resolvedValue, or with Config.FuelReadsAltCosts the best of that and
// each alternative cost that declares its own purpose (#7204). Cyclonic
// Rift is held for its overload, a one-sided bounce sweep, not its
// single-target bounce; priced by the bounce, it was the card Force of
// Negation pitched over a Divination (170015 A, turn 5).
func (p *Policy) heldCardValue(st *state, c *protocol.CardView) float64 {
	v := p.resolvedValue(st, c)
	if !p.cfg.FuelReadsAltCosts || c == nil {
		return v
	}
	for i := range c.AlternativeCosts {
		ac := &c.AlternativeCosts[i]
		if !ac.Purpose.Priced() {
			continue
		}
		var ps purposeSet
		ps.add(ac.Purpose)
		v = max(v, p.resolvedValueFor(st, c, 0, ps, true, false))
	}
	return v
}
