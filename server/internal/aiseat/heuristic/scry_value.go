package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// scry_value.go prices a card on top of the bot's own library for a
// scry or a surveil (#3615): the card it draws next.
//
// cardValue, which the scry read, discounts a card by the bot's
// UNTAPPED mana: "can't cast it for a while" when its mana value is
// more than one above it, and a land wanted while it is under
// LandsWanted. A scry is mostly cast or triggered in the bot's own main
// phase, after it has tapped its lands, so with one land untapped it
// bottomed Infernal Grasp and Rhystic Study (both under ScryKeep once
// discounted), and it kept every land on top whatever it had out.
//
// The card is drawn next turn, when every source has untapped, so
// drawValue reads the bot's mana sources, tapped or not
// (manaSources). A land is wanted while the sources are short of
// LandsWanted or a card in hand cannot be cast with them and the lands
// in hand (manaShort), and is otherwise worth what a late land is.

// drawValue is cardValue for the card the bot draws next. With
// ScryBySources off it is cardValue, as before. With TopReadsMiracle a
// miracle card is priced at the better of its mana cost and its miracle
// cost (miracle_top.go, #9590).
func (st *state) drawValue(cfg Config, c *protocol.CardView) float64 {
	v := st.drawValueAt(cfg, c)
	if m, ok := st.miracleDrawValue(cfg, c); ok && m > v {
		return m
	}
	return v
}

// drawValueAt is drawValue at the card's own mana cost.
func (st *state) drawValueAt(cfg Config, c *protocol.CardView) float64 {
	if !cfg.ScryBySources || c == nil {
		return st.cardValue(cfg, c)
	}
	sources := st.manaSources()
	c = st.xByMana(cfg, c, sources) // #9420 (x_by_mana.go)
	if cfg.DrawFitsMana {
		// #7331: a land, a rock or a card far out of reach (draw_fit.go).
		if v, ok := st.drawFit(cfg, c, sources); ok {
			return v
		}
	}
	if isLand(c) {
		if st.handShortOfMana(sources) {
			return st.w.ManaSource * 1.5
		}
		return st.landWantedValue(cfg, sources)
	}
	saved := st.myMana
	st.myMana = sources
	v := st.cardValue(cfg, c)
	st.myMana = saved
	if cfg.DrawKeepsInstants && isType(c, "instant") && st.manaShort(cfg, c, sources, "") == 0 {
		// #7331: as a pick into hand has it (libraryPickValue): mana value
		// alone put a one-mana answer under an unknown card.
		v = max(v, st.w.Hand)
	}
	return v
}

// handShortOfMana reports whether a nonland card in the bot's hand
// cannot yet be cast with its sources and the lands in its hand. A {C}
// pip is left out (the zero Config): few lands make colourless mana, so
// one is no reason to keep every land the scry shows.
func (st *state) handShortOfMana(sources int) bool {
	hand := st.seatHand()
	for i := range hand {
		if !isLand(&hand[i]) && st.manaShort(Config{}, &hand[i], sources, "") > 0 {
			return true
		}
	}
	return false
}

// landWantedValue is cardValue's price of a land, read by the bot's
// mana sources rather than its untapped mana: wanted early, dead late.
func (st *state) landWantedValue(cfg Config, sources int) float64 {
	if sources < st.landsWanted(cfg) {
		return st.w.ManaSource * 1.5
	}
	return st.w.ManaSource * 0.3
}
