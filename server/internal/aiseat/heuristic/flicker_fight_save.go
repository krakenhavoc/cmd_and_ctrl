package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flicker_fight_save.go is #10044's Config.FlickerFightSaves: a flicker of
// an opponent's creature that an opposing fight on the stack has picked as
// its fighter saves the creature of the bot's team it would fight.
//
// A fight with an illegal target does nothing (CR 701.14b), and a flickered
// permanent comes back as a new object (CR 400.7), so the fight's pick is
// gone. #8027's OwnFlickerSaves (own_flicker_gain.go) prices the save when
// the flicker's pick is the victim, but a flicker of the fighter was priced
// only as the tap it returns with (tapped_flicker.go). At Two-Headed Giant
// (seed 15820801, round 8, seq 1083) an opponent's "{2}{G}, {T}: Target
// creature you control fights another target creature" had Wrathful Raptors
// (5/5) fight the teammate's commander, Mirko, Obsessive Theorist (3/5 with
// two +1/+1 counters). Eldrazi Displacer flickered Mirko at +1.74: saved,
// but it lost its counters. The Raptors were +1.47, the tap alone, though
// flickering them saves Mirko just the same, keeps its counters and taps the
// Raptors before the other team's combat.
//
// With the switch on, the fighter's flicker adds the save the victim's own
// flicker would be priced at: the chance the item removes it times what it
// is worth to the team. Off, it is priced as before.

// flickerFightSave is what a flicker of opposing creature c saves of the
// bot's team: the most any one opposing fight on the stack that has c as
// its fighter would remove. Zero with the switch off or nothing to save.
func (p *Policy) flickerFightSave(st *state, c *protocol.CardView) float64 {
	if !p.cfg.FlickerFightSaves || !p.cfg.OwnFlickerSaves || !p.cfg.PriceAnswers || c == nil || st.ally(c.Controller) {
		return 0
	}
	var best float64
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if st.ally(it.Controller) || !st.opposingThreat(it) || len(it.Targets) < 2 || it.Targets[0].ID != c.InstanceID {
			continue
		}
		// own_fight_row.go's reading of "target creature you control fights
		// another target creature": the first pick fights the second.
		if !twoPickFight.MatchString(it.Label) {
			continue
		}
		for _, ref := range it.Targets[1:] {
			v := st.bf[ref.ID]
			if v == nil || !st.ally(v.Controller) {
				continue
			}
			ns := st
			if v.Controller != st.me {
				ns = st.asMine(p, v.InstanceID)
				v = ns.bf[ref.ID]
			}
			t, threatened := ns.threatsTo(v, p.cfg.RemovalConfidence)
			if !threatened || t.sweep || !slices.Contains(t.items, i) || ns.answeredFor(v.InstanceID, t.top) {
				continue
			}
			best = max(best, t.chance*ns.permanentValue(v))
		}
	}
	return best
}
