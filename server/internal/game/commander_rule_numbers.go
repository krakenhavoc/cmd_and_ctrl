package game

// commander_rule_numbers.go — S82 seam S10-20 (#6479): "If The Zonian Brawler
// is your commander, your minimum deck size is 60 and your starting life total
// is 30." Owner answer Q27 (a) reads it as setting both numbers in place of
// Commander's. Catalog data (ConspiracyPregame.CommanderStartingLife and
// CommanderMinDeckSize), read off the cards that are the player's commanders
// (CR 903.3: the designation stays with the card in every zone), so nothing
// new is reachable from Game and the snapshot gains no field.

// commanderRuleNumbersLocked is the starting life total and the minimum deck
// size p's commanders set, zero for none. With several, the smallest nonzero
// of each wins.
//
// Caller must hold g.mu.
func (g *Game) commanderRuleNumbersLocked(p *Player) (life, minDeck int) {
	if p == nil {
		return 0, 0
	}
	for _, id := range g.OwnedCommandersForEffect(p.ID) {
		c := g.findCardByIDLocked(id)
		if c == nil {
			continue
		}
		d := catalogDef(CatalogKey(*c))
		if d == nil || d.Pregame == nil {
			continue
		}
		if n := d.Pregame.CommanderStartingLife; n > 0 && (life == 0 || n < life) {
			life = n
		}
		if n := d.Pregame.CommanderMinDeckSize; n > 0 && (minDeck == 0 || n < minDeck) {
			minDeck = n
		}
	}
	return life, minDeck
}
