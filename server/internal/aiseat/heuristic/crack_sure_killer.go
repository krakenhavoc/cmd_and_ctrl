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
// With the switch on, the attackers of every opponent whose creatures
// that nothing at home can block (fliers against a board with no flier
// or reach) deal the bot its life on their own are left out of the
// expected damage on both sides of the comparison, read once against
// the whole home. The death term is unchanged and still prices them.
// A team table's one swing (#8521) is left as it was.

// crackSureKillers is the opposing creatures the expected damage leaves
// out: those of every opponent whose attackers that no creature in home
// can block deal the bot its life on their own. Nil with the switch off,
// at a team table, or with no such opponent.
//
// The kill is read from blocking alone, not from crackSwing: the swing's
// read is pessimistic (pumps, growth, a blocker that may be tapped), and
// where it calls a kill that the bot's blockers can still stop, their
// worth at home stays priced in full (judged-f5291767-2757-s2: Loki at 2
// life keeps two blockers home against the Wolves). An infect attacker's
// damage is poison, and is not counted.
func (p *Policy) crackSureKillers(st *state, home []*protocol.CardView) map[string]bool {
	if !p.cfg.CrackSkipsSureKillers || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife ||
		st.myEval.Life <= 0 || st.teamOpponents() || p.ownTurnNext(st) {
		return nil
	}
	var skip map[string]bool
	for _, o := range st.opps {
		if o == nil {
			continue
		}
		through := 0
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || !st.canCrackBack(c) || hasKeyword(c, "infect") {
				continue
			}
			blocked := false
			for _, b := range home {
				if couldBlock(st, st.me, c, b) {
					blocked = true
					break
				}
			}
			if !blocked {
				through += st.threatHit(c)
			}
		}
		if through < st.myEval.Life {
			continue
		}
		if skip == nil {
			skip = map[string]bool{}
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == o.ID && isCreature(c) {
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
