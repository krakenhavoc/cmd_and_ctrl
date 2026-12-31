package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// ramp_first_creature.go is Config.RampFirstLandCreature (#10347): ramp
// first (#6655, ramp_first.go) counts a small creature that sacrifices
// itself for lands as a ramp cast.
//
// bot386, seed 38610002, round 2, seq 152: m3c-tricky-terrain on two
// Forests, with Seer's Sundial and Apex Devastator in hand, cast Walking
// Ballista for X=1 (+1.28) over Sakura-Tribe Elder (+0.47). The Elder was
// on offer in six more main phases and never cast. rampCastAmount counts
// only a noncreature card, and a 1/1 body is all the cast price sees, but
// the Elder's row ("Sacrifice Sakura-Tribe Elder: Search your library for
// a basic land card, put it onto the battlefield tapped") is the land
// Cultivate or Rampant Growth would be, with a chump block before it.
//
// A cast counts when the card is a creature, not a commander, small
// (power at most rampFirstSmallPower, with its X), makes no mana itself
// (a dork is the cast price's own business), and has an activated row
// that sacrifices it and declares lands, while the ramp premium is open
// (rampFor). The amount is that row's lands.

// rampCreatureAmount is the lands a cast of a small land-sacrifice
// creature puts onto the battlefield (see the file comment); zero for any
// other move.
func (p *Policy) rampCreatureAmount(st *state, m legal.Move) int {
	if !p.cfg.RampFirstLandCreature || m.Kind != legal.KindCast {
		return 0
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil || c.IsCommander || !isCreature(c) || isLand(c) || repeatableMana(c) > 0 || c.Power+cp.XValue > rampFirstSmallPower {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "activated" && r.SacrificeSelf && r.Purpose != nil && r.Purpose.Lands > n {
			n = r.Purpose.Lands
		}
	}
	if n > 0 && p.rampFor(st, c, n) > 0 {
		return n
	}
	return 0
}
