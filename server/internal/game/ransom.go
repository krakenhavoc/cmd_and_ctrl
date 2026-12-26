package game

import (
	"github.com/google/uuid"
)

// ransom.go — S9-12: "Ransom that card. (Exile it. Its owner may pay {3}
// at any time to return it to their hand.)" (Frogkin Kidnapper).
//
// The ransom is data on the exiled card (Card.Ransom, the cost), cleared
// by every move (zone.go), so it names the card only as it sits in that
// exile (CR 400.7). Its owner pays through the `special_action` verb with
// kind "ransom" and the card's ID as card_id, any time they have
// priority, on any turn, with anything on the stack. Paying is not casting
// or activating, so split second does not stop it, and the mana is spent
// in the zero spend context, as for every special action. Paid, the card
// goes from exile to its owner's hand. pay_to_cancel.go is the same shape
// for a waiting delayed trigger.

// SpecialActionRansom pays a ransomed card's ransom and returns it from
// exile to its owner's hand. Its card_id is the exiled card.
const SpecialActionRansom SpecialActionKind = "ransom"

// RansomExiledCardForEffect marks `cardID`, a card in exile, as ransomed
// for `cost` ("{3}"). A card no longer in exile (a response moved it) is
// left alone. Caller must hold g.mu in write mode.
func (g *Game) RansomExiledCardForEffect(cardID uuid.UUID, cost string) {
	if g.Exile == nil {
		return
	}
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].InstanceID == cardID {
			g.Exile.Cards[i].Ransom = cost
			return
		}
	}
}

// RansomOffer is one ransom a player may pay now: the exiled card, its
// name and the cost.
type RansomOffer struct {
	CardID uuid.UUID
	Name   string
	Cost   string
}

// RansomOffersLocked lists the ransomed cards in exile that `player`
// owns, in exile order. Nil when there are none. Caller must hold g.mu.
func (g *Game) RansomOffersLocked(player uuid.UUID) []RansomOffer {
	if g.Exile == nil {
		return nil
	}
	var out []RansomOffer
	for _, c := range g.Exile.Cards {
		if c.Ransom != "" && c.Owner == player {
			out = append(out, RansomOffer{CardID: c.InstanceID, Name: c.Name, Cost: c.Ransom})
		}
	}
	return out
}

// RansomCostForEffect is the parsed ransom of `cardID` for its owner
// `player`, for the enumerator's affordability check. False when there is
// no such ransom. Caller must hold g.mu.
func (g *Game) RansomCostForEffect(player, cardID uuid.UUID) (ParsedCost, bool) {
	c := g.ransomedCardLocked(player, cardID)
	if c == nil {
		return ParsedCost{}, false
	}
	cost, err := ParseCost(c.Ransom)
	if err != nil {
		return ParsedCost{}, false
	}
	return cost, true
}

func (g *Game) ransomedCardLocked(player, cardID uuid.UUID) *Card {
	if g.Exile == nil {
		return nil
	}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.InstanceID == cardID && c.Ransom != "" && c.Owner == player {
			return c
		}
	}
	return nil
}

// performRansomLocked is the ransom special action: `p` pays the ransom
// on their exiled card `cardID`, and the card goes to their hand.
// Priority is the dispatcher's check (requirePriorityHolder). Caller must
// hold g.mu.
func (g *Game) performRansomLocked(p *Player, cardID uuid.UUID, params SpecialActionParams) error {
	if params.SacrificeID != uuid.Nil || params.Door != DoorNone || params.Cost != "" || params.Route != "" || params.XValue != 0 {
		return ErrInvalidParam
	}
	c := g.ransomedCardLocked(p.ID, cardID)
	if c == nil {
		return ErrSpecialActionNotOffered
	}
	name, ransom := c.Name, c.Ransom
	cost, err := ParseCost(ransom)
	if err != nil {
		return ErrInvalidParam
	}
	g.beginEventBatchLocked()
	if _, err := g.payAbilityManaCostLocked(p, cardID, name, cost, ActivateAbilityParams{
		Strict:  params.Strict,
		AutoTap: params.AutoTap,
	}, EffectCostSpend(SpendPurposeUnknown), nil); err != nil {
		return err
	}
	if err := g.putExiledIntoHandLocked(p.ID, cardID, cardID); err != nil {
		return err
	}
	g.EmitEvent(Event{
		Kind:   EventSpecialAction,
		Actor:  p.ID,
		CardID: cardID,
		Label:  "Pay " + ransom + ": return " + name + " to hand (ransom)",
	})
	// CR 117.3c: the player keeps priority, and passes made before the
	// action no longer count.
	g.noteActionTakenLocked(p.ID)
	g.runStateChecksLocked()
	return nil
}
