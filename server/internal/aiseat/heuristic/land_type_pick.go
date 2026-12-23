package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_type_pick.go is #7442 (#3615 data49): March from Velis Vel's
// "Choose a nonbasic land type. Each land you control of that type
// becomes a copy of target creature you control until end of turn" is
// an option pick over CR 205.3i's nonbasic land types, which no reader
// priced. Every answer scored 0 ("unrecognised choice") and the first,
// Cave, always won: with Urza's Mine, Urza's Tower and a Forest that is
// every land type on the battlefield (m3c-tricky-terrain, seed 7490507,
// turn 11), one land became a copy instead of three.
//
// With Config.LandTypePickCountsOwn, a pick the bot makes whose question
// asks for a nonbasic land type is answered by how many of the bot's own
// lands have each type, read from their type lines (a land with every
// type, as an everything counter makes it, counts for each). The type
// most of them have wins; a type none has scores 0, so the enumerator's
// first answer is kept only when no type matches.
//
// Pricing the cast itself when no land has any nonbasic type (data49's
// turn-4 March with two Islands and a Forest) is not done here: the view
// carries no oracle text for a card in hand, so nothing tells the
// heuristic that the spell counts land types.

// nonbasicLandTypeQuestion is the phrase the prompt's reason carries
// (March from Velis Vel's "choose a nonbasic land type").
const nonbasicLandTypeQuestion = "choose a nonbasic land type"

// landTypePickValue prices option index of an own "choose a nonbasic
// land type" pick by the number of the bot's lands that have that type.
// False when the Config does not price it or the prompt is another pick.
func (st *state) landTypePickValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.LandTypePickCountsOwn || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) ||
		(ch.Chooser != "" && ch.Chooser != st.me) || !strings.Contains(strings.ToLower(ch.Reason), nonbasicLandTypeQuestion) {
		return 0, "", false
	}
	sub := strings.ToLower(strings.TrimSpace(ch.PickOptions[*index].Label))
	if sub == "" {
		return 0, "", false
	}
	n := st.countMine(func(c *protocol.CardView) bool { return isLand(c) && hasSubtypeWord(c, sub) })
	return float64(n), "the land type the most of our lands have", true
}
