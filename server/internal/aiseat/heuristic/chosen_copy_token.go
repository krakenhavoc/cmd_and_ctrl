package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_copy_token.go is Config.ChosenCopyIsNewToken (#7621): the token an
// own_permanents pick copies ("choose one of those creatures to copy", a
// populate) is priced as the new token it is.
//
// foreign_picks.go priced it as the original without its tap, damage and
// command: an original cast last turn passed its summoning sickness on to
// the copy, and one that had been there a while passed on its freedom to
// attack, its counters and the haste its Equipment gave it. A copy takes
// the copiable values only. And a copy of a legendary permanent
// the bot already controls was worth its whole body, though the legend
// rule keeps one of the two.
//
// With the switch:
//
//   - the copy has none of the original's counters or restrictions, nor
//     the keywords its attachments say they give it;
//   - a creature copy made on the bot's own turn, before its attack, is
//     summoning-sick unless it has haste;
//   - a copy of a legendary permanent the bot already controls is worth
//     what the better of the two adds to the one it had, never less than
//     nothing.

// newTokenCopy is the token a copy of c made now would be.
func (st *state) newTokenCopy(c *protocol.CardView) protocol.CardView {
	b := copyBody(c)
	b.DamageMarked, b.IsCommander, b.IsToken = 0, false, true
	b.Restrictions, b.AttachedTo = nil, nil
	b.AttackingTarget, b.BlockingTarget = "", ""
	b.Abilities = st.ownKeywords(c)
	b.SummoningSick = st.myTurn && st.attackToCome() && isCreature(&b) && !hasKeyword(&b, "haste")
	return b
}

// ownKeywords is c's keywords less those a permanent attached to it says it
// gives ("Attached creature has haste and shroud.").
func (st *state) ownKeywords(c *protocol.CardView) []string {
	out := c.Abilities
	for _, a := range st.bfCards() {
		if a.AttachedTo == nil || a.AttachedTo.ID != c.InstanceID {
			continue
		}
		for i := range a.AbilityRows {
			r := &a.AbilityRows[i]
			l := strings.ToLower(r.Label)
			if r.Kind != "static" || !(strings.HasPrefix(l, "attached creature has ") ||
				strings.HasPrefix(l, "equipped creature has ") || strings.HasPrefix(l, "enchanted creature has ")) {
				continue
			}
			out = slices.DeleteFunc(slices.Clone(out), func(kw string) bool {
				return strings.Contains(l, strings.ToLower(strings.TrimSpace(kw)))
			})
		}
	}
	return out
}

// legendRuleGain is what a copy worth v of the legendary permanent c adds
// when the bot already controls one with that name: it keeps the better of
// the two. v itself when the legend rule takes neither.
func (st *state) legendRuleGain(c *protocol.CardView, v float64) float64 {
	if !isLegendaryLine(c.TypeLine) {
		return v
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.Name == c.Name && isLegendaryLine(b.TypeLine) {
			return max(0, v-st.permanentValue(b))
		}
	}
	return v
}
