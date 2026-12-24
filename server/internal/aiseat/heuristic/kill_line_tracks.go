package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_line_tracks.go is Config.KillLineTracks (#6724): the kill search
// counts a line that kills by poison or commander damage.
//
// kill_tracks.go (#6728) taught the attack that ten poison counters or 21
// damage from one commander kill a seat whatever its life (CR 704.5c,
// 903.10a). The search for a cast that makes the swing lethal still
// asked only about life, and counts infect as no damage at all. In
// judged29's judged-3d14927d-942-s1 a seat had no untapped creature, and
// Overrun makes the bot's 7/7 infect Hydra a 10/10: the bot spent the
// mana on something else.
//
// With the switch on, a line whose pumps, bodies or removal let the swing
// kill a seat on one of those tracks is a kill, with nothing to spare. As
// with life, a seat the attack alone already kills that way is left to
// the attack.

// baseTracks is the seats the attack alone kills by poison or commander
// damage.
func (p *Policy) baseTracks(st *state, b lethalBoard) map[string]bool {
	if !p.cfg.KillLineTracks || !b.precomb {
		return nil
	}
	out := map[string]bool{}
	for _, o := range b.opps {
		attackers, blockers := p.teamSwing(st, o, nil, nil, nil, nil, false, nil, b.spare)
		out[o.ID] = p.trackKillPast(st, o, attackers, blockers)
	}
	return out
}

// lineTrackKill reports whether the line's swing at o kills it by poison
// or commander damage where the attack alone does not.
func (p *Policy) lineTrackKill(st *state, b lethalBoard, o *SeatEval, attackers, blockers []*protocol.CardView) bool {
	return p.cfg.KillLineTracks && !b.baseTracks[o.ID] && p.trackKillPast(st, o, attackers, blockers)
}
