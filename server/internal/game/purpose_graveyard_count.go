package game

// purpose_graveyard_count.go — #9163: the graveyard count a permanent's
// own static reads, on the card's purpose.
//
// Grim Flayer gets +2/+2 with four card types among the cards in its
// controller's graveyard (delirium), and a threshold creature its bonus
// with seven cards there. Nothing on the card said so, so a surveil beside
// Grim Flayer kept a land, a creature and a kindred enchantment on top
// with an empty graveyard. The count is projected from the static's own
// GraveyardCount, which the shared constructors set.

// GraveyardCount is StaticAbility.GraveyardCount and
// Purpose.GraveyardCount: the count of the controller's own graveyard a
// static waits for, and what it adds to its source once met.
type GraveyardCount struct {
	// CardTypes is the number of card types among the cards there
	// (delirium: 4).
	CardTypes int
	// Cards is the number of cards there (threshold: 7).
	Cards int
	// Power and Toughness are what the static adds to its own source
	// while the count is met (Grim Flayer's +2/+2); zero for a static
	// that grants something else (a keyword).
	Power, Toughness int
	// Keywords are the keywords the static grants its own source while the
	// count is met, comma-separated (Kessig Dire Swine's "trample",
	// Battlewise Aven's "first strike"); empty for one that grants none.
	Keywords string
}

// IsZero reports whether no count is declared.
func (c GraveyardCount) IsZero() bool { return c.CardTypes == 0 && c.Cards == 0 }

// graveyardCountOf is the first declared count among d's statics, with
// the P/T of every static that declares the same count summed and their
// keywords joined, nil when none declares one.
func graveyardCountOf(d *CardDef) *GraveyardCount {
	var out *GraveyardCount
	for i := range d.Static {
		gc := d.Static[i].GraveyardCount
		if gc.IsZero() {
			continue
		}
		if out == nil {
			c := gc
			out = &c
			continue
		}
		if gc.CardTypes == out.CardTypes && gc.Cards == out.Cards {
			out.Power += gc.Power
			out.Toughness += gc.Toughness
			if gc.Keywords != "" {
				if out.Keywords != "" {
					out.Keywords += ","
				}
				out.Keywords += gc.Keywords
			}
		}
	}
	return out
}
