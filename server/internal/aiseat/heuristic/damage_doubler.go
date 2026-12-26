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
// stack is not (it declares no TeamPump).
//
// Read by combatDamageComing (shield_save.go: what a fog or a shield
// saves once blockers are declared), attackShieldSave
// (attack_shield_hold.go: the fog kept through the declare attackers
// step, #8197) and attackReach (declared_life.go: the life a payment
// leaves against an attack). Two Nemeses that chose
// the bot are ×4 (CR 616.1: the order of two doublers doesn't matter).
// The Nemesis also doubles damage to the chosen player's permanents;
// blocks don't read that yet.
//
// Off (BaselineConfig and `heuristic-without:CountsDamageDoublers`) the
// damage is read undoubled, as before.

// damageDoublerCap bounds the doublers counted: three Nemeses on the
// bot are ×8, and more change nothing a price reads.
const damageDoublerCap = 3

// damageToMeFactor is what damage to the bot is multiplied by: 2 for
// each permanent declaring DoublesDamageToChosen whose chosen player is
// the bot, 1 with none or with the switch off.
func (st *state) damageToMeFactor() int {
	if !st.damageDoublers || st.view == nil {
		return 1
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Purpose != nil && c.Purpose.DoublesDamageToChosen && c.ChosenPlayerID == st.me && n < damageDoublerCap {
			n++
		}
	}
	return 1 << n
}
