package game

import (
	"slices"

	"github.com/google/uuid"
)

// scry_cast.go — scrycast (S9-13, #6479): "Scrycast {0} (If you see this
// card while scrying, you may reveal it and cast it by paying {0}.)"
// (Biting Remark).
//
// The shape is search_cast.go's (#6216) over the scry prompt instead of
// the search prompt. Every scry happens while a spell or ability resolves
// (CR 701.22a, held open by the scry prompt until the player answers), so
// "while scrying" is exactly: `player` has an open scry prompt over their
// own library (FromPlayer is the chooser; a fateseal is not a scry), and
// "if you see this card" is: the card is one of that prompt's cards. CR
// 608.2g lets the player cast it during that resolution, because the card's
// text says so:
//
//   - The card's text opens its owner's library (cardOpensZoneLocked) and
//     waives its type's timing (castTimingOpenLocked) for as long as the
//     scry is open, and at no other time; scryCastOpenLocked answers both.
//   - The cost is the scrycast cost only, an alternative cost (CR 118.9)
//     under AltCostKeyScrycast. castWhileScryingLocked names it whatever
//     the client sent, and the card's AlternativeCost entry is available
//     only in this window (ScrycastOpen), so a scrycast card cast from
//     anywhere else costs its mana cost. Casting it reveals it: it is on
//     the stack.
//   - The scry goes on with the cast card taken off the prompt, and the
//     player then places the rest.
//
// Plain data on the catalog row (CardDef.ScrycastCost); no new state and
// no new hook. On the wire a scry prompt carries `scry_castable` (chooser
// only), and the cast is a cast_spell naming the prompt as `scry_cast`.

// AltCostKeyScrycast is the alternative cost a scrycast card is cast for
// while its owner scries. On-disk value.
const AltCostKeyScrycast = "scrycast"

// scrycastCost is `c`'s catalog scrycast cost, or "".
func scrycastCost(c *Card) string {
	if d := catalogDef(catalogKeyOf(c)); d != nil {
		return d.ScrycastCost
	}
	return ""
}

// openScryLocked is the scry prompt `player` is answering over their own
// library right now, or nil. Only the head of the queue counts. Caller
// must hold g.mu.
func (g *Game) openScryLocked(player uuid.UUID) *PendingChoice {
	if !g.resolutionOpen || len(g.PendingChoices) == 0 {
		return nil
	}
	c := g.PendingChoices[0]
	if c == nil || c.Kind != PendingChoiceScry || c.Chooser != player {
		return nil
	}
	if c.FromPlayer != uuid.Nil && c.FromPlayer != player {
		return nil
	}
	return c
}

// ScryCastableLocked lists the cards `player` may cast right now because
// they are scrying and see them, in the prompt's order (top first). Nil
// when no scry is open. Caller must hold g.mu.
func (g *Game) ScryCastableLocked(player uuid.UUID) []uuid.UUID {
	c := g.openScryLocked(player)
	if c == nil {
		return nil
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	var out []uuid.UUID
	for _, id := range c.ScryCards {
		for i := range p.Library.Cards {
			if card := &p.Library.Cards[i]; card.InstanceID == id && scrycastCost(card) != "" {
				out = append(out, id)
			}
		}
	}
	return out
}

// scryCastOpenLocked reports whether `player` may cast `card` from their
// library because they are scrying and see it. Caller must hold g.mu.
func (g *Game) scryCastOpenLocked(player uuid.UUID, card Card) bool {
	return card.Owner == player && slices.Contains(g.ScryCastableLocked(player), card.InstanceID)
}

// ScrycastOpen is the scrycast AlternativeCost's SpellCondition: `spell`,
// still in the zone it is cast from, is a card `controller` sees in their
// open scry. A scrycast card's entry is written
//
//	game.AlternativeCost{Key: game.AltCostKeyScrycast, ManaCost: "{0}",
//		SpellCondition: game.ScrycastOpen}
//
// Caller must hold g.mu.
func ScrycastOpen(g *Game, controller uuid.UUID, spell *Card) bool {
	return spell != nil && g.scryCastOpenLocked(controller, *spell)
}

// CastWhileScrying casts `cardID` from `player`'s library during the open
// scry prompt `choiceID` for its scrycast cost (CR 608.2g). Refused with
// nothing paid when the prompt is not that player's open scry or the card
// is not one they see with scrycast. Caller must NOT hold g.mu.
func (g *Game) CastWhileScrying(player, choiceID, cardID uuid.UUID, params CastSpellParams) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	c := g.openScryLocked(player)
	if c == nil || c.ID != choiceID {
		return ErrPendingChoiceNotFound
	}
	return g.castWhileScryingLocked(player, cardID, params)
}

// castWhileScryingLocked is the cast and the prompt's update. Caller must
// hold g.mu.
func (g *Game) castWhileScryingLocked(player, cardID uuid.UUID, params CastSpellParams) error {
	if !slices.Contains(g.ScryCastableLocked(player), cardID) {
		return ErrCastZoneNotAllowed
	}
	params.FromZone = string(ZoneLibrary)
	params.AlternativeCost = AltCostKeyScrycast
	params.ForceCast = false
	params.PaperPayment = nil
	params.Strict = true
	params.AutoTap = true
	if err := g.castSpellLocked(player, cardID, params); err != nil {
		return err
	}
	g.settleScryCastLocked(player, cardID)
	return nil
}

// scryCastChoiceForCardLocked reports whether a CastSpell of `cardID` by
// `player` is a cast while scrying, so CastSpell routes it here however it
// arrives. Caller must hold g.mu.
func (g *Game) scryCastChoiceForCardLocked(player, cardID uuid.UUID) bool {
	return slices.Contains(g.ScryCastableLocked(player), cardID)
}

// settleScryCastLocked takes the cast card off the open scry prompt: it is
// on the stack now. The queue entry is replaced, not written through,
// since an undo entry may share it. Caller must hold g.mu.
func (g *Game) settleScryCastLocked(player, cast uuid.UUID) {
	if len(g.PendingChoices) == 0 {
		return
	}
	c := g.PendingChoices[0]
	if c == nil || c.Kind != PendingChoiceScry || c.Chooser != player || !slices.Contains(c.ScryCards, cast) {
		return
	}
	next := *c
	next.ScryCards = slices.DeleteFunc(slices.Clone(c.ScryCards), func(id uuid.UUID) bool { return id == cast })
	next.Count = len(next.ScryCards)
	queue := slices.Clone(g.PendingChoices)
	queue[0] = &next
	g.PendingChoices = queue
}
