package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// star_target_order.go carries #9888's Config.StarAllyRemoval to the
// enumerator's expansion cap (data200, #10426).
//
// TargetOrder ranks a permanent by its boardValue whoever controls it
// (#687), and the cap of twelve is spent in that order. At a five-seat
// Star table an ally of convenience's board is often the biggest, so a
// single-target spell was offered only the ally's creatures: seed
// 20031000's Lightning Bolt saw eight of them and none of its two
// enemies' seven, and went at an ally's Thopter. The removal price
// already counts an ally's permanent at starAllyShare; with nothing of
// an enemy's in the list it had nothing to prefer.
//
// starAllyTargetOrder is v, the place card has in the order, times the
// share its controller counts for: StarAllyWeight / StarEnemyWeight for
// an ally of convenience, 1 for the bot itself, an enemy, a racing ally
// and every seat at any other table. Like the rest of the order it adds
// and removes no target; the ally's biggest permanents still reach the
// cap ahead of an enemy's small ones.
func (st *state) starAllyTargetOrder(cfg Config, card *protocol.CardView, v float64) float64 {
	if v <= 0 || card == nil {
		return v
	}
	return v * st.starAllyShare(cfg, card.Controller)
}
