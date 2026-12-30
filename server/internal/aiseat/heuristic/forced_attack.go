package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// forced_attack.go — #7041: Bident of Thassa's "{1}{U}, {T}: Creatures
// your opponents control attack this turn if able", priced by when it
// does something.
//
// The row declared only `combat_grant`, so it kept the flat ActivateBase
// (0.50) less its mana in every window: in the precon sweep it was taken
// in 4 of 30, whenever mana was spare, on the bot's own turn too, where
// no opposing creature can attack (only the active player attacks). It now declares `forces_opponents_attack`, and with
// Config.PriceForcedAttacks:
//
//   - on the bot's own turn, or once the active opponent's attackers are
//     declared, it does nothing, and is priced below passing
//     (idleForcedAttack), as an idle crew is;
//   - on an opponent's turn before attackers, each creature of that
//     player's that can attack and has no vigilance must attack, and is
//     still tapped on the bot's next turn, where it cannot block. That is
//     a tap of each, priced as a tap pick on the bot's own turn is
//     (tapAttackShare of the creature, scaled by RemovalConfidence);
//   - when those attackers' total power is at or over the bot's life,
//     the bot does not force the attack: they may all come at it.
//
// Which player each attacker goes at is not modelled here: an attack at a
// third player costs the bot nothing. With Config.HoldForcedAttackMana
// (forced_attack_hold.go, #7164) the ones likely to come at the bot are
// priced too, and the row's mana is held through the bot's own turn.

// idleForcedAttack is a forced attack that forces nothing: below passing.
const idleForcedAttack = -1.0

// forcedAttackValue prices a row declaring ForcesOpponentsAttack. ok is
// false with the Config off or for any other row.
func (p *Policy) forcedAttackValue(st *state, row *protocol.ActivatedAbilityView) (float64, string, bool) {
	if !p.cfg.PriceForcedAttacks || row == nil || row.Purpose == nil || !row.Purpose.ForcesOpponentsAttack || st.view == nil {
		return 0, "", false
	}
	if st.myTurn {
		return idleForcedAttack, "forced attack: no opponent attacks on the bot's turn", true
	}
	switch st.step {
	case "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return idleForcedAttack, "forced attack: this turn's attackers are already declared", true
	}
	active := ""
	if as := st.view.Turn.ActiveSeat; as >= 0 && as < len(st.view.Seats) {
		active = st.view.Seats[as].ID
	}
	var v float64
	power := 0
	var attackers []*protocol.CardView
	for _, c := range st.bfCards() {
		if c == nil || c.Controller != active || !isCreature(c) || c.Tapped || hasKeyword(c, "defender") ||
			(c.SummoningSick && !hasKeyword(c, "haste")) {
			continue
		}
		attackers = append(attackers, c)
		power += max(c.Power, 0)
		if hasKeyword(c, "vigilance") {
			continue
		}
		v += tapAttackShare * st.w.CreatureValue(c) * p.cfg.RemovalConfidence
	}
	if len(attackers) == 0 {
		return idleForcedAttack, "forced attack: nothing of the active player's can attack", true
	}
	if me := st.evals[st.me]; me != nil && !me.CantLoseLife && power >= me.Life {
		return idleForcedAttack, "forced attack: the attackers could kill the bot", true
	}
	v += p.forcedAttackExchange(st, active, attackers)
	return v, "activate (force the active opponent's attack)", true
}
