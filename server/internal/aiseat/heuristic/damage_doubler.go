package heuristic

// damage_doubler.go is Config.CountsDamageDoublers (#8217): damage
// coming at the bot is doubled for each permanent on the battlefield
// that declares DoublesDamageToChosen with the bot as its chosen player.
//
// Seed 11500207 round 10, seq 1903 (bot118's replay of bot115's table):
// heuristic2 was at 35, the chosen player of an opponent's Sawhorn
// Nemesis. Sawhorn Nemesis (2/4) and Hideous Taskmaster (7/2) attacked
// it. The bot read 9 damage coming and took 26: Salvation Colossus's
// attack trigger added +2/+2 to each, and the Nemesis doubled the lot,
// (4 + 9) × 2. Neither was on the view. The chosen player is now on
// the CardView (chosen_player_id) and the Nemesis declares its
// replacement, so the doubling is read; the Colossus's trigger on the
// stack is read by Config.ReadsStackAttackPumps (stack_attack_pump.go).
//
// Read by combatDamageComing (shield_save.go: what a fog or a shield
// saves once blockers are declared), attackShieldSave
// (attack_shield_hold.go: the fog kept through the declare attackers
// step, #8197) and attackReach (declared_life.go: the life a payment
// leaves against an attack), and with #10372's
// Config.BlockReadsDamageDoublers by blockLife (block_doublers.go: the
// life a block counts). Two Nemeses that chose the bot are ×4 (CR 616.1: the order of two doublers doesn't matter).
// The Nemesis also doubles damage to the chosen player's permanents;
// blocks don't read that yet.
//
// Off (BaselineConfig and `heuristic-without:CountsDamageDoublers`) the
// damage is read undoubled, as before.
//
// #8370's Config.AttackReadsDamageDoublers reads the same doublers on the
// bot's own attacks. In judged83 (seed 8383304, round 5) the bot's Sawhorn
// Nemesis had chosen heuristic1, and Overclocked Electromancer's attack
// there was priced with its damage undoubled; and while another seat was
// open, the open-seat rule (#6609) skipped the doubled seat unpriced.
// With the switch on, attackValueOf multiplies the attacker's damage at a
// seat by that seat's doublers (the damage, its lifelink, the lethal
// check, and the damage a block saves), the threat-scale term in
// planAttacks is multiplied the same way, and a seat a doubler of the
// bot's own chose is priced while another seat is open.

// damageDoublerCap bounds the doublers counted: three Nemeses on the
// bot are ×8, and more change nothing a price reads.
const damageDoublerCap = 3

// damageToMeFactor is what damage to the bot is multiplied by: 2 for
// each permanent declaring DoublesDamageToChosen whose chosen player is
// the bot, 1 with none or with the switch off.
func (st *state) damageToMeFactor() int {
	if !st.damageDoublers {
		return 1
	}
	return st.damageToSeatFactor(st.me)
}

// damageToSeatFactor is what damage to seat is multiplied by: 2 for each
// permanent on the battlefield declaring DoublesDamageToChosen whose
// chosen player is seat (a Sawhorn Nemesis doubles damage from any
// source, CR 614.1a), up to damageDoublerCap.
func (st *state) damageToSeatFactor(seat string) int {
	if st.view == nil || seat == "" {
		return 1
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Purpose != nil && c.Purpose.DoublesDamageToChosen && c.ChosenPlayerID == seat && n < damageDoublerCap {
			n++
		}
	}
	return 1 << n
}

// attackDamageFactor is Config.AttackReadsDamageDoublers's multiplier on
// the bot's combat damage at defending seat def: damageToSeatFactor, or 1
// with the switch off or at the bot itself.
func (p *Policy) attackDamageFactor(st *state, def string) int {
	if !p.cfg.AttackReadsDamageDoublers || def == st.me {
		return 1
	}
	return st.damageToSeatFactor(def)
}

// ownDoublerChose reports whether a permanent the bot controls declares
// DoublesDamageToChosen with seat as its chosen player
// (Config.AttackReadsDamageDoublers): the open-seat rule (#6609) prices
// an attack there rather than dropping it.
func (p *Policy) ownDoublerChose(st *state, seat string) bool {
	if !p.cfg.AttackReadsDamageDoublers || st.view == nil {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.Purpose != nil && c.Purpose.DoublesDamageToChosen && c.ChosenPlayerID == seat {
			return true
		}
	}
	return false
}
