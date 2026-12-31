package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_incoming_amps.go is Config.BlockIncomingAmps (#7750): a block
// reads the damage amplifiers on the attackers aimed at the bot.
//
// blockAmpState (block_own_amps.go) read the bot's own amplifiers and an
// attacker's +1/+1 counter doublers, so any other opposing attacker's
// damage at the bot was its printed power. In data61's seed 7930207,
// round 9, lcc-ahoy-mateys on 36 life took no blocks against 18 power: a
// third seat's Gisela, Blade of Goldnight doubles any source's damage to
// her controller's opponents, the 18 dealt 36, and the double block on
// Junk Winder would have kept it on 10.
//
// With the switch on, each opposing attacker at the bot or one of its
// permanents deals its power with these applied (ampDamageOf): its
// controller's amplifiers (Angrath's Marauders, Torbran, Fiery
// Emancipation), and every AnySource amplifier a third seat controls
// (Gisela), whose doubling reads any source dealing damage to her
// controller's opponents. The bot's own AnySource amplifier, and a
// teammate's, are left out: the bot is not their controller's opponent. What a card is worth is still
// priced off the card as it is (blockBase).
//
// A bonus on the life the bot loses alone (Bloodletter of Aclazotz,
// #7841) makes no attacker hit a blocker harder, so it is not in the
// power. blockLife counts it instead.

// incomingAmps is, for each opposing seat with any, the amplifiers on
// the damage its sources deal the bot or the bot's permanents.
func (st *state) incomingAmps() map[string][]*protocol.DamageBonusView {
	out := map[string][]*protocol.DamageBonusView{}
	by := st.ampsByController()
	if len(by) == 0 {
		return out
	}
	for i := range st.view.Seats {
		src := st.view.Seats[i].ID
		if src == st.me {
			continue
		}
		if amps := st.incomingAmpsFrom(src, by); len(amps) > 0 {
			out[src] = amps
		}
	}
	return out
}

// incomingAmpsOf is incomingAmps()[src], without building the other
// seats' entries (cmdrHit asks for one attacker's controller).
func (st *state) incomingAmpsOf(src string) []*protocol.DamageBonusView {
	if src == st.me {
		return nil
	}
	by := st.ampsByController()
	if len(by) == 0 {
		return nil
	}
	return st.incomingAmpsFrom(src, by)
}

// incomingAmpsFrom is src's entry of incomingAmps, read off by
// (ampsByController): src's own amplifiers, then every AnySource one a
// third seat that is neither the bot's nor a teammate's controls, in
// seat order.
func (st *state) incomingAmpsFrom(src string, by map[string][]*protocol.DamageBonusView) []*protocol.DamageBonusView {
	amps := damageOnlyAmps(by[src])
	for j := range st.view.Seats {
		ctrl := st.view.Seats[j].ID
		if ctrl == st.me || ctrl == src || st.sameTeam(ctrl, st.me) {
			continue
		}
		for _, a := range damageOnlyAmps(by[ctrl]) {
			if a.AnySource {
				amps = append(amps[:len(amps):len(amps)], a)
			}
		}
	}
	return amps
}

// incomingDamage is d damage from attacker c at the bot, with amps on it
// and, when the bot halves what it is dealt, that halving. The bot
// orders the two (CR 616.1) and takes the smaller.
func (st *state) incomingDamage(c *protocol.CardView, d int, amps []*protocol.DamageBonusView, halves bool) int {
	full := st.ampDamageOf(c, d, amps)
	if !halves {
		return full
	}
	return min(full/2, st.ampDamageOf(c, d/2, amps))
}

// blockLife is the life a block counts for the bot: life, or, while the
// active player's own-turn life bonuses multiply every point the bot
// loses (lifeLossTimes), the points it can lose before it is dead. On 30
// under Bloodletter it is as near to dead as on 15.
//
// With Config.BlockReadsDamageDoublers (#10372, block_doublers.go) a
// damage doubler that chose the bot multiplies the same points.
func (p *Policy) blockLife(st *state, life int) int {
	if life <= 0 || st.view == nil || (!p.cfg.BlockIncomingAmps && !p.cfg.BlockReadsDamageDoublers) {
		return life
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.atUs(c.AttackingTarget) {
			n := 1
			if p.cfg.BlockIncomingAmps {
				// One combat's attackers share a controller.
				n = lifeLossTimes(st, st.me, []*protocol.CardView{c}, nil)
			}
			n *= p.blockDoublerFactor(st)
			return (life + n - 1) / n
		}
	}
	return life
}
