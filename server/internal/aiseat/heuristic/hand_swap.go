package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_swap.go is #7530's Config.PriceHandSwaps: a "you may exile your
// hand and draw N" prompt weighs the hand it gives up against the draw.
//
// Wheel of Potential asks every player "exile your hand and draw N
// cards?", and Herigast, Erupting Nullkite asks its caster the same for
// three. The confirm had no reader, so the accept branch won at its flat
// 1.00: in data54's arena games 16 of 16 prompts were a yes, 12 of them
// giving up a hand of four to six cards for three (7585500, turn 3: six
// cards, among them Wonderscape Sage and Garruk's Uprising, for three).
//
// The prompt now says a yes exiles the hand (AcceptExilesHand) and how
// many cards it draws (AcceptDraws). The yes is worth the draw, each
// card at drawValue (the mean of what the bot has seen come off its
// library, the price a card in hand is given), less what an opponent's
// per-draw punisher takes; the hand is worth the sum of its cards'
// cardValue. The bot keeps a hand worth more than the draw, and takes
// the draw when its hand is smaller or worse. A draw its library can't
// cover, or whose punisher life is all it has, is refused as may_draw.go
// refuses it.

// handSwapAnswer scores one answer to a "you may exile your hand and
// draw" prompt: ok is false with the switch off or for any other prompt,
// and the caller answers it as before.
func (p *Policy) handSwapAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.PriceHandSwaps || ch == nil || !ch.AcceptExilesHand || ch.Chooser != st.me || st.seat == nil {
		return 0, "", false
	}
	n := float64(max(ch.AcceptDraws, 0))
	punish, dies := st.drawPunishCost(p.cfg, n)
	kept, decks := p.libraryDraws(st, n)
	if dies || decks {
		if yes {
			return 0.25, "exile hand: the draw would lose the game", true
		}
		return 1, "exile hand: keep it, the draw would lose the game", true
	}
	draw := kept*p.drawValue(st) - punish
	var hand float64
	for i := range st.seat.Hand.Cards {
		hand += st.cardValue(p.cfg, &st.seat.Hand.Cards[i])
	}
	if draw >= hand {
		if yes {
			return 1, fmt.Sprintf("exile hand: %d cards for %d, the draw is worth more", st.seat.Hand.Count, int(n)), true
		}
		return 0.5, "exile hand: decline", true
	}
	if yes {
		return 0.25, "exile hand: decline", true
	}
	return 1, fmt.Sprintf("exile hand: keep %d cards over a draw of %d", st.seat.Hand.Count, int(n)), true
}
