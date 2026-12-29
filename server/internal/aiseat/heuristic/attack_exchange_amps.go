package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_exchange_amps.go is Config.AttackReadsExchangeAmps (#10003):
// an attack's one-on-one exchange reads the damage amplifiers on both
// creatures, as a block has since #7141 and #7750 (blockAmpState).
//
// attackValueOf and walkerAttackValue asked soloExchange who a block
// kills with each creature's printed power. In bot313's seed 31310103
// heuristic1 controlled Gisela, Blade of Goldnight: damage its sources
// deal its opponents' permanents is doubled, and half of each event
// dealt to its own permanents is prevented, rounded up. Round 9,
// Titania, Nature's Force (6/6) attacked into Gisela (5/5, first
// strike) as a two-turn race: Gisela dealt 10 first and took nothing.
// Round 10, Rashmi, Eternities Crafter (2/3) attacked into Boltbender
// (4/2) as "blockers can't profit": Rashmi dealt 1 and took 8. Both died
// and killed nothing.
//
// With the switch on, the exchange reads the attacker's damage to the
// blocker with the bot's own amplifiers and every third seat's AnySource
// one (each doubles damage to its controller's opponents), halved when
// the defender controls a HalvesTaken permanent; and the blocker's
// damage to the attacker as a block reads incoming damage
// (incomingAmps, incomingDamage): its controller's amplifiers and a
// third seat's AnySource ones, halved when the bot controls one. The
// affected creature's controller orders the replacements (CR 616.1), so
// the smaller order counts. Only who dies changes: what a creature is
// worth, and the damage that connects with a player, are read off the
// card as it is.

// exchangeAmps is what attackValueOf's exchange at seat def reads, or
// nil when nothing applies: the switch is off, or no permanent on the
// battlefield declares a damage bonus.
type exchangeAmps struct {
	mine    []*protocol.DamageBonusView // on the bot's damage to def's creatures
	theirs  []*protocol.DamageBonusView // on def's creatures' damage to the bot's
	halveMe bool                        // the bot halves what its creatures are dealt
	halveDe bool                        // def halves what its creatures are dealt
}

// attackExchangeAmps reads exchangeAmps for an attack at def's creatures.
func (p *Policy) attackExchangeAmps(st *state, def string) *exchangeAmps {
	if !p.cfg.AttackReadsExchangeAmps || st == nil || st.view == nil || !st.damageAmps || def == "" || def == st.me {
		return nil
	}
	found := false
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Purpose != nil && c.Purpose.DamageBonus != nil {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	x := &exchangeAmps{theirs: st.incomingAmps()[def]}
	x.mine = damageOnlyAmps(st.ampsOf(st.me))
	for _, a := range x.mine {
		x.halveMe = x.halveMe || a.HalvesTaken
	}
	for _, a := range damageOnlyAmps(st.ampsOf(def)) {
		x.halveDe = x.halveDe || a.HalvesTaken
	}
	for i := range st.view.Seats {
		ctrl := st.view.Seats[i].ID
		if ctrl == st.me || ctrl == def || st.sameTeam(ctrl, def) {
			continue
		}
		for _, a := range damageOnlyAmps(st.ampsOf(ctrl)) {
			if a.AnySource {
				x.mine = append(x.mine[:len(x.mine):len(x.mine)], a)
			}
		}
	}
	if len(x.mine) == 0 && len(x.theirs) == 0 {
		return nil
	}
	return x
}

// pair is atk and b with the power each deals the other in a block, as
// copies; either is returned as it is when its damage doesn't change.
func (x *exchangeAmps) pair(st *state, atk, b *protocol.CardView) (*protocol.CardView, *protocol.CardView) {
	if x == nil || atk == nil || b == nil {
		return atk, b
	}
	return withPower(atk, st.incomingDamage(atk, atk.Power, x.mine, x.halveDe)),
		withPower(b, st.incomingDamage(b, b.Power, x.theirs, x.halveMe))
}

// withPower is c with power pw, c itself when that is its power.
func withPower(c *protocol.CardView, pw int) *protocol.CardView {
	if pw == c.Power {
		return c
	}
	cp := *c
	cp.Power = pw
	return &cp
}
