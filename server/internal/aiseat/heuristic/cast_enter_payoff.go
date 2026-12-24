package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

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
// Only rows that declare one of the two are read, and both fire for any
// creature. A trigger limited to a type (Coercive Recruiter's "another
// Pirate you control") declares neither, so it is not priced here: the
// view does not say which creatures fire it.
//
// The view does not say whether a once_per_turn row has fired this turn
// either, so one adds nothing. No creature-enter row is one today.

// castEnterPayoffs is what the bot's battlefield pays for creature card
// entering from the cast cp. The cards the rows draw are priced together,
// so the hand's room, the library's last card and an opponent's Sheoldred
// see them all.
func (p *Policy) castEnterPayoffs(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.PriceCastEnterPayoffs || st.view == nil || card == nil || !isCreature(card) {
		return 0
	}
	var v, counters float64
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
				pays := protocol.LandfallPayoffView(*l)
				draws += pays.Draws
				pays.Draws = 0
				v += st.landfallRowValue(p.cfg, &pays)
			}
			if r.Purpose.Fires != "creature_enters" || r.Purpose.OncePerTurn {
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
	return v + p.drawsValue(st, float64(draws), card)
}

// enteringPower is the power creature card c enters with from the cast cp:
// what its `*` counts and its declared entry counters, an X among them at
// the X announced. A card cast face down enters as a 2/2 (CR 708.2a).
func (st *state) enteringPower(c *protocol.CardView, cp castParams) int {
	switch cp.AlternativeCost {
	case "morph", "megamorph", "disguise":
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
