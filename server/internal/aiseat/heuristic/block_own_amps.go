package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_own_amps.go is Config.BlockOwnDamageBonus (#7141): the bot's own
// damage bonus and its damage halving count in who a block kills.
//
// decideBlock read every creature's power as the damage it deals. With
// Gisela, Blade of Goldnight on the bot's side that is wrong both ways:
// each damage event its blockers deal an attacker is doubled (her
// DamageBonus, #6638), and half of each event an attacker deals the bot
// or its permanents is prevented, rounded up, so floor(d/2) is dealt
// (her new DamageBonus.HalvesTaken). In the blocks1 window t06w12 (seed
// 141604, round 9, seat 3, mkc-blame-game) the bot chumped a 10/10
// Hydra Broodmaster with a Beast while its 6/6 Imperial Hellkite deals
// it 12 and takes 5 from it.
//
// With the switch on, decideBlock reads a copy of the board on which
// each of the bot's creatures has the power its damage bonuses give it
// against an opponent's permanent (ampDamage, Torbran's +2 for a red
// one, Fiery Emancipation's triple), and, while the bot controls a
// HalvesTaken permanent, each opponent's attacker at the bot or at one
// of its permanents deals half its power, rounded down. One halving
// of the whole power is the halving of each event to within a point,
// and it halves what connects with the player too.
//
// What a card is worth does not change with this read: a blocker's
// loss and an attacker's kill are priced off the card as it is
// (blockBase), so the halved Broodmaster is still a 10/10 to kill.

// blockAmpState is st with the bot's own damage bonuses on its creatures
// and its halving on the attackers aimed at it, or st itself when the
// switch is off or the bot has neither. The view is a copy; st is not
// touched.
//
// #7729 (Config.CounterDamageDoublers): an opponent's attacker at the bot
// or at one of its permanents also deals what its controller's bonuses
// on creatures with a +1/+1 counter make of its power (Uncivil Unrest's
// double). With Config.BlockIncomingAmps (#7750) every amplifier on its
// damage counts, a third seat's among them.
func (p *Policy) blockAmpState(st *state) *state {
	if st == nil || st.view == nil {
		return st
	}
	var amps []*protocol.DamageBonusView
	if p.cfg.BlockOwnDamageBonus {
		// #7841: a bonus to opponents' life deals a creature no more.
		amps = damageOnlyAmps(st.ampsOf(st.me))
	}
	foeAmps := map[string][]*protocol.DamageBonusView{}
	if p.cfg.BlockIncomingAmps && st.damageAmps {
		// #7750 (block_incoming_amps.go): every amplifier on it.
		foeAmps = st.incomingAmps()
	} else if p.cfg.CounterDamageDoublers {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me && !c.Unimplemented && c.Purpose != nil && c.Purpose.DamageBonus != nil && c.Purpose.DamageBonus.PlusOneCounterSources {
				foeAmps[c.Controller] = append(foeAmps[c.Controller], c.Purpose.DamageBonus)
			}
		}
	}
	if len(amps) == 0 && len(foeAmps) == 0 {
		return st
	}
	halves := false
	for _, a := range amps {
		if a.HalvesTaken {
			halves = true
		}
	}
	mine := func(id string) bool {
		if id == st.me {
			return true
		}
		c := st.bf[id]
		return c != nil && c.Controller == st.me
	}
	cards := append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	base := make(map[string]*protocol.CardView, len(cards))
	changed := false
	for i := range cards {
		c := &cards[i]
		if !isCreature(c) {
			continue
		}
		pw := c.Power
		switch {
		case c.Controller == st.me:
			pw = ampDamage(c.Power, c.Colors, amps)
		case c.AttackingTarget != "" && mine(c.AttackingTarget):
			pw = st.incomingDamage(c, pw, foeAmps[c.Controller], halves)
		}
		if pw == c.Power {
			continue
		}
		base[c.InstanceID] = &st.view.Battlefield.Cards[i]
		c.Power = pw
		changed = true
	}
	if !changed {
		return st
	}
	view := *st.view
	view.Battlefield.Cards = cards
	next := *st
	next.view = &view
	next.bf = make(map[string]*protocol.CardView, len(st.bf))
	for _, c := range st.bfCards() {
		id := c.InstanceID
		next.bf[id] = c
	}
	for i := range cards {
		next.bf[cards[i].InstanceID] = &cards[i]
	}
	next.blockBase = base
	return &next
}

// baseCard is c as it is on the board, before blockAmpState's read of
// its damage: what a block prices a card's worth off.
func (st *state) baseCard(c *protocol.CardView) *protocol.CardView {
	if c == nil || st.blockBase == nil {
		return c
	}
	if b := st.blockBase[c.InstanceID]; b != nil {
		return b
	}
	return c
}
