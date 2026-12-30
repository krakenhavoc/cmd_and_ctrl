package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_exile.go is Config.SeenReadsExilePlay (#9263 question (2), ADR
// 0247 amendment 8): the seen-wipe and seen-fog readers (seen_wipe.go,
// seen_fog.go) read an opponent's face-up exiled card that opponent may
// cast as they read a card the bot has been shown in its hand.
//
// An impulse draw's "you may play it this turn", a plotted card, a
// foretold or warped one: each is face up in exile, and the view gives
// every seat its grant as `exile_play`, with `player` naming who may cast
// it and `until` how long (protocol's ExilePlayView, public like the rest
// of the grant). CastableHere is the viewer's own answer, so it never says
// which of an opponent's exiled cards that opponent may cast; exile_play
// does. A Fog or a Wrath of God an opponent's impulse draw left playable
// was one more unseen card.
//
// A card counts for seat when its grant names seat, its condition is met,
// and it is live in the window the reader asks about:
//
//   - for the bot's combat now (seenFog): live now, so not before its
//     NotBeforeSeq;
//   - before the bot's next turn (seenWipe): live by seat's own next turn
//     at the latest, and not a grant that ends this turn unless this is
//     seat's turn.
//
// Its cost is the grant's CostOverride when it has one, else the printed
// cost, read as generic mana when the grant lets any colour pay. Only
// exile is read, and only cards a grant opens: an exiled card no grant
// names, another seat's grant, and every hidden zone never count
// (seen_exile_internal_test.go).

// exileWindow is when a seen-card reader needs the card castable.
type exileWindow int

const (
	// exileNow is the bot's combat: the card must be live now.
	exileNow exileWindow = iota
	// exileByNextTurn is before the bot's next turn.
	exileByNextTurn
)

// seenExilePlays is the face-up exiled cards opposing seat may cast in
// window w by a grant the view shows, each as a copy whose ManaCost is
// what the grant charges; nil with the switch off.
func (st *state) seenExilePlays(seat string, w exileWindow) []protocol.CardView {
	if !st.exilePlayReads || seat == st.me || st.view == nil {
		return nil
	}
	var out []protocol.CardView
	for i := range st.view.Exile.Cards {
		c := &st.view.Exile.Cards[i]
		ep := c.ExilePlay
		if ep == nil || ep.Player != seat || ep.ConditionUnmet || !c.KnownByYou || c.Name == "" || c.FaceDown {
			continue
		}
		if !st.exilePlayLive(seat, ep, w) {
			continue
		}
		cp := *c
		if ep.CostOverride != "" {
			cp.ManaCost = ep.CostOverride
		}
		if ep.AnyColor && cp.ManaCost != "" {
			total, _ := minManaNeeds(cp.ManaCost)
			cp.ManaCost = "{" + strconv.Itoa(total) + "}"
		}
		out = append(out, cp)
	}
	return out
}

// exilePlayLive reports whether grant ep, held by seat, is live in window w.
func (st *state) exilePlayLive(seat string, ep *protocol.ExilePlayView, w exileWindow) bool {
	seq := st.view.Turn.Seq
	if w == exileNow {
		return ep.NotBeforeSeq <= seq
	}
	// Seat's own next turn is at most one round away.
	if ep.NotBeforeSeq > seq+len(st.view.Seats) {
		return false
	}
	switch ep.Until {
	case "end_of_turn", "next_end_step":
		as := st.view.Turn.ActiveSeat
		return as >= 0 && as < len(st.view.Seats) && st.view.Seats[as].ID == seat && ep.NotBeforeSeq <= seq
	}
	return true
}
