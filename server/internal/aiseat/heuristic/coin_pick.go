package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// coin_pick.go is #7627's Config.CoinPickNeedsReturn: Athreos,
// Shroud-Veiled's end-step coin counter is priced by the card it can bring
// back, not as removal.
//
// "At the beginning of your end step, put a coin counter on another target
// creature. Whenever a creature with a coin counter on it dies or is put
// into exile, return that card to the battlefield under your control." The
// counter does nothing to its pick. It pays off only when the creature
// later dies or is exiled and comes back to the bot. The row declares no
// purpose, so the pick fell to the plain removal price, and in
// judged-64c0fcbe-2989-s2 the coin went on Kamber, the Plunderer: an
// indestructible commander under Darksteel Mutation, over Pitiless
// Plunderer, an opposing 1/4 that can die.
//
// A pick is worth nothing when the card cannot come back to the bot that
// way:
//
//   - a token, which is not a card (CR 111.7);
//   - a commander, which its owner puts into the command zone (CR 903.9a)
//     before the return can find it;
//   - an indestructible creature, which damage and destroy effects do not
//     kill (CR 702.12b);
//   - a creature that already has a coin counter, since one is enough.
//
// Any other opposing creature is worth its body, which the bot gains if it
// dies. The bot's own creature is worth coinOwnShare of its body: the
// counter only brings it back after it dies.

// coinOwnShare is the share of its own creature's body a coin counter is
// worth to the bot: it returns the creature, but the bot had it already.
const coinOwnShare = 0.5

// coinCounterPick reports wording that puts a coin counter on its target
// creature (Athreos, Shroud-Veiled).
func coinCounterPick(text string) bool {
	text = strings.ToLower(text)
	return strings.Contains(text, "coin counter on another target creature") ||
		strings.Contains(text, "coin counter on target creature")
}

// coinPickValue prices the picks of a coin-counter trigger by the cards it
// can return to the bot. False when the switch is off or the pick is not a
// coin counter.
func (p *Policy) coinPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.CoinPickNeedsReturn || ch == nil || ch.PickTarget == nil || !coinCounterPick(st.ownPickText(ch)) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) || !coinCanReturn(c) {
			continue
		}
		body := *c
		body.Tapped, body.SummoningSick = false, false
		w := st.w.CreatureValue(&body)
		if c.Controller == st.me {
			w *= coinOwnShare
		}
		v += w
	}
	return v, true
}

// coinCanReturn reports whether a coin counter on creature c can bring its
// card back to the bot.
func coinCanReturn(c *protocol.CardView) bool {
	return !c.IsToken && !c.IsCommander && !hasKeyword(c, "indestructible") && c.Counters["coin"] == 0
}
