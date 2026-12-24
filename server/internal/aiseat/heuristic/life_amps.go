package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_amps.go is Config.OwnTurnLifeDoublers (#7841): a damage bonus on
// the life an opponent loses during its controller's turn
// (DamageBonus.OpponentsLifeOnOwnTurn).
//
// Bloodletter of Aclazotz's "If an opponent would lose life during your
// turn, they lose twice that much life instead" is a replacement on life
// loss, not on damage, so it declared nothing and every reader of
// Purpose.DamageBonus (#6638) missed it. In the data69 round (seed
// 9969104, turn 6) mardu-vampires read 16 power at a seat on 27 as "a
// two-turn race": under its Bloodletter the 16 were 32, a kill.
//
// The card now declares Times 2 with OpponentsLifeOnOwnTurn. ampsOf
// hands such a bonus out only while its controller is the active
// player, so the kill search's burn and each-opponent damage, the
// attack's pings and the cast price count it on that player's turn and
// not on the others'. It never makes damage to a permanent bigger: the
// attackers' power (ampAttackers), an attack trigger's sweep and the
// bot's blockers skip it (damageOnlyAmps), and lethalCombatWith counts it
// on the damage that connects with the defending player instead
// (lifeLossTimes), after the blocks and trample are read at the printed
// damage. A lifelink blocker's gain is not doubled, as it is not.

// lifeAmpLive reports whether bonus a of a permanent ctrl controls is
// read now: any bonus but an own-turn life bonus, and that one with the
// switch on in ctrl's own turn.
func (st *state) lifeAmpLive(a *protocol.DamageBonusView, ctrl string) bool {
	if a == nil || !a.OpponentsLifeOnOwnTurn {
		return true
	}
	return st != nil && st.lifeAmps && st.activeID() == ctrl
}

// activeID is the active player's id, "" when the view has none.
func (st *state) activeID() string {
	if st == nil || st.view == nil {
		return ""
	}
	if as := st.view.Turn.ActiveSeat; as >= 0 && as < len(st.view.Seats) {
		return st.view.Seats[as].ID
	}
	return ""
}

// damageOnlyAmps is amps without the bonuses to opponents' life alone:
// what a source's damage to a permanent is changed by. The slice is
// returned as it is when it holds none.
func damageOnlyAmps(amps []*protocol.DamageBonusView) []*protocol.DamageBonusView {
	if !slices.ContainsFunc(amps, func(a *protocol.DamageBonusView) bool { return a.OpponentsLifeOnOwnTurn }) {
		return amps
	}
	return slices.DeleteFunc(slices.Clone(amps), func(a *protocol.DamageBonusView) bool { return a.OpponentsLifeOnOwnTurn })
}

// lifeLossTimes is what the life the attackers' combat damage costs
// defender is multiplied by: the product of their controller's live
// own-turn life bonuses (and extra's, the kill search's line, on the
// bot's own), 1 when there is none or the defender is that controller.
// The attackers of one combat share a controller, the active player.
func lifeLossTimes(st *state, defender string, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) int {
	if st == nil || !st.damageAmps || !st.lifeAmps || len(attackers) == 0 {
		return 1
	}
	ctrl := attackers[0].Controller
	if ctrl == defender {
		return 1
	}
	amps := st.ampsOf(ctrl)
	if ctrl == st.me {
		amps = append(slices.Clip(amps), extra...)
	}
	times := 1
	for _, a := range amps {
		if a.OpponentsLifeOnOwnTurn && a.Times >= 2 && st.lifeAmpLive(a, ctrl) && times < 64 {
			times *= a.Times
		}
	}
	return times
}
