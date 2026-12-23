package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_keyword_grant.go is Config.IdleKeywordGrants (#7274, #3615
// judged27): a self grant of a combat keyword until end of turn, in the
// bot's own turn after combat, has no combat left to change.
//
// Boros Reckoner's "{R/W}: This creature gains first strike until end of
// turn." declares only the `pump` answer, so idle_pump.go's toughness
// rule does not read it and it kept the flat ActivateBase. With Seal of
// Cleansing held (Config.RemovalRowsHarmOwn), the bot spent its spare
// mana on first strike in its postcombat main phase
// (judged-224d5b5e-877-s1), where the expert passes. First strike,
// double strike, trample, menace, flying, reach and vigilance until end
// of turn do nothing once the bot's last combat of the turn is over
// (CR 702.7, 702.4, 702.19, 702.111, 702.9, 702.17, 702.20), so the row
// waits for the stack there, as an idle toughness pump does. In any
// other step, or while the stack threatens the source, it keeps its
// price.

// selfCombatKeywordGrant matches a row that only gives its own source
// one combat keyword until end of turn.
var selfCombatKeywordGrant = regexp.MustCompile(`(?i):\s*(?:this creature|it) gains (?:first strike|double strike|trample|menace|flying|reach|vigilance) until end of turn\.?$`)

// idleKeywordGrant reports whether activating row on src now is a self
// combat-keyword grant after the bot's own combat, with nothing for it
// to change.
func (st *state) idleKeywordGrant(src *protocol.CardView, row *protocol.ActivatedAbilityView, conf float64) bool {
	if src == nil || row == nil || src.Controller != st.me || !isCreature(src) || !st.myTurn {
		return false
	}
	if st.step != "postcombat_main" && st.step != "end" {
		return false
	}
	if !selfCombatKeywordGrant.MatchString(row.Label) {
		return false
	}
	_, threatened := st.threatsTo(src, conf)
	return !threatened
}
