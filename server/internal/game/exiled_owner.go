package game

import "github.com/google/uuid"

// exiled_owner.go — a card in exile that changes owners (S82 OLD b886).

// SetExiledCardOwnerForEffect makes `owner` the owner of the card `cardID` in
// exile: Bronze Tablet's "that player owns this card and you own the other
// exiled card". It reports false for a card that is not in exile, a nil owner
// and a player who is not in the game; nothing changes then. The card stays
// where it is, so a later return to hand, graveyard or battlefield is its new
// owner's (CR 108.3). Its control follows, as nothing controls a card in exile.
//
// Caller must hold g.mu.
func (g *Game) SetExiledCardOwnerForEffect(cardID, owner uuid.UUID) bool {
	if g.Exile == nil || owner == uuid.Nil || g.playerByIDLocked(owner) == nil {
		return false
	}
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].InstanceID == cardID {
			g.Exile.Cards[i].Owner = owner
			g.Exile.Cards[i].Controller = owner
			return true
		}
	}
	return false
}
