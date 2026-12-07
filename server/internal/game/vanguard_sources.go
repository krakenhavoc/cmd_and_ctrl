package game

// vanguard_sources.go — the face-up vanguard and conspiracy cards in the
// command zone as a second source of three rule gates beside the
// battlefield (S82 #6479, seam S7-20, ADR 0232).
//
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone. The card's static abilities affect
//	       the game, its triggered abilities may trigger, and its
//	       activated abilities may be activated.
//
// The gates are the extra land play (EffectiveLandDropsLocked), "as though
// it had flash" (castTimingViewLocked) and a triggered mana ability
// (manaTriggerFiringsLocked). Each walked only the battlefield, so a
// vanguard that said "you may play an additional land on each of your
// turns" granted nothing. Only a vanguard or a conspiracy is walked: an
// emblem's own rules reach these gates through their own routes, which a
// second walk would double.

// commandZoneRuleSourcesLocked returns the face-up vanguard and
// conspiracy cards of every seat, in seat order, as pointers into
// p.Emblems.Cards, valid under the lock the caller holds.
//
// Caller must hold g.mu (read or write).
func (g *Game) commandZoneRuleSourcesLocked() []*Card {
	var out []*Card
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			if c := &p.Emblems.Cards[i]; IsVanguard(*c) || IsConspiracy(*c) {
				out = append(out, c)
			}
		}
	}
	return out
}
