package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_walker_extra.go is Config.RaceSpareKillsWalker (#8017, judged67):
// once a committed race's swing is declared, an attacker outside it that
// certainly kills an opponent's planeswalker attacks it, while the
// reserve is spare.
//
// raceAttack reads every creature outside the swing as the reserve its
// crack-back check counted on, and stops, so sureWalkerKill (#7611),
// which decideAttack asks after the race, never sees the leftovers. A
// race of four at a seat on 14 kept Marauding Raptor home on 37 life
// beside Ugin, the Ineffable on 1 loyalty, with Ugin's controller holding
// no creature and no untapped land (judged-ffddfdd9-1496-s2).
//
// The reserve is given up only when it is spare (spareReserve, #7413):
// no crack-back the table shows kills the bot with nothing home. The
// kill is sureWalkerKill's: nothing untapped at the walker's seat can
// block the attacker, and its power reaches the loyalty left. Its price
// still charges what the attacker is worth at home and the damage it
// would deal a player.

// raceWalkerExtra is the leftover attacker that kills a planeswalker
// after a race's swing, if any.
func (p *Policy) raceWalkerExtra(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.RaceSpareKillsWalker || !p.spareReserve(st) {
		return aiseat.Decision{}, false
	}
	var home []*protocol.CardView
	if p.cfg.AttackKeepsBlockers {
		home = homeBlockers(st)
	}
	d, ok := p.sureWalkerKill(st, moves, home, 0, 0)
	if !ok {
		return aiseat.Decision{}, false
	}
	why := strings.TrimPrefix(strings.Replace(d.Reason, ", before an attrition plan", "", 1), "attack: ")
	d.Reason = "attack: the race's swing is declared and the reserve is spare; " + why
	return d, true
}
