package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_counters_cast.go is #7671's Config.PriceCombatCounterCasts: a
// creature cast before the bot's combat is also worth the +1/+1 counters
// the bot's own beginning-of-combat triggers will put on it this turn.
//
// Hakbal of the Surging Soul declares its trigger ("each Merfolk creature
// you control explores", `fires: your_combat`, `team_counters` 1,
// `team_subtype` Merfolk), and only a copy of the trigger read it
// (copy_value.go). With three mana, Cold-Eyed Selkie (a Merfolk) was priced
// at its 1/1 body, 0.69, below Benthic Biomancer's adapt, so the bot spent
// two mana on the adapt and left one idle (judged-6d22fb27-1708-s1).
//
// The counters are priced as copy_value.go prices the same trigger's: at a
// creature's Power and Toughness weights, times the bot's counter doublers.
// Only this turn's trigger counts. Later turns' are left out, since the
// body may not live to see them.

// combatCountersCastValue is what the bot's own your_combat rows add to
// creature card cast now.
func (p *Policy) combatCountersCastValue(st *state, card *protocol.CardView) float64 {
	if !p.cfg.PriceCombatCounterCasts || card == nil || !isCreature(card) || card.CantHaveCounters ||
		!st.myTurn || !stepUpcoming(st.view, "begin_combat") {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for j := range b.AbilityRows {
			pp := b.AbilityRows[j].Purpose
			if b.AbilityRows[j].Kind != "triggered" || pp == nil || pp.Fires != "your_combat" || pp.TeamCounters <= 0 {
				continue
			}
			if pp.TeamSubtype == "" || hasSubtypeWord(card, strings.ToLower(pp.TeamSubtype)) {
				n += pp.TeamCounters
			}
		}
	}
	return float64(n*st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
}
