package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opp_library_top.go is #3615 judged38's Config.OpponentTopWorst: an
// ordered placement on top of an OPPONENT's library (Portent's "look at
// the top three cards of target player's library, then put them back in
// any order") leaves its weakest card on top, where it is that player's
// next draw.
//
// choicePutInLibrary priced only the card left on top of the bot's own
// library, so every order of an opponent's three cards tied at zero and
// the first answer, "leave the order alone", won. In judged38's seed
// 1381609 the bot's Portent at heuristic1 left Flaming Tyrannosaurus on
// top over a Mountain the seat did not need.
//
// With the switch, the card an answer leaves on top of an opponent's
// library is charged a tenth of what it is worth to that player, the
// same weight the bot's own top card is credited with. Its worth is
// cardValue, with a land read against that player's own lands rather
// than the bot's mana: a land is worth a draw to a seat short of
// LandsWanted lands and little after that.

// opponentTopCost is what leaving c on top of its owner's library is
// worth to that opponent, 0 for the bot's own card or a card the bot
// does not see.
func (st *state) opponentTopCost(cfg Config, c *protocol.CardView) float64 {
	if c == nil || c.Owner == "" || c.Owner == st.me || c.Name == "" {
		return 0
	}
	if isLand(c) {
		if st.landsControlledBy(c.Owner) < cfg.LandsWanted {
			return st.w.ManaSource * 1.5
		}
		return st.w.ManaSource * 0.3
	}
	return st.cardValue(cfg, c)
}

// landsControlledBy counts the lands seat controls on the battlefield.
func (st *state) landsControlledBy(seat string) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == seat && isLand(c) {
			n++
		}
	}
	return n
}
