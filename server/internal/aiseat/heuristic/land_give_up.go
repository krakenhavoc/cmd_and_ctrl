package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// land_give_up.go — which land the bot gives up (Config.LandGiveUpColors).
//
// A land the bot must or may give up was priced by its mana alone:
// Yuma, Proud Protector's "sacrifice a land to draw a card" priced every
// basic, dual and Command Tower at the same surplus-land value, and
// Annihilator's "sacrifice a permanent" every land at the same keep
// value. The first land offered went. In a land audit game (otc
// desert-bloom, seed 250104, seat 1, turn 11) Yuma gave up Rootbound
// Crag, a red source, with four Forests out and {X}{R}{R} in hand.
//
// landGiveUpColors is what the colours a land makes are worth to the
// bot: searchColorFit's reading (the hand's and the commander's pips
// against the sources on the battlefield and in hand) with the land
// counted among the sources, so the last source of a colour the bot
// needs is worth the most to keep and a fifth Forest the least. It is
// added to the land's keep value where the bot names a land to give up.
//
// #7496 (data52): the sacrifice_choice kind, and an edict's choose_cards
// pick, read it too. A "sacrifice a land" or "sacrifice a permanent" an
// effect asks (Custody Battle's upkeep, Fade Away) priced every land
// alike, so in data52's seed 7560102 A, turn 4, the bot gave up
// Brushland, its one green source on the battlefield, with two Plains
// out and Prosperous Innkeeper {G} in hand.

// landGiveUpColors is the colour price of losing land c from the
// battlefield, or with PriceLandWorth (#7612) a mana rock's or a mana
// creature's. Zero with the switch off, for any other card and with
// LandColorNeed off.
func (p *Policy) landGiveUpColors(st *state, c *protocol.CardView) float64 {
	if !p.cfg.LandGiveUpColors || p.cfg.LandColorNeed == 0 || c == nil || !isLand(c) && !(p.cfg.PriceLandWorth && repeatableMana(c) > 0) {
		return 0
	}
	need, have := st.landNeed(p.cfg), st.landSources(p.cfg, c)
	var v float64
	for _, k := range byColour(landMakes(p.cfg, need, c)) {
		if need[k] > 0 {
			v += 1 / float64(max(have[k], 1))
		} else {
			v += landColorUnneeded
		}
	}
	// #7911 (land_give_up_entry.go): and the entry it gives a land in hand.
	return p.cfg.LandColorNeed*v + p.landGiveUpEntryCost(st, c)
}
