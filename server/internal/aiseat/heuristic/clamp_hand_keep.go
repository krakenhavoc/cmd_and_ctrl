package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// clamp_hand_keep.go is #8349: a clamp in hand (an Equipment that lowers
// its host's toughness and draws when the host dies, clampRows) is kept
// for its draws, not only its card.
//
// handKeepValue priced Skullclamp in hand at its permanent value, 2.30,
// with no part of the cards it draws. In judged82's game (seed 8282100,
// round 7, otc-quick-draw, judged-a6d0087b-1341-s2) Frantic Search's
// "discard two cards" threw Mountain and Skullclamp and kept Pollywog
// Prodigy, a 1/3 at 3.25, with Triton Shorestalker, a 1/1, on the bot's
// battlefield: Skullclamp cast and equipped onto it that turn draws two
// cards (CR 704.5f), and it keeps drawing with the next X/1.
//
// With Config.ClampHandKeepsDraws on, a clamp in hand that is not short
// of mana, while the bot controls a creature other than its commander
// that the clamp kills (toughness at most the clamp's drop), is worth its
// keep value plus clampWorth: the cards that kill draws (2 × Hand = 2.40
// for Skullclamp), what a clamp on the battlefield already costs over its
// board value when it is given up (clamp_host.go, #7619). The body the
// kill spends is not charged here: the clamp is a repeatable engine, and
// the equip that makes the kill is priced, body and all, when it is
// offered (clamp_draws.go). With no such creature, the keep value is
// unchanged. Off (the baseline and `heuristic-without:ClampHandKeepsDraws`)
// the clamp in hand is its card.

// clampHandKeep is handKeepValue's clamp term: v, plus the cards a clamp
// in hand draws when the bot has a creature for it to kill now.
func (st *state) clampHandKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.ClampHandKeepsDraws || c == nil || !isEquipment(c) || isCreature(c) {
		return v
	}
	drop, _, ok := clampRows(c)
	if !ok || st.manaShort(cfg, c, st.manaSources(), "") > 0 {
		return v
	}
	for _, o := range st.bfCards() {
		if o.Controller == st.me && isCreature(o) && !o.IsCommander && o.Toughness > 0 && o.Toughness <= drop {
			return v + st.clampWorth(c, nil)
		}
	}
	return v
}
