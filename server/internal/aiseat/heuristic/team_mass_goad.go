package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_mass_goad.go — #8814: a mass goad at a team table
// (Config.TeamMassGoad, with TeamAware).
//
// massGoadValue (mass_goad.go, #7154) prices each opposing creature a mass
// goad reaches at two shares: the tap share, because a creature without
// vigilance that must attack is still tapped on the bot's next turn, and,
// while its controller has another live opponent, the same share again
// for the attack turned away from the bot. At a team table every other
// opponent of that controller is the bot's teammate (CR 102.3), so the
// attack is turned from the bot onto its own team, which gains the team
// nothing. In judged109's seed 10900001 round 7 (Emperor) the bot's
// emperor, with no creature of its own, cast Taunt from the Rampart at
// +66.84, against 6.27 for the next move. Its general on 7 was the only
// player the other team's general could reach (range of influence 1,
// CR 801, 809), and that general's whole army came at it.
//
// With the switch on, at a table where the bot has a teammate:
//
//   - a teammate's creature is not goaded (a "creatures you don't
//     control" goad makes it attack too, which is no gain);
//   - a creature whose controller can attack someone other than the bot
//     and the bot's team keeps both shares, as at a free-for-all table;
//   - one whose controller can attack only the bot's teammates (the bot
//     aside) keeps the tap share, and its power counts against each of
//     those teammates; when that power reaches a teammate's life the cast
//     is priced as the heads-up forced attack is (idleForcedAttack);
//   - one whose controller can attack only the bot is read as heads-up
//     (goad_heads_up.go): the tap share only for an attack the bot holds,
//     and its power against the bot's life.
//
// Who a controller can attack is its live opponents inside its range of
// influence (CR 801.2: the players within that many seats of it), or
// every live opponent at a table with no limited range.

// teamGoadValue is what goading o adds at a team table, adding o's power
// to *atMe or to (*atMates)[mate] for the players of the bot's team the
// forced attack can reach.
func (st *state) teamGoadValue(cfg Config, o *protocol.CardView, share float64, atMe *int, atMates *map[string]int) float64 {
	body := *o
	body.Tapped, body.SummoningSick = false, false
	cv := st.w.CreatureValue(&body)
	reach := st.attackableBy(o.Controller)
	var mates []string
	other, me := false, false
	for _, id := range reach {
		switch {
		case id == st.me:
			me = true
		case st.mate(id):
			mates = append(mates, id)
		default:
			other = true
		}
	}
	vigilant := hasKeyword(o, "vigilance")
	switch {
	case other:
		// Free-for-all reading: someone off the bot's team takes it.
		v := share * cv
		if !vigilant {
			v += share * cv
		}
		return v
	case len(mates) > 0:
		if *atMates == nil {
			*atMates = map[string]int{}
		}
		for _, m := range mates {
			(*atMates)[m] += max(o.Power, 0)
		}
		if vigilant {
			return 0
		}
		return share * cv
	case me:
		*atMe += max(o.Power, 0)
		if !vigilant && (!cfg.HeadsUpGoadNeedsHold || st.holdsAttack(o)) {
			return share * cv
		}
	}
	return 0
}

// goadKillsMate reports whether the goaded power that can reach some live
// teammate of the bot is at least that teammate's life.
func (st *state) goadKillsMate(atMates map[string]int) bool {
	for id, p := range atMates {
		e := st.evals[id]
		if e == nil || e.Eliminated || e.CantLoseLife {
			continue
		}
		if p > 0 && p >= e.Life {
			return true
		}
	}
	return false
}

// attackableBy is the players seat id can attack: its live opponents
// (not on its team), inside its range of influence when it has one
// (CR 801.2), counted along the seats of the players still in the game.
func (st *state) attackableBy(id string) []string {
	v := st.view
	var ring []int
	at := -1
	for k := range v.Seats {
		s := &v.Seats[k]
		if s.Eliminated {
			continue
		}
		if s.ID == id {
			at = len(ring)
		}
		ring = append(ring, k)
	}
	if at < 0 {
		return nil
	}
	self := &v.Seats[ring[at]]
	n := len(ring)
	var out []string
	for k, si := range ring {
		if k == at {
			continue
		}
		s := &v.Seats[si]
		if self.Team != 0 && s.Team == self.Team {
			continue
		}
		if st.sameTeam(id, s.ID) {
			continue
		}
		if r := self.RangeOfInfluence; r > 0 {
			d := (k - at + n) % n
			if n-d < d {
				d = n - d
			}
			if d > r {
				continue
			}
		}
		out = append(out, s.ID)
	}
	return out
}
