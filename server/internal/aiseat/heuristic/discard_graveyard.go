package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_graveyard.go is #7242's Config.DiscardSeesGraveyard: a
// discard the bot picks (connive, a rummage, Lord Windgrace's +1, Geier
// Reach Sanitarium, the hand-size discard) sees what a card still does
// once it is in the graveyard, and whether it can be cast at all.
//
// #3615's judged24 windows, both priced by mana value alone:
//
//   - Lightning Strike was discarded to connive over Deep Analysis,
//     whose "Flashback—{1}{U}, Pay 3 life" draws two from the graveyard,
//     so discarding it costs almost nothing (judged-50945cb6-1177-s1).
//     The wire now carries a flashback that pays life beside its mana
//     (CardView.FlashbackLife), and a hand card whose flashback the bot
//     can pay keeps 1 − FuelRecast of its keep value as a discard: the
//     share fuelValue gives up on a graveyard card the bot can cast.
//   - At 1 life the bot discarded a Mountain and kept Anguished
//     Unmaking, whose "You lose 3 life" would kill it, then cast it
//     (judged-719f0c8c-1807-s2). The card now declares DamagesController
//     3, and a spell whose declared life loss is at least the bot's life
//     is a dead card: it keeps nothing.
//
// Bloodghast's landfall return (judged-7cfe592e-755-s0) is not read: its
// trigger row says nothing structured about returning from the
// graveyard, and how it should is an owner decision on #7242.

// graveyardDiscardKeep is a nonland hand card's discard keep value `v`
// under DiscardSeesGraveyard.
func (st *state) graveyardDiscardKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardSeesGraveyard || c == nil || isLand(c) {
		return v
	}
	if st.killsItsCaster(c) {
		return 0
	}
	if c.FlashbackCost != "" && st.flashbackPayable(cfg, c) && cfg.FuelRecast > 0 && cfg.FuelRecast < 1 {
		return v * (1 - cfg.FuelRecast)
	}
	return v
}

// killsItsCaster reports that casting hand card c would cost the bot
// all its life: the life loss its purpose declares for its controller
// on resolution (DamagesController) is at least the bot's life.
func (st *state) killsItsCaster(c *protocol.CardView) bool {
	if c.Purpose == nil || c.Purpose.DamagesController <= 0 || st.myEval == nil {
		return false
	}
	return c.Purpose.DamagesController >= st.myLife()
}

// flashbackPayable reports that the bot could pay the life part of hand
// card c's flashback once the card is in its graveyard: none, or less
// than its life. With DiscardSeesGraveyard off a flashback that pays
// life is never credited, as before #7242 put it on the wire.
func (st *state) flashbackPayable(cfg Config, c *protocol.CardView) bool {
	if c.FlashbackLife <= 0 {
		return true
	}
	return cfg.DiscardSeesGraveyard && st.myEval != nil && c.FlashbackLife < st.myLife()
}
