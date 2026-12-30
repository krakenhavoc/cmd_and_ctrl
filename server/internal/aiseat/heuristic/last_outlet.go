package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// last_outlet.go is Config.KeepLastOutlet (#3615 bot192): the bot's only
// free sacrifice outlet costs, when it is itself sacrificed, the deaths
// it would still turn into drains.
//
// sacrificeCost prices a sacrificed permanent at its board value less the
// death payoffs its death fires. For an outlet that is the whole loss
// only when another outlet stays: with none, every creature the bot keeps
// loses its way to die on the bot's timing (in response to removal, after
// a chump block, in a drain kill). A Viscera Seer that entered tapped
// under Kinjalli's Sunwing priced as a tapped, summoning-sick 1/1, less
// Syr Konrad's and Falkenrath Noble's credit: 0.22. So the bot cast it
// and scried off it to itself the same main phase, beside Konrad, Noble
// and Sanguine Bond (seed 19201000, turn 8, judged-7fb5b629-1372-s2).
//
// With the switch on, sacrificing a permanent with a sacrifice-outlet row
// while no other permanent of the bot's has one also costs
// Config.DeathPayoff for each death_payoff row that stays, for each
// creature that stays, up to outletFodderCap: outletCastValue's price of
// an outlet, counted over every creature rather than tokens alone, since
// a creature dying anyway is the fodder dying-anyway windows spend.
// sacrificeCost scales it by the chance the bot keeps the outlet, so an
// outlet that is dying anyway costs nothing more. Off (the baseline and
// `heuristic-without:KeepLastOutlet`) the outlet is its body.
//
// Config.EdictKeepsLastOutlet (#9261, judged114) charges the same price
// in an edict's pick, choices.go's choiceSacrifice, which prices the
// creature given up by sacrificeLoss rather than sacrificeCost. Without
// it Viscera Seer, the only outlet beside Syr Konrad, went to the bot's
// own Accursed Marauder's edict over the spent Marauder (seed 11410106,
// round 5, judged-09f6d6b1-778-s2), and beside Falkenrath Noble and
// Konrad to another (seed 11410100, round 13, judged-e3f7eafe-2422-s0).

// lastOutletKeep is what sacrificing c, among `ids`, adds for being the
// bot's last free sacrifice outlet. Zero with the switch off, for any
// other permanent, and when another outlet stays.
func (p *Policy) lastOutletKeep(st *state, c *protocol.CardView, ids []string) float64 {
	if !p.cfg.KeepLastOutlet || p.cfg.DeathPayoff == 0 || c == nil || c.Controller != st.me || !hasSacrificeOutlet(c) {
		return 0
	}
	fodder := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || slices.Contains(ids, b.InstanceID) {
			continue
		}
		if hasSacrificeOutlet(b) {
			return 0
		}
		if isCreature(b) {
			fodder++
		}
	}
	payoffs := st.deathPayoffRows(ids)
	return p.cfg.DeathPayoff * float64(payoffs*min(fodder, outletFodderCap))
}

// edictOutletKeep is lastOutletKeep summed over an edict's pick `ids`,
// read off the battlefield, since a prompt's options carry no ability
// rows. Zero with Config.EdictKeepsLastOutlet off (#9261).
func (p *Policy) edictOutletKeep(st *state, ids []string) float64 {
	if !p.cfg.EdictKeepsLastOutlet {
		return 0
	}
	var v float64
	for _, id := range ids {
		v += p.lastOutletKeep(st, st.bf[id], ids)
	}
	return v
}
