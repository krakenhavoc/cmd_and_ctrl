package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_sweep_body.go is bot88's Config.HeldSweepChargesBody (#8078): a body
// cast in place of the bot's own castable wipe pays for what that wipe
// would take of it.
//
// #6710's PlanKeepsSweeps casts a sweep before the bodies it would kill
// when one turn's mana pays for both. When the mana pays for only one, the
// body was priced alone and won: Kynaios and Tiro (+10.08) over Supreme
// Verdict (+6.54) against five opposing creatures (seed 8800200, round 4),
// and the Verdict killed Kynaios the next turn. The same happened with
// Blasphemous Act (8800207, round 8) and Austere Command (8800206 and
// 8800306, round 9). The body was the one the bot's own held wipe took a
// turn later, and the commander came back with {2} more tax.
//
// So, in the bot's own main phase with the stack empty, a permanent cast
// pays the share of its body that a sweep in hand removes, times its
// permanent value, when that sweep:
//
//   - is offered to cast in this window and payable from the mana on
//     hand now,
//   - is not payable beside the body (when both are, the plan orders the
//     body after the sweep),
//   - and is clearly worth casting now: its best cast on offer is priced at
//     heldSweepWorth or more, as valueOfCast prices it.
//
// Only a sweep that removes the body whole charges it. A partial sweep
// (Kindred Dominance spares the type its caster names) does not, nor
// does a sweep at X, which is read at X = 0 and takes nothing. The
// sweep's own card is never charged. Asking the sweep's own price, and
// not an estimate of it, keeps the bot from holding the body and the
// wipe both.

// heldSweepWorth is the cast price at which a held sweep charges the bodies
// it would take. It is above the 3.01 of a turn-3 Day of Judgment into four
// small creatures against full hands, a wasted wipe where the commander is
// the move (judged-95e4b010-476-s1), and below the 4.11 and 6.54 of the
// windows this fixes. Between zero and this price, whether the wipe or the
// body comes first depends on boards still to come, and the body is priced
// alone.
const heldSweepWorth = 4.0

// heldSweepBodyCost is the share of card's body the bot's own castable
// wipe takes, times its permanent value, for the costliest such wipe in
// hand. Zero with the switch off, or when no held sweep qualifies.
func (p *Policy) heldSweepBodyCost(st *state, m legal.Move, card *protocol.CardView, cp castParams) (float64, string) {
	if !p.cfg.HeldSweepChargesBody || !p.cfg.PriceSweeps || st.view == nil || card == nil ||
		!isPermanentSpell(card) || isLand(card) || !st.myTurn || len(st.view.StackItems) > 0 ||
		(st.step != "precombat_main" && st.step != "postcombat_main") {
		return 0, ""
	}
	if len(heldSweeps(card)) > 0 {
		return 0, ""
	}
	bodyCost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return 0, ""
	}
	units := st.manaAvailable(p.manaModel(st))
	body := *card
	body.Controller = st.me
	best, name := 0.0, ""
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == card.InstanceID || isLand(h) || h.ManaCost == "" {
			continue
		}
		sweeps := heldSweeps(h)
		if len(sweeps) == 0 {
			continue
		}
		share := 0.0
		for j := range sweeps {
			if !sweeps[j].Partial {
				share = max(share, st.sweepRemoves(&body, &sweeps[j], st.me, 0))
			}
		}
		if share <= 0 {
			continue
		}
		cast := p.heldSweepCast(st, h)
		if !cast.ok || cast.value < heldSweepWorth {
			continue
		}
		if _, ok := payMana(append([]manaUnit(nil), units...), cast.cost, nil); !ok {
			continue
		}
		if rest, ok := payMana(append([]manaUnit(nil), units...), bodyCost, nil); ok {
			if _, both := payMana(rest, cast.cost, nil); both {
				continue
			}
		}
		if c := share * st.permanentValue(&body); c > best {
			best, name = c, h.Name
		}
	}
	if c, n := p.readySweepBodyCost(st, &body); c > best {
		return c, fmt.Sprintf(" (less %.2f: its own %s would take it)", c, n)
	}
	if best <= 0 {
		return 0, ""
	}
	return best, fmt.Sprintf(" (less %.2f: the %s it holds would take it)", best, name)
}

