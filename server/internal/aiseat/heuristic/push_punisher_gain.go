package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_punisher_gain.go — Config.PushReadsPunisherGain (#3615 bot315):
// the all-in kill (lethalPushAs) counts the life the defender's own
// attack-count trigger gains it.
//
// Aurelia, the Law Above: "Whenever a player attacks with five or more
// creatures, Aurelia deals 3 damage to each of your opponents and you
// gain 3 life." The trigger resolves in the declare attackers step,
// before any combat damage, so a swing of five at Aurelia's controller
// has to deal its life plus 3. lethalPushAs compared the swing with the
// life as it was. Seed 31510008 turn 24: a seat on 6 with Aurelia and
// Danitha untapped; the bot sent Linvala and four Humans "all-in for the
// kill", 8 got through, the seat went to 9 and lived on 1, two Humans
// died to the blocks and the bot took 3. Seed 31510006 turn 28: 17 at a
// seat on 16, Aurelia's 3 left it on 2, and Questing Beast died to her
// block.
//
// With the switch on, a swing whose attackers bring the bot's count to
// such a row's threshold needs the defender's life plus what the rows it
// crosses gain the defender (or a seat sharing its life). A swing that
// falls short of that still kills when fewer of its attackers, staying
// under the first threshold that gains, kill the life as it is: that is
// the kill attack_punisher_kill.go then makes.

// pushGainCandidates caps the attackers searched for a kill under the
// threshold, as punisherKillCandidates does.
const pushGainCandidates = punisherKillCandidates

// punisherGainAt is the life the defender's seat gains from opponents'
// attack-count triggers when the bot's declared attackers go from have
// to have+extra, and the lowest count at which any of it is gained (0
// when none is).
func (st *state) punisherGainAt(def string, have, extra int) (gain, first int) {
	for n := have + 1; n <= have+extra; n++ {
		gifts, _ := st.attackPunishGifts(n)
		for seat, g := range gifts {
			if g == nil || g.lifeGain <= 0 || !st.sameLife(seat, def) {
				continue
			}
			gain += g.lifeGain
			if first == 0 {
				first = n
			}
		}
	}
	return gain, first
}

// pushGainShort reports whether swing sw, which deals through damage at
// def, falls short of the kill once the defender's own attack-count life
// gain is counted, with no smaller kill under the gaining threshold.
// lethal is the swing's damage at a set of attackers through the seat's
// best blocks.
func (p *Policy) pushGainShort(st *state, def *SeatEval, sw []*protocol.CardView, through int, lethal func([]*protocol.CardView) int) bool {
	if !p.cfg.PushReadsPunisherGain || !p.cfg.AttackPunishers {
		return false
	}
	// Only the bot's own creatures still to be declared add to its
	// count: one already declared is in myAttackers, and a token put
	// onto the battlefield attacking was never declared (CR 508.4).
	var joining, fixed []*protocol.CardView
	for _, c := range sw {
		if c.Controller == st.me && c.AttackingTarget == "" && st.bf[c.InstanceID] != nil {
			joining = append(joining, c)
		} else {
			fixed = append(fixed, c)
		}
	}
	have := st.myAttackers()
	gain, first := st.punisherGainAt(def.ID, have, len(joining))
	if gain <= 0 || through >= def.Life+gain {
		return false
	}
	// A kill with fewer attackers, below the first gaining threshold.
	room := first - 1 - have
	if room <= 0 {
		return true
	}
	cands := slices.Clone(joining)
	if len(cands) > pushGainCandidates {
		slices.SortStableFunc(cands, func(a, b *protocol.CardView) int { return combatPower(b) - combatPower(a) })
		cands = cands[:pushGainCandidates]
	}
	for k := 1; k <= room && k <= len(cands); k++ {
		found := false
		combos(len(cands), k, func(idx []int) bool {
			set := slices.Clone(fixed)
			for _, j := range idx {
				set = append(set, cands[j])
			}
			if lethal(set) >= def.Life {
				found = true
				return false
			}
			return true
		})
		if found {
			return false
		}
	}
	return true
}
