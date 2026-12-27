package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_track.go is #8551's Config.CommanderTrackFocus: the bot's
// commander keeps its damage on the seat that already carries it.
//
// An open seat was picked by the threat weighting, the spread scale and
// the table's focus. Nothing priced which seat already had the
// commander's damage, and #6609's commander-damage track
// (attack_next_kill.go) counts only a swing that brings a seat within
// next turn's reach. So a flying Aurelia, the Law Above went where the
// focus was: at seed 9700103 round 7 she hit heuristic3 (37 life, none of
// her damage) over heuristic2 (22 life, 4 of it), and she ended that game
// with 20, 12 and 4 on three players and no kill (judged-ddfd978a-1438-s0).
//
// With the switch on, for an attack by one of the bot's commanders:
//
//   - its track seat is the opponent it can't be blocked at that needs the
//     fewest of its hits to reach lethal commander damage (CR 704.6c,
//     903.10a) and already has some, the lower life breaking a tie. Only a
//     seat where that takes fewer hits than its life does, and no more
//     than Config.CommanderTrackHits, counts: there the commander's damage
//     is the faster kill, and near enough to plan for.
//     The focus moves only when the track seat's threat scale is at least
//     Config.CommanderTrackThreat of the focus seat's: the commander keeps
//     its seat when threat is close, not when the table's leader is
//     elsewhere. The
//     focus bonus for that attacker goes there rather than to the table's
//     focus, since a commander's damage is concentrated only on its own
//     track;
//   - an open hit at a seat that already has its damage is worth
//     NextKillBonus for each hit fewer the kill needs there than at a
//     fresh seat, as a share of the hits a fresh seat needs.
//
// Off (the baseline and `heuristic-without:CommanderTrackFocus`) the seat
// is the threat weighting's and the focus's, as before.

// commanderLethal is the commander damage a player loses at: 21, or the
// table's setting.
func (st *state) commanderLethal() int {
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		return s.CommanderDamage
	}
	return 21
}

// commanderHitsLeft is how many of atk's hits seat (whose evaluation is
// e) still needs to take lethal commander damage from it, and how many a
// fresh seat would. ok is false for an attacker with no power, for a seat
// its hits kill as soon by life as by commander damage, where the track
// saves nothing, and for one more than horizon hits away, where the track
// is no plan (Sai, Master Thopterist's 1 power, 20 hits from a kill).
func (st *state) commanderHitsLeft(atk *protocol.CardView, seat *protocol.PlayerView, e *SeatEval, horizon int) (here, fresh int, ok bool) {
	pw := combatPower(atk)
	if pw <= 0 || seat == nil || e == nil {
		return 0, 0, false
	}
	lethal := st.commanderLethal()
	left := max(lethal-seat.CommanderDamage[atk.InstanceID], 0)
	here, fresh = (left+pw-1)/pw, (lethal+pw-1)/pw
	if here > horizon || (!e.CantLoseLife && here >= (e.Life+pw-1)/pw) {
		return 0, 0, false
	}
	return here, fresh, true
}

// ownCommander reports whether atk is one of the bot's commanders.
func (st *state) ownCommander(atk *protocol.CardView) bool {
	return atk != nil && atk.IsCommander && atk.Controller == st.me
}

// commanderTrackSeat is the open opponent that already has atk's damage
// and needs the fewest of its hits, "" when there is none, when its threat
// is well below that of focus, the table's focus seat, and with the switch
// off.
func (p *Policy) commanderTrackSeat(st *state, atk *protocol.CardView, focus string) string {
	if !p.cfg.CommanderTrackFocus || !st.ownCommander(atk) {
		return ""
	}
	best, bestHits, bestLife := "", 0, 0
	for _, e := range st.opps {
		if e == nil {
			continue
		}
		id := e.ID
		seat := st.seatByID(id)
		if e.Eliminated || e.Life <= 0 || seat == nil || seat.CommanderDamage[atk.InstanceID] <= 0 || canBeBlockedAt(st, id, atk) {
			continue
		}
		here, _, ok := st.commanderHitsLeft(atk, seat, e, p.cfg.CommanderTrackHits)
		if !ok || here <= 0 {
			continue
		}
		if best == "" || here < bestHits || (here == bestHits && e.Life < bestLife) {
			best, bestHits, bestLife = id, here, e.Life
		}
	}
	// #8551: only where threat is close. A 3/3 Grumgully, the Generous on
	// turn 5 does not leave the threat leader (×1.36) for a seat at ×0.66
	// because it has 6 of its damage there.
	if best != "" && focus != "" && best != focus && st.threatDamageScale(best) < p.cfg.CommanderTrackThreat*st.threatDamageScale(focus) {
		return ""
	}
	return best
}

// commanderTrackValue is what atk's open hit at def is worth for the hits
// it saves on its commander-damage track there, and the reason's tail.
func (p *Policy) commanderTrackValue(st *state, atk *protocol.CardView, def *SeatEval) (float64, string) {
	if !p.cfg.CommanderTrackFocus || p.cfg.NextKillBonus <= 0 || !st.ownCommander(atk) || def == nil || def.Life <= 0 || canBeBlockedAt(st, def.ID, atk) {
		return 0, ""
	}
	seat := st.seatByID(def.ID)
	here, fresh, ok := st.commanderHitsLeft(atk, seat, def, p.cfg.CommanderTrackHits)
	if !ok || here <= 0 || here >= fresh {
		return 0, ""
	}
	v := p.cfg.NextKillBonus * float64(fresh-here) / float64(fresh)
	return v, fmt.Sprintf(" (its damage here: %d of %d hits to go)", here, fresh)
}
