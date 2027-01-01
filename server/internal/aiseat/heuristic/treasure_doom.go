package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// treasure_doom.go is #10450 (data203): an activated ability on the stack
// that turns its pick into a noncreature artifact for good (Vraska,
// Betrayal's Sting's −2: "Target creature becomes a Treasure artifact with
// '{T}, Sacrifice this artifact: Add one mana of any color' and loses all
// other card types and abilities") already answers that pick, so removal
// cast above it at the same permanent buys only a card's worth of nothing.
//
// The −2 declares no purpose, so activationRemoves (#9574) never read it,
// and #10439's elkDooms reads only a row that leaves a creature behind. In
// seed 20310601, round 18 (seq 3923–3924), atraxa-superfriends activated
// the −2 at an opponent's Kodama of the East Tree and then cast Generous
// Gift at the same Kodama above it (+5.86, the price it had before the
// −2), over Gift at Woe Strider (+3.16). Had the Kodama stayed, Gift would
// have resolved first, its controller would have got a 3/3 Elephant, and
// the −2 would have been countered for no legal target.
//
// Unlike an Elk, the Treasure is no creature at all, so +1/+1 counters on
// the pick leave nothing to remove either. A change that ends ("until end
// of turn", "until your next turn") is not read. Only an opponent's
// permanent is read, so the bot's own and its teammates' keep every save
// and sacrifice read they had. It rides Config.StackActivatedRemoval, as
// #9574's read does.

// treasureDooms reports whether activated stack item it turns c, an
// opponent's permanent and one of its targets, into a noncreature artifact
// that has lost its other card types and abilities for good.
func (st *state) treasureDooms(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackActivatedRemoval || it.Kind != "activated" || c == nil || !st.isOpponent(c.Controller) {
		return false
	}
	text := it.AbilityText
	if text == "" {
		text = it.Label
	}
	if !treasureRow(text) {
		return false
	}
	return slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID })
}

// treasureRow reports whether text makes its target an artifact that
// loses all other card types and abilities, with no end to it.
func treasureRow(text string) bool {
	l := strings.ToLower(text)
	if strings.Contains(l, "until end of turn") || strings.Contains(l, "until your next turn") {
		return false
	}
	i := strings.Index(l, "becomes a ")
	if i < 0 {
		return false
	}
	rest := l[i:]
	return strings.Contains(rest, " artifact") && strings.Contains(rest, "loses all other card types and abilities")
}
