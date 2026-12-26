package game

// discard_footprint.go — the card pool FootprintDamagedPlayerDiscards
// reads (#8346, ADR 0018's forty-second amendment).
//
// A discard (CR 701.9a) moves a card from a hand to its owner's
// graveyard. That is all the step declares. A card can make it more:
// madness exiles it instead and offers a cast (CR 702.35a), a discard
// replacement puts it somewhere else (Obstinate Baloth, Library of
// Leng's text on the card's side), and an ability that works from a
// hidden zone or from the graveyard can trigger on it. Any of those
// would put a new item onto the stack between the batch's items, so the
// order could show.
//
// The check can't see which card the player will pick, and it must not
// tell the other players what their hand holds. So it reads the player's
// whole hidden pool, hand and library together: the step is described
// only when every card there is plain. Whether the prompt appears then
// says nothing about which of those cards is in the hand.

// discardPoolInertLocked reports whether every card in p's hand and
// library is one a discard only moves to the graveyard.
//
// Caller must hold g.mu.
func (g *Game) discardPoolInertLocked(p *Player) bool {
	for _, z := range []*Zone{p.Hand, p.Library} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if !discardInertCard(&z.Cards[i]) {
				return false
			}
		}
	}
	return true
}

// discardInertCard reports whether a discard of c does nothing more than
// put it into its owner's graveyard: the engine runs the card, it has no
// replacement effect, no discard-by-an-opponent rule, no madness, and no
// triggered or static ability that works outside the battlefield.
func discardInertCard(c *Card) bool {
	if UnimplementedOf(c) || c.SuspendGranted || c.ExileCountdown.Active() {
		return false
	}
	for _, k := range c.Keywords {
		if k == "madness" {
			return false
		}
	}
	key := catalogKeyOf(c)
	if triggerZones.declares(key) || staticZones.declares(key) {
		return false
	}
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return true
	}
	return len(d.Replacements) == 0 && d.DiscardByOpponent == "" && d.DiscardByOpponentForHand == "" && d.MadnessLife == 0
}