// readySweepWorth is the price at which an activated sweep the bot's own
// permanent offers now charges the bodies it would take (#10427). It is
// lower than heldSweepWorth: a wipe from hand that waits is still in
// hand, but the bot fires a ready Disk at the leftover bar, so a Disk
// priced above this is one it uses this turn. judged164's Disk was at
// +3.86 before the cast and +2.89 after, and the bot used it at +2.89.
const readySweepWorth = 2.5

// readySweepBodyCost is #10427's extension of #8078 to an activated sweep
// on the bot's own battlefield (Nevinyrral's Disk). PlanKeepsSweeps orders
// only cast sweeps, and the held sweep above is read from hand, so a body
// was priced alone beside a ready Disk and cast first. In judged164's seed
// 16410003, round 6, otc-quick-draw cast Dragon Tempest with its Disk at
// +3.86, then used the Disk five windows later and destroyed the Tempest.
// A player uses the Disk first and casts the body onto the empty board.
//
// body is charged the share of it the costliest such sweep removes, times
// its permanent value, when that sweep's activation is on offer in this
// window (so payable now) and priced at readySweepWorth or more. The
// sweep's own source is never charged, and neither is a sweep that only
// takes the opponents' permanents (sweepRemoves reads OpponentsOnly).
func (p *Policy) readySweepBodyCost(st *state, body *protocol.CardView) (float64, string) {
	best, name := 0.0, ""
	for _, m := range st.landChoices {
		if m.Kind != legal.KindActivate {
			continue
		}
		ap := decode[activateParams](m.Params)
		src := st.bf[ap.SourceCardID]
		if src == nil || src.Controller != st.me || src.InstanceID == body.InstanceID {
			continue
		}
		pv := rowPurpose(src, ap.AbilityIndex)
		if pv == nil || pv.Sweep == nil {
			continue
		}
		share := st.sweepRemoves(body, pv.Sweep, st.me, 0)
		if share <= 0 {
			continue
		}
		if v := p.readySweepActivation(st, m, ap); v < readySweepWorth {
			continue
		}
		if c := share * st.permanentValue(body); c > best {
			best, name = c, src.Name
		}
	}
	return best, name
}

// readySweepActivation is valueOf's price of activation m, worked out once a
// decision. It shares heldSweepCasts with heldSweepCast under a key no
// instance id takes, and is set before it is priced, so pricing the sweep
// can't come back here for it.
func (p *Policy) readySweepActivation(st *state, m legal.Move, ap activateParams) float64 {
	key := fmt.Sprintf("ready-sweep:%s:%d", ap.SourceCardID, ap.AbilityIndex)
	if o, ok := st.heldSweepCasts[key]; ok {
		return o.value
	}
	if st.heldSweepCasts == nil {
		st.heldSweepCasts = map[string]heldSweepCastOffer{}
	}
	st.heldSweepCasts[key] = heldSweepCastOffer{}
	v, _ := p.valueOf(st, m)
	st.heldSweepCasts[key] = heldSweepCastOffer{value: v, ok: true}
	return v
}

// heldSweepCastOffer is a held sweep's best cast on offer: its price and
// its cost as offered (a cost reduction or an X included).
type heldSweepCastOffer struct {
	value float64
	cost  manaCost
	ok    bool
}

// heldSweepCast is the best price valueOfCast gives a cast of hand card h
// on offer in this window, with that cast's cost, or ok false with none on
// offer. It is worked out once a decision (state.heldSweepCasts).
func (p *Policy) heldSweepCast(st *state, h *protocol.CardView) heldSweepCastOffer {
	if o, ok := st.heldSweepCasts[h.InstanceID]; ok {
		return o
	}
	if st.heldSweepCasts == nil {
		st.heldSweepCasts = map[string]heldSweepCastOffer{}
	}
	// Set first, so a cast priced below can't come back here for h.
	st.heldSweepCasts[h.InstanceID] = heldSweepCastOffer{}
	var best heldSweepCastOffer
	for _, m := range st.landChoices {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.InstanceID != h.InstanceID || (cp.FromZone != "" && cp.FromZone != "hand") {
			continue
		}
		cost, ok := st.planCastCost(m, h, cp)
		if !ok {
			continue
		}
		if v, _ := p.valueOfCast(st, m); !best.ok || v > best.value {
			best = heldSweepCastOffer{value: v, cost: cost, ok: true}
		}
	}
	st.heldSweepCasts[h.InstanceID] = best
	return best
}
