package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_sure_killer.go is Config.CrackSkipsSureKillers (#9937): the
// crack-back's expected damage leaves out an opponent whose swing kills
// the bot whatever stays home.
//
// crackFocusCost (#8135) prices the crack-back twice over: the chance the
// opponents that swing at the bot kill it (CrackBackDeath), and the
// expected damage of the pooled swing on the life curve (lifeLossCost).
// An opponent whose swing alone kills the bot through every blocker it
// has is in both. Where it swings at the bot the bot is dead, which the
// death term prices; where it doesn't, its damage is zero. Its share of
// the pooled damage is a loss the bot never survives to feel, yet it
// moves the point on the life curve where every other point is priced,
// deep into the danger zone where a point costs most.
//
// In the bot297 audit (develop fbb733bd6, seed 29700300, round 6) Gruul
// Counters is on 11, focused by two seats. Seat 1 has six 2/2 flying
// Drakes, 12 damage the Gruul board can't block. The other seats have
// 1- and 2-power ground creatures. Grumgully (5/5), Voracious Hydra (5/6)
// and Bristly Bill each read "needed at home −1.59": the Drakes' 4 points
// of pooled damage put the bot near 4 life, where the one ground point a
// blocker stops was priced as if it were the bot's last. All three
// stayed home, and the Drakes killed the bot the next round.
//
// With the switch on, the attackers of every opponent whose own swing
// (crackSwing, each blocker at home stopping one attacker) reaches the
// bot's life or poison budget, or carries a lethal commander, with the
// whole home blocking, are left out of the expected damage on both sides
// of the comparison. The death term is unchanged and still prices them.
// A team table's one swing (#8521) is left as it was.

// crackSureKillers is the opposing creatures the expected damage leaves
// out: those of every opponent whose swing alone kills the bot against
// home. Nil with the switch off, at a team table, or with no such
// opponent.
func (p *Policy) crackSureKillers(st *state, home []*protocol.CardView) map[string]bool {
	if !p.cfg.CrackSkipsSureKillers || st.view == nil || st.teamOpponents() || p.ownTurnNext(st) {
		return nil
	}
	r, _, _ := p.crackBackSwings(st, home, nil)
	var skip map[string]bool
	for i, s := range r.swings {
		if i >= len(st.opps) || st.opps[i] == nil {
			break
		}
		if !((r.life > 0 && s.lost >= r.life) || s.poison >= r.budget || s.commander) {
			continue
		}
		if skip == nil {
			skip = map[string]bool{}
		}
		for j := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[j]
			if c.Controller == st.opps[i].ID && isCreature(c) {
				skip[c.InstanceID] = true
			}
		}
	}
	return skip
}

// crackFocusDelta is what moving the bot's blockers from home to without
// costs its defence under CrackBackFocus: crackFocusCost on out (the
// state after the attack) with without, less on in with home. The sure
// killers are read once, against home, and left out of both sides.
func (p *Policy) crackFocusDelta(out *state, without []*protocol.CardView, in *state, home []*protocol.CardView) float64 {
	skip := p.crackSureKillers(in, home)
	return p.crackFocusCostSkip(out, without, skip) - p.crackFocusCostSkip(in, home, skip)
}
