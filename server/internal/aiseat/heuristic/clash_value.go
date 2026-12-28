package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clash_value.go — Config.PriceClashKeep (data51): a clash's "where do
// you put it?" (CR 701.30a: "That player may then put that card on the
// bottom of their library") is a scry of one revealed card. Who won is
// settled by the reveal (CR 701.30d), so the answer turns only on whether
// the bot wants that card as its next draw. Leaving it on top is the
// indifference point, 0; the bottom is priced as a scry's bottom lane,
// ScryKeep less the card's drawValue (scry_value.go), so a land the bot
// has no use for goes under and a card it wants stays.
//
// Before this every answer was "unrecognised choice" and the first,
// "Leave it on top of your library", always won: data51's all-heuristic
// replays kept Sunken Ruins on top of a ten-land board with seven cards in
// hand (seed 7543050, turn 14) and Arcane Signet over two lands in hand
// on eight lands (7545302, turn 8), each off Revive the Fallen.

// clashRevealedPrefix and clashRevealedSuffix bracket the revealed card's
// name in the engine's question (game/clash.go clashQuestionLocked).
const (
	clashRevealedPrefix = "Clash — you revealed "
	clashRevealedSuffix = ". Where do you put it?"
	clashBottomLabel    = "Put it on the bottom of your library"
	clashTopLabel       = "Leave it on top of your library"
)

// clashKeepValue prices one answer to the bot's own clash question. ok is
// false for any other prompt, or when the revealed card is not in the
// view's reveals.
func (p *Policy) clashKeepValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceClashKeep || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	if ch.Chooser != st.me || !strings.HasPrefix(ch.Reason, clashRevealedPrefix) {
		return 0, "", false
	}
	rest := strings.TrimPrefix(ch.Reason, clashRevealedPrefix)
	end := strings.Index(rest, clashRevealedSuffix)
	if end <= 0 {
		return 0, "", false
	}
	c := st.revealedCard(rest[:end])
	if c == nil {
		return 0, "", false
	}
	switch ch.PickOptions[*index].Label {
	case clashTopLabel:
		return 0, "clash: keep " + c.Name + " on top", true
	case clashBottomLabel:
		return p.cfg.ScryKeep - st.drawValue(p.cfg, st.revealedX(p.cfg, c)), "clash: bottom " + c.Name + ", priced as a scry", true
	}
	return 0, "", false
}
