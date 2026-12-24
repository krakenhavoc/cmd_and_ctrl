package game

import "github.com/google/uuid"

// autotap_held_cost.go — #7677: a held card is weighed at what it would
// cost to cast now, not at what is printed on it.
//
// A payment keeps mana for the cards its player still holds (the held
// cards' judge, autotap_held.go, and the generic recruit's colour hold,
// handNeedsFor). Read at the printed cost, a commander its tax puts out
// of reach still had two lands kept for it, and a card a Goblin
// Electromancer brings into reach was given up.

// heldCostLocked is what casting `c` out of `zone` (`controller`'s hand
// or command zone) would cost now, X as zero: priceCastLocked's total,
// with the commander tax and the board's increases and reductions in it,
// for a cast that announces nothing. ok is false for a cost that cannot
// be read.
//
// The printed cost stands, as before, for a card the pricer refuses, and
// for one that a "next spell you cast" promise reprices: the payment
// being planned may be the spell that spends the promise.
//
// Caller must hold g.mu.
func (g *Game) heldCostLocked(controller uuid.UUID, c *Card, zone ZoneKind) (ParsedCost, bool) {
	printed, err := ParseCost(c.ManaCost)
	if err != nil {
		return ParsedCost{}, false
	}
	p := g.playerByIDLocked(controller)
	if len(g.nextSpellCostModifiersLocked(controller, *c)) == 0 {
		if price, err := g.priceCastLocked(controller, *c, CastSpellParams{FromZone: string(zone)}); err == nil {
			return price.Total, true
		}
	}
	tax, _ := commanderTaxLocked(p, *c, string(zone))
	printed.Generic += tax
	return printed, true
}

// handNeedMemo keeps one player's handNeeds for the length of one payment,
// or of one read-only pass (ManaSourceMemo). The generic recruit asks for
// them on every solve, and pricing a card walks the battlefield.
type handNeedMemo struct {
	g          *Game
	controller uuid.UUID
	needs      []handNeed
}

// handNeeds is handNeedsFor for the payment this wish belongs to, priced
// once: per pass when the wish reads a pass's memo, per payment otherwise.
func (w *autoTapWish) handNeeds(g *Game, controller uuid.UUID) []handNeed {
	if w == nil {
		return handNeedsFor(g, controller)
	}
	if w.needs == nil || w.needs.g != g || w.needs.controller != controller {
		if m := w.sources; m != nil && m.g == g {
			w.needs = m.handNeeds(controller)
		} else {
			w.needs = newHandNeedMemo(g, controller)
		}
	}
	return withoutPaid(w.needs.needs, w.paidCard())
}

// heldCardMemo is handNeedMemo for the held cards' judge, which a payment
// builds up to five times over.
type heldCardMemo struct {
	g          *Game
	controller uuid.UUID
	cards      []heldCard

	// looked, restricted and casts are restrictedWish's answers (#7676):
	// whether the payer controls a source of restricted mana, and each
	// held card's own cast.
	looked, restricted bool
	casts              map[uuid.UUID]*autoTapWish
}

// heldCards is heldCardsFor for the payment this wish belongs to, priced
// once.
func (w *autoTapWish) heldCards(g *Game, controller uuid.UUID) []heldCard {
	if w == nil {
		return heldCardsFor(g, controller, uuid.Nil)
	}
	if w.held == nil || w.held.g != g || w.held.controller != controller {
		w.held = &heldCardMemo{g: g, controller: controller, cards: heldCardsFor(g, controller, w.paidCard())}
	}
	return w.held.cards
}

func newHandNeedMemo(g *Game, controller uuid.UUID) *handNeedMemo {
	return &handNeedMemo{g: g, controller: controller, needs: handNeedsFor(g, controller)}
}

// handNeeds is the pass's one reading of `controller`'s hand, kept by the
// pass memo a cast memo hangs from.
func (m *ManaSourceMemo) handNeeds(controller uuid.UUID) *handNeedMemo {
	if m.parent != nil {
		return m.parent.handNeeds(controller)
	}
	if n, ok := m.needs[controller]; ok {
		return n
	}
	if m.needs == nil {
		m.needs = map[uuid.UUID]*handNeedMemo{}
	}
	n := newHandNeedMemo(m.g, controller)
	m.needs[controller] = n
	return n
}

// withoutPaid is `needs` less the card being paid for (#6704).
func withoutPaid(needs []handNeed, paid uuid.UUID) []handNeed {
	if paid == uuid.Nil {
		return needs
	}
	for i := range needs {
		if needs[i].card == paid {
			out := make([]handNeed, 0, len(needs)-1)
			return append(append(out, needs[:i]...), needs[i+1:]...)
		}
	}
	return needs
}
