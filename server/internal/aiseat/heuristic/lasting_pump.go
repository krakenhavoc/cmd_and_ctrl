package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lasting_pump.go is #8250's Config.PriceLastingPumps: counters put on the
// bot's own creature (target purpose `lasting` "benefit" with a `pump`),
// priced by the fight or the stack they save it from.
//
// Gift of the Viper ("Put a +1/+1 counter, a reach counter, and a
// deathtouch counter on target creature. Untap it.") was offered 10,493
// times in 32 games and cast in none. At seed 11900203 the bot's attacking
// Goreclaw 7/6 died to a 6/6 blocker that an 8/7 with deathtouch kills and
// survives; at seed 11900403 its 4/4 blocker died to a 5/5 attacker that
// deathtouch would have taken with it. The pick was the flat
// OwnPermanentTarget in every window.
//
// With the switch on, the pick is priced only where it changes something
// at once:
//
//   - with nothing on the stack and the blocks declared, by the fight the
//     creature is in: the opposing creatures it now kills, itself or
//     another blocker that now lives, and the kill of a player. An
//     attacker reads pumpAfterBlocks, a blocker the same exchange from the
//     other side (blockerPumpGain). Both read damage in strike order, so
//     deathtouch kills nothing when the creature is dead before it deals
//     damage (CR 510.4), when the other creature is indestructible
//     (CR 702.12b) or has protection from it (CR 702.16e);
//   - with something on the stack, by the save (grantSave): the toughness
//     that outgrows a Lightning Bolt.
//
// Everywhere else the pick keeps the price it had, which casts nothing: a
// trick is worth more held than put on a creature nobody is fighting. The
// first-strike damage step keeps it too, since what a first striker's
// deathtouch could kill has been dealt its damage by then. The untap and
// the counters' worth after this turn are left out, so the price is a floor.

// lastingPumpValue prices pick t by its declared counters. ok is false for
// a pick that declares none or is not the bot's own creature, where the
// counters change nothing now, and with the switch off.
func (p *Policy) lastingPumpValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceLastingPumps || e == nil || e.Lasting != targetBenefit || e.UntilEndOfTurn != "" || e.Pump == nil || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || c.Controller != st.me || !isCreature(c) {
		return 0, false
	}
	if len(st.view.StackItems) > 0 {
		return p.grantSave(st, c, e.Pump)
	}
	if st.step != "declare_blockers" {
		return 0, false
	}
	v := 0.0
	if c.AttackingTarget != "" {
		v = p.pumpAfterBlocks(st, e.Pump, func(a *protocol.CardView) bool { return a.InstanceID == c.InstanceID })
	} else {
		v = st.blockerPumpGain(c, e.Pump)
	}
	return v, v > 0
}

// blockerPumpGain is what pump on the bot's blocker c changes in its
// block: the attacker the group now kills, and the bot's blockers that now
// live, c among them. A creature that blocks several attackers is left
// unpriced.
func (st *state) blockerPumpGain(c *protocol.CardView, pump *protocol.PumpView) float64 {
	atk := st.bf[c.BlockingTarget]
	if atk == nil || atk.Controller == st.me || len(c.BlockingTargets) > 1 {
		return 0
	}
	before := blockersOn(st, atk.InstanceID)
	after := make([]*protocol.CardView, len(before))
	for i, b := range before {
		after[i] = b
		if b.InstanceID == c.InstanceID {
			after[i] = pumped(b, []*protocol.PurposeView{{Pump: pump}})
		}
	}
	v := 0.0
	if gangKills(atk, after) && !gangKills(atk, before) {
		v += st.permanentValue(atk)
	}
	lost, stillLost := st.losses(atk, before), st.losses(atk, after)
	for _, b := range before {
		if b.Controller != st.me {
			continue
		}
		switch was, is := containsCard(lost, b), containsCard(stillLost, b); {
		case was && !is:
			v += st.permanentValue(b)
		case is && !was:
			v -= st.permanentValue(b)
		}
	}
	return v
}
