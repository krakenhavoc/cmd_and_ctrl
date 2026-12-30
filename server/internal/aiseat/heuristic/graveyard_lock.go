package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_lock.go is Config.PriceGraveyardLock (#9679, bot276): a
// permanent that exiles every graveyard as it enters, or whose static exiles
// creatures instead of letting them die, is priced by what it takes from
// the bot as well as from the table.
//
// Rest in Peace's view declares both halves: an enters trigger, "Exile all
// graveyards", and a static row with stops_deaths {whose: "all"}. Its cast
// was priced as any two-mana permanent, a flat +1.10. At seed 2760003 on
// turn 8, orzhov-aristocrats cast it with Blood Artist, Zulaport Cutthroat
// and Bastion of Remembrance on its battlefield, and Teysa, Sun Titan,
// Elenda and Cruel Celebrant in its graveyard. The opponents held two
// cards. It exiled its own four creature cards and switched off its three
// death payoffs for the rest of the game. At seed 2760005 on turn 6,
// esper-control cast it into fifteen cards of its own (Treasure Cruise and
// Dig Through Time fuel) against the opponents' four.
//
// With the switch on, such a cast's price gains a term:
//
//   - for an enters trigger that exiles all graveyards, each living
//     opponent's graveyard in graveyardHateValue's units (a teammate's is a
//     cost there), less the bot's own graveyard in the same units;
//   - for a stops_deaths static that covers the bot's own creatures (whose
//     "all" or "yours"), graveyardLockDeathCost for each death payoff row
//     (Purpose.DeathPayoff) on a permanent the bot controls.
//
// A net below zero declines the cast at graveyardLockDeclined, below
// passing. Otherwise up to graveyardLockCap of it is added, so an exile of a
// reanimator's full graveyard ranks above an idle permanent. A Leyline of the
// Void (whose "opponents", no enters trigger) is not such a card, and keeps
// its price.

// graveyardLockDeathCost is what a death payoff of the bot's that the
// static turns off for the rest of the game costs: a little more than a
// creature card exiled from its graveyard.
const graveyardLockDeathCost = 1.0

// graveyardLockCap caps what an exile of the opponents' graveyards adds to
// the cast.
const graveyardLockCap = 3.0

// graveyardLockDeclined is a declined lock's price: below passing.
const graveyardLockDeclined = -1.0

// graveyardLockValue is the term described above for casting card. ok is
// false when the switch is off or card has neither half.
func (p *Policy) graveyardLockValue(st *state, card *protocol.CardView) (float64, bool) {
	if !p.cfg.PriceGraveyardLock || card == nil || !isPermanentSpell(card) {
		return 0, false
	}
	exilesAll, stopsOwn := false, false
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind == "triggered" && r.Enters && strings.Contains(strings.ToLower(r.Label), "exile all graveyards") {
			exilesAll = true
		}
		if s := r.StopsDeaths; s != nil && (s.Whose == "all" || s.Whose == "yours") {
			stopsOwn = true
		}
	}
	if !exilesAll && !stopsOwn {
		return 0, false
	}
	var v float64
	if exilesAll {
		for _, id := range st.livingOpponentIDs() {
			v += st.graveyardHateValue(p.cfg, []targetRef{{Kind: "player", ID: id}})
		}
		// graveyardHateValue charges the bot's own graveyard with
		// SelfTargetPenalty, a price for picking it as a target; the
		// cast picks nothing, so only the cards are charged.
		v += st.graveyardHateValue(p.cfg, []targetRef{{Kind: "player", ID: st.me}}) + p.cfg.SelfTargetPenalty
	}
	if stopsOwn {
		for _, c := range st.bfCards() {
			if c.Controller != st.me || c.InstanceID == card.InstanceID {
				continue
			}
			for i := range c.AbilityRows {
				if pv := c.AbilityRows[i].Purpose; pv != nil && pv.DeathPayoff {
					v -= graveyardLockDeathCost
				}
			}
		}
	}
	return min(v, graveyardLockCap), true
}
