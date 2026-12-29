package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_damage_order.go is Config.ModeDamageOrdersKills (bot281): the
// target order of a modal cast's damage bullet, which the enumerator
// tells as legal.TargetCandidate.Damage.
//
// A modal cast's offers are capped, about two per selection of
// bullets, each built from its clauses' first candidates. Players come
// ahead of permanents in the order (by threat), so every "deals 2
// damage to any target" of Kolaghan's and Prismari Command was offered
// at a face, and never at the Llanowar Elves, Servos and 1/1 tokens it
// would kill (bot281's arena: Prismari seeds 1, 4 and 6, Kolaghan's
// seed 2). With the switch an opponent's creature the damage kills
// comes first, by its board value, and an opponent whose face the
// damage kills before it, so the lethal shot is still offered.
// Choosing among the survivors stays Decide's job.

// modeKillOrder lifts a creature the bullet kills over every player
// (threat) and every other permanent (board value); modeKillSeatOrder
// lifts a face it kills over those.
const (
	modeKillOrder     = 1e6
	modeKillSeatOrder = 2e6
)

// modeDamageKills reports whether c is an opponent's creature that the
// candidate's declared bullet damage destroys.
func (p *Policy) modeDamageKills(st *state, c legal.TargetCandidate, card *protocol.CardView) bool {
	if !p.cfg.ModeDamageOrdersKills || c.Damage <= 0 || !isCreature(card) {
		return false
	}
	if !st.isOpponent(card.Controller) || p.teamLossCard(st, card) {
		return false
	}
	return damageKills(st.bf[c.Source.String()], card, c.Damage)
}

// modeDamageSeatOrder is an opponent's seat's place when the bullet's
// damage takes its last life.
func (p *Policy) modeDamageSeatOrder(st *state, c legal.TargetCandidate) (float64, bool) {
	if !p.cfg.ModeDamageOrdersKills || c.Damage <= 0 {
		return 0, false
	}
	id := c.ID.String()
	e := st.evals[id]
	if e == nil || e.Eliminated || !st.isOpponent(id) || p.teamLossSeat(st, id) || e.Life > c.Damage {
		return 0, false
	}
	return modeKillSeatOrder, true
}
