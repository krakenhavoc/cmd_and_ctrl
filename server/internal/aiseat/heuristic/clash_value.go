package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clash_value.go is Config.PriceClashBottom (#7481, data51). A clash (CR
// 701.30a) asks each clasher an option_pick, "Clash — you revealed X.
// Where do you put it?", with "Leave it on top of your library" first and
// "Put it on the bottom of your library" second (game/clash.go). No reader
// priced it, so both answers scored 0 and the first won: the bot left
// every clashed card on top, Sunken Ruins on a ten-land board among them
// (seed 7543050, T14). Who won is settled by the reveal (CR 701.30d), so
// the question is a scry of one card, and it is priced as one: "top" at
// 0, "bottom" at ScryKeep less the card as the next draw (drawValue,
// scry_value.go). The card is read from the view's reveals, as explore's
// confirm reads it (free_value.go); a card it cannot find keeps the old
// answer.

// The engine's clash question and answers (game/clash.go), exported for
// the test that pins the wording.
const (
	ClashReasonPrefix = "Clash — you revealed "
	ClashReasonInfix  = ". Where do you put it?"
	ClashBottomAnswer = "Put it on the bottom of your library"
	ClashTopAnswer    = "Leave it on top of your library"
)

// clashBottomValue prices one answer to the bot's own clash question. ok
// is false with the switch off, for any other prompt, or when the
// revealed card is not in the view's reveals.
func (p *Policy) clashBottomValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceClashBottom || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) ||
		!strings.HasPrefix(ch.Reason, ClashReasonPrefix) {
		return 0, "", false
	}
	rest := strings.TrimPrefix(ch.Reason, ClashReasonPrefix)
	end := strings.Index(rest, ClashReasonInfix)
	if end < 0 {
		return 0, "", false
	}
	c := st.revealedCard(rest[:end])
	if c == nil {
		return 0, "", false
	}
	switch ch.PickOptions[*index].Label {
	case ClashTopAnswer:
		return 0, "clash: keep it on top", true
	case ClashBottomAnswer:
		return p.cfg.ScryKeep - st.drawValue(p.cfg, c), "clash: bottom it as a scry would", true
	}
	return 0, "", false
}
