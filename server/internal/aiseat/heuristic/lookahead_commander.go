package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// lookahead_commander.go is Config.LookaheadKeepsCommander (#10180): with
// the lookahead on (`heuristic-lookahead`), a cast of the bot's own
// commander from the command zone keeps today's price and rank.
//
// The forecast's combat channel reads a body by its power and keywords.
// On the precon tables it passed over the deck's commander for whatever
// hit harder next turn: Ms. Bumbleflower, a 1/5 whose value is the
// counter and flying each spell gives, lost to Luminous Broodmoth and
// Exemplar of Light on turns 3 and 4 (seeds 34008 and 34006), and Gonti,
// Canny Acquisitor to Diluvian Primordial and Keiga on turns 8 and 9
// (seed 34002). Today's price already counts the bodies' stats, and what
// a commander is worth is the engine the deck is built around, which no
// channel reads. So the commander stays out of the forecast's
// re-ranking: the other casts are re-ranked among themselves, below it
// if today's price put it first.
//
// A lethal crack-back still comes first: when another cast stops one
// (lookaheadSurvival), the commander is weighed with the rest.

// lookaheadKeepsCommander reports whether cast m stays out of the
// lookahead's re-ranking: the bot's own commander, cast from the command
// zone, with no other cast's survival credit to weigh it against.
func (p *Policy) lookaheadKeepsCommander(st *state, m legal.Move, survival map[int]float64, index int) bool {
	if !p.cfg.LookaheadKeepsCommander || !p.ownCommanderCast(st, m) {
		return false
	}
	for i, d := range survival {
		if i != index && d > 0 {
			return false
		}
	}
	return true
}

// ownCommanderCast reports whether m casts the bot's own commander from
// the command zone.
func (p *Policy) ownCommanderCast(st *state, m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "command" {
		return false
	}
	c := st.mine[cp.InstanceID]
	return c != nil && c.IsCommander && c.Owner == st.me
}
