package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// expiring_cast.go is judged81's Config.TakeKeepsExpiringCast (#3615): on
// the bot's own turn, a cast whose grant ends this turn goes before a take
// that would leave it unpayable, when it is worth more than half the take.
//
// A card cast from hand now or next turn is the same card. A card the bot
// may cast only until the end of this turn (impulse exile, Embrace the
// Unknown's "until the end of your next turn" on that next turn, a "this
// turn" grant) is lost when the turn ends. decideGeneral compared the two
// at their prices alone. In judged81's seed 8181100 (round 7, precombat
// main) the otc-quick-draw seat had five mana, Nevinyrral's Disk in hand
// (+1.70) and Commander's Sphere in exile under an end-of-turn grant
// (+1.00). It cast the Disk, and the Sphere left with the turn. The Disk
// was still in hand the next turn.
//
// So with the switch on, on the bot's own turn with the stack empty, when
// the take is no such cast and paying for it leaves the best such cast
// (one above the window's bar) uncastable, the bot makes that cast instead
// if it is worth more than holdRemovalShare of the take: what waiting
// costs the take is a turn, what it costs the grant is the card. #7269's
// castOfferedOnce already covers a grant that closes on the next pass, and
// #8253's queued TurnGrantsSkipHolds the holds; this is the choice between
// two casts.

// grantEndsThisTurn is protocol's ExilePlayView.Until for a grant that
// ends at the end of this turn (game.PermissionUntilEndOfTurn).
const grantEndsThisTurn = "end_of_turn"

// expiringCast reports whether m casts a card under a grant of the bot's
// that ends at the end of this turn and does not close on the next pass.
func (st *state) expiringCast(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	card := st.castCard(decode[castParams](m.Params))
	return card != nil && card.ExilePlay != nil && card.ExilePlay.Player == st.me &&
		!card.ExilePlay.ClosesOnPass && card.ExilePlay.Until == grantEndsThisTurn
}

// takeKeepsExpiring returns the expiring cast to make instead of
// moves[take] (priced takeVal), and its reason; ok is false when the take
// stands.
func (p *Policy) takeKeepsExpiring(st *state, moves []legal.Move, vals []float64, threshold float64, take int, takeVal float64) (int, float64, string, bool) {
	if !p.cfg.TakeKeepsExpiringCast || !st.myTurn || st.stackBusy() || take < 0 || len(vals) != len(moves) || st.expiringCast(moves[take]) {
		return -1, 0, "", false
	}
	cost, ok := p.moveCost(st, moves[take])
	if !ok || cost.total() == 0 {
		return -1, 0, "", false
	}
	base := st.manaAvailable(p.manaModel(st))
	best, bestVal := -1, 0.0
	for i, m := range moves {
		if i == take || !st.expiringCast(m) || vals[i] <= threshold || vals[i] <= holdRemovalShare*takeVal {
			continue
		}
		hc, ok := p.moveCost(st, m)
		if !ok || !costLeavesHeld(base, cost, hc) {
			continue
		}
		if best < 0 || vals[i] > bestVal {
			best, bestVal = i, vals[i]
		}
	}
	if best < 0 {
		return -1, 0, "", false
	}
	return best, bestVal, fmt.Sprintf("cast before its grant ends this turn, over %s (+%.2f)", moves[take].Label, takeVal), true
}
