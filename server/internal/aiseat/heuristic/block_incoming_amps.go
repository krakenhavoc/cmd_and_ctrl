package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_incoming_amps.go is Config.BlockIncomingAmps (#7750): a block
// reads the damage amplifiers on the attackers aimed at the bot.
//
// blockAmpState (block_own_amps.go) read only the bot's own amplifiers,
// so an opposing attacker's damage at the bot was its printed power. In
// data61's seed 7930207, round 9, lcc-ahoy-mateys on 36 life took no
// blocks against 18 power: a third seat's Gisela, Blade of Goldnight
// doubles any source's damage to her controller's opponents, the 18
// dealt 36, and the double block on Junk Winder would have kept it on 10.
// judged29's judged-b3e90fec-1503-s1 is the attacker's own Angrath's
// Marauders.
//
// With the switch on, each opposing attacker at the bot or one of its
// permanents deals its power with these applied (ampDamage): its
// controller's amplifiers, which double or add to the damage of the
// sources that seat controls (Angrath's Marauders, Torbran, Fiery
// Emancipation), and every AnySource amplifier a third seat controls
// (Gisela), whose doubling reads any source dealing damage to her
// controller's opponents. The bot's own AnySource amplifier is left
// out: the bot is not its own opponent. What a card is worth is still
// priced off the card as it is (blockBase).

// incomingAmps is, for each opposing seat with any, the amplifiers on
// the damage its sources deal the bot or the bot's permanents.
func (st *state) incomingAmps() map[string][]*protocol.DamageBonusView {
	if !st.damageAmps || st.view == nil {
		return nil
	}
	type anyAmp struct {
		ctrl string
		amp  *protocol.DamageBonusView
	}
	own := map[string][]*protocol.DamageBonusView{}
	var anyOf []anyAmp
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented || c.Purpose == nil || c.Purpose.DamageBonus == nil {
			continue
		}
		db := c.Purpose.DamageBonus
		own[c.Controller] = append(own[c.Controller], db)
		if db.AnySource {
			anyOf = append(anyOf, anyAmp{c.Controller, db})
		}
	}
	if len(own) == 0 {
		return nil
	}
	out := map[string][]*protocol.DamageBonusView{}
	for i := range st.view.Seats {
		id := st.view.Seats[i].ID
		if id == st.me {
			continue
		}
		amps := own[id]
		for _, a := range anyOf {
			if a.ctrl != id {
				amps = append(amps[:len(amps):len(amps)], a.amp)
			}
		}
		if len(amps) > 0 {
			out[id] = amps
		}
	}
	return out
}
