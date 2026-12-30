package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tapped_entries.go is #7631's Config.CountUntappedEntries: a land that
// would enter tapped is mana this turn while a permanent of the bot's
// untaps it at once.
//
// In judged-854d4654-624-s1 the bot had five mana, Amulet of Vigor, and
// Cultivate and Merrow Reejerey in hand. Cultivate's land enters tapped,
// so the turn plan had two mana left for a three-drop and passed. The
// Amulet untaps the land, and both are cast.
//
// The permanent declares it (Purpose.UntapsTappedEntries). With the switch
// on:
//
//   - the turn plan adds one mana for each land a cast puts onto the
//     battlefield tapped (untappedEntryMana), as it already did for a land
//     that enters untapped;
//   - a land drop that enters tapped reads as one that enters untapped
//     (landEntry);
//   - a search for a land that enters tapped prefers one that casts a card
//     in hand now (searchDestEntryValue).
//
// It counts low. A land is one mana however many such permanents there are:
// a second Amulet's trigger finds it untapped unless the bot taps it in
// between. Which land a spell finds is not declared, and some find one type
// only (Nissa's Pilgrimage), so its mana is coloured only when every basic
// the bot shows makes that colour; otherwise it pays generic costs. A
// permanent the same turn plan would cast is not counted, and neither is a
// shockland's entry, which the bot still pays for or not as before.

// untapsEnteringLands reports whether a permanent the bot controls untaps
// at once a land that enters tapped under its control.
func (p *Policy) untapsEnteringLands(st *state) bool {
	if !p.cfg.CountUntappedEntries {
		return false
	}
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		if c.Purpose != nil && c.Purpose.UntapsTappedEntries != "" {
			return true
		}
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.UntapsTappedEntries != "" {
				return true
			}
		}
	}
	return false
}

// untappedEntryMana is the mana this turn of the lands a cast of card with
// purpose ps puts onto the battlefield tapped: one source each. The lands
// that enter untapped are castAddsMana's.
func (p *Policy) untappedEntryMana(st *state, card *protocol.CardView, ps purposeSet) []manaSource {
	if ps.lands <= ps.landsUntapped || !p.untapsEnteringLands(st) {
		return nil
	}
	st.handLands(p.cfg, &ps, card)
	fromHand := max(0, ps.landsFromHand-ps.landsFromHandUntapped)
	searched := max(0, ps.lands-ps.landsUntapped-fromHand)
	var out []manaSource
	if fromHand > 0 {
		if u := p.sharedLandMana(st, func(c *protocol.CardView, inHand bool) bool { return inHand && isLand(c) }); u != 0 {
			for range fromHand {
				out = append(out, manaSource{units: []manaUnit{u}})
			}
		}
	}
	if searched > 0 {
		u := p.sharedLandMana(st, func(c *protocol.CardView, _ bool) bool { return isLand(c) && typeLineWord(c.TypeLine, "basic") })
		if u == 0 {
			u = manaC
		}
		for range searched {
			out = append(out, manaSource{units: []manaUnit{u}})
		}
	}
	return out
}

// sharedLandMana is one mana every land of the bot's that match admits, in
// play or in hand, can make: the colours they share, or generic mana when
// they share none. Zero when there is no such land or one makes no mana.
func (p *Policy) sharedLandMana(st *state, match func(c *protocol.CardView, inHand bool) bool) manaUnit {
	mm := p.manaModel(st)
	shared, seen, dry := manaAnyColor, false, false
	note := func(c *protocol.CardView, inHand bool) {
		if !match(c, inHand) {
			return
		}
		seen = true
		src, ok := manaSourceOf(c, mm)
		if !ok || src.input > 0 || len(src.units) == 0 || src.units[0].class() != 0 {
			dry = true
			return
		}
		shared &= src.units[0]
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			note(c, false)
		}
	}
	hand := st.seatHand()
	for i := range hand {
		note(&hand[i], true)
	}
	switch {
	case !seen || dry:
		return 0
	case shared == 0:
		return manaC
	}
	return shared
}
