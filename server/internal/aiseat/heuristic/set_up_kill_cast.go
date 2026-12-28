package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// set_up_kill_cast.go — #9879, the #8362 look-ahead series (look20): the
// creature cast that completes next turn's kill (Config.CastSetsUpKill).
//
// A creature's cast is priced as a body. The bot's next swing is modelled
// already (attack_next_kill.go: nextSwing and killTracks, the life,
// poison and commander-damage tracks against the seat's best blocks), but
// only the attack (AttackTowardKill) and the counter hold (killGuard) read
// it. With Ogre 3/3, Orc 3/3 and Hawk 2/2 (flying) against a seat on 4
// behind three 1/1 ground creatures, the bot cast a 5/5 (+5.33), or a
// planeswalker (+4.60), over the 2/2 flier whose swing next turn kills
// that seat: the three 1/1s block the ground creatures either way, and
// only the fliers connect.
//
// With the switch on, a creature cast in the bot's own main phase is worth
// Config.SetUpKillBonus more when some live opponent survives the bot's
// next swing as its board stands, on every track, and dies to it on some
// track with the creature among it (summoning sickness is gone by then).
// Before combat, a seat the bot's all-in swing kills this turn
// (lethalPush) gets nothing: its kill needs no second turn. Only the board
// the seat can see is read: no card in any hand, and the opponents'
// answers before that turn are the bonus's discount against LethalBonus.

// setUpKillValue is what casting card adds by completing next turn's
// kill, and the reason's tail. Zero and "" when the switch is off, the
// card is no creature spell, the window is not the bot's own main phase,
// or no opponent's kill turns on it.
func (p *Policy) setUpKillValue(st *state, card *protocol.CardView) (float64, string) {
	if !p.cfg.CastSetsUpKill || p.cfg.SetUpKillBonus <= 0 || card == nil || !st.myTurn {
		return 0, ""
	}
	if st.step != "precombat_main" && st.step != "postcombat_main" {
		return 0, ""
	}
	if !isCreature(card) || !isPermanentSpell(card) || hasKeyword(card, "defender") || combatPower(card) <= 0 {
		return 0, ""
	}
	body := *card
	body.Controller = st.me
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Life <= 0 {
			continue
		}
		seat := st.seatByID(o.ID)
		if seat == nil || killsOnATrack(st.killTracks(o, seat)) {
			continue
		}
		// Before combat, a seat this turn's all-in swing kills needs no
		// second turn (finisher-lethal-d97e91d9-1266-s0: Old Gnawbone
		// over the Overrun whose swing kills now).
		if st.step == "precombat_main" && p.lethalPushNow(st, o) {
			continue
		}
		for _, tr := range st.killTracksWith(o, seat, &body) {
			if tr.left > 0 && tr.reach >= tr.left {
				return p.cfg.SetUpKillBonus, fmt.Sprintf(" (sets up next turn's kill of %s by %s)", st.seatName(o.ID), tr.name)
			}
		}
	}
	return 0, ""
}

// killsOnATrack reports whether one of the tracks is already lethal.
func killsOnATrack(tracks []killTrack) bool {
	for _, tr := range tracks {
		if tr.left > 0 && tr.reach >= tr.left {
			return true
		}
	}
	return false
}
