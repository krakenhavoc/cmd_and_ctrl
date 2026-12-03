package game

// poison_tolerance.go — "Poison Tolerance +N" (Unknown Event, S82 gap7
// f053, #6479): "It takes N additional poison counters for you to lose the
// game to poison." The comprehensive rules have no such keyword, so the
// card's reminder text is the rule: each permanent a player controls that
// has it raises the poison-counter total at which they lose (CR 704.5c) by
// its N, and several add together.

// CatalogPoisonTolerance is the catalog hook the effects package wires at
// init, as CatalogHandSize: the N a card's printed Poison Tolerance gives.
// Nil, or a zero return, means the card has none.
var CatalogPoisonTolerance func(key string) int

// poisonToleranceLocked is the extra poison counters p may carry before the
// CR 704.5c loss: the sum of every Poison Tolerance on a permanent p
// controls. A permanent that has lost its abilities gives nothing (the
// empty ability key, CR 613.1f). Caller must hold g.mu.
func (g *Game) poisonToleranceLocked(p *Player) int {
	if CatalogPoisonTolerance == nil || g.Battlefield == nil || p == nil {
		return 0
	}
	total := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != p.ID {
			continue
		}
		if key := catalogAbilityKeyOf(c); key != "" {
			total += CatalogPoisonTolerance(key)
		}
	}
	return total
}

// PoisonToleranceForEffect is the poison-counter total at which p loses to
// poison right now: ten plus every Poison Tolerance they control.
func (g *Game) PoisonToleranceForEffect(p *Player) int {
	return PoisonLethal + g.poisonToleranceLocked(p)
}
