package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_enter_payoff.go is Config.PriceCastEnterPayoffs, the first step of
// #7317: a creature cast is also worth the enter triggers of the bot's own
// board that its entry fires.
//
// Two declarations say what a permanent does when a creature enters under
// its controller's control: `creature_enter_payoff` (Purphoros, Impact
// Tremors, #3165) and `fires: creature_enters` (Guardian Project, The
// Great Henge, Tribute to the World Tree, Elemental Bond, ADR 0241). The
// first was read for the creature tokens a declared purpose makes and the
// second for the engine's own cast, neither for the creature spell that
// fires them, so a creature beside Guardian Project was priced as if it
// drew nothing.
//
// Only rows that declare one of the two are read. A payoff limited to a
// type (Coercive Recruiter's "another Pirate you control") names it in
// `creature_subtype`: Config.PriceTypedEnterTriggers prices it in the same
// loop, so each row counts once, by the rules in typed_enter_triggers.go.
//
// The view does not say whether a once_per_turn row has fired this turn
// either, so one adds nothing. No creature-enter row is one today.

// castEnterPayoffs is what the bot's battlefield pays for creature card
// entering from the cast m, cp. The cards the rows draw are priced together,
// so the hand's room, the library's last card and an opponent's Sheoldred
// see them all.
func (p *Policy) castEnterPayoffs(st *state, m legal.Move, card *protocol.CardView, cp castParams) float64 {
	untyped, typed := p.cfg.PriceCastEnterPayoffs, p.cfg.PriceTypedEnterTriggers
	if !untyped && !typed || st.view == nil || card == nil || !isCreature(card) {
		return 0
	}
	var v, counters float64
	steals := false
	draws, power := 0, st.enteringPower(card, cp)
	cards := st.view.Battlefield.Cards
	for i := range cards {
		if cards[i].Controller != st.me {
			continue
		}
		for _, r := range cards[i].AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil {
				continue
			}
			if l := r.Purpose.CreatureEnterPayoff; l != nil {
				if l.CreatureSubtype == "" && !untyped || l.CreatureSubtype != "" && (!typed || !firesTyped(l, card, cp)) {
					continue
				}
				steals = steals || l.CreatureSubtype != "" && threatensPick(r.Purpose)
				pays := protocol.LandfallPayoffView(*l)
				draws += pays.Draws
				pays.Draws = 0
				v += st.landfallRowValue(p.cfg, &pays)
			}
			// #9597 (emerge_enter_payoff.go): Xeketh's loot of an emerged
			// creature.
			if p.emergeRowFires(&cards[i], &r, cp) {
				draws += r.Purpose.Draws
				v += p.emergeRowValue(st, &r, card)
				continue
			}
			if !untyped || r.Purpose.Fires != "creature_enters" || r.Purpose.OncePerTurn {
				continue
			}
			pp := *r.Purpose
			big := pp.DrawsAtPower <= 0 || power >= pp.DrawsAtPower
			if big {
				draws += pp.Draws
			}
			if !big || pp.DrawsAtPower <= 0 {
				counters += float64(pp.EnteringCounters)
			}
			pp.Draws = 0
			v += st.firingValue(p.cfg, &pp)
		}
	}
	v += counters * float64(st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
	if steals {
		v += p.enterStealValue(st, m, cp)
	}
	return v + p.drawsValue(st, float64(draws), card)
}

// enteringPower is the power creature card c enters with from the cast cp:
// what its `*` counts and its declared entry counters, an X among them at
// the X announced. A card cast face down enters as a 2/2 (CR 708.2a).
func (st *state) enteringPower(c *protocol.CardView, cp castParams) int {
	if castFaceDown(cp) {
		return 2
	}
	power := st.returnedBody(c).Power
	if c.Purpose != nil && c.Purpose.EntryCounters != nil {
		for _, ec := range *c.Purpose.EntryCounters {
			if ec.AmountIsX && ec.Kind == "+1/+1" {
				power += cp.XValue
			}
		}
	}
	return power
}
