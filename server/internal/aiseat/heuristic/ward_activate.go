package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// ward_activate.go is Config.ActivateReadsWard (#7829, data68): an
// activated ability of the bot's whose pick is an opponent's permanent
// with a ward it cannot pay once the ability's mana is paid is countered
// by that ward (CR 702.21a), and the ability's cost (a counter, loyalty,
// a tap, the mana) is spent for nothing. CastReadsWard (ward_cast.go,
// #7275) reads this for a cast and PriceUnpaidWard (#6896) for a
// trigger's pick; the activate path read neither.
//
// data68's seed 680100 (round 9): Walking Ballista, every land tapped,
// pinged Pteramander in Winged Boots (ward {4}) three times, and each
// ping was countered. Seed 680311 (round 5): Garruk, Cursed Huntsman's
// −3 at Felix Five-Boots (ward {2}) with no mana open.

// activateWardCountered reports whether activation m picks an opposing
// permanent whose ward the bot cannot pay after paying m's mana.
func (p *Policy) activateWardCountered(st *state, m legal.Move, targets []targetRef) bool {
	if !p.cfg.ActivateReadsWard || st.seat == nil || len(targets) == 0 {
		return false
	}
	spent := st.moveManaCost(m)
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		if st.wardUnpayableAfter(st.bf[t.ID], p.cfg.FaceDownWard, spent, 0) {
			return true
		}
	}
	return false
}
