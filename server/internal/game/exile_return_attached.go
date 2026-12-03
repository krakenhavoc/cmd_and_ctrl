package game

import "github.com/google/uuid"

// ReturnFromExileAttachedForEffect returns an Aura card from exile to the
// battlefield attached to `host`: "then return Meandered Towershell to the
// battlefield under its owner's control attached to that creature"
// (Meandered Towershell, a Mystery Booster 2 playtest card; S82 #5465).
// It is the exile return with the host fixed by the effect, the exile twin
// of the graveyard return's fixed host (#5677): CR 303.4f does not ask what
// it enchants, and a host it can't legally enchant leaves it in exile
// (CR 303.4i, aura_host.go). `controller` uuid.Nil is "under its owner's
// control". Returns the entering permanent's NEW ID, uuid.Nil when nothing
// entered or the entry paused, and ErrCardNotFound when the card is not in
// exile any more.
//
// Caller must hold g.mu.
func (g *Game) ReturnFromExileAttachedForEffect(cardID, controller uuid.UUID, host TargetRef) (uuid.UUID, error) {
	return g.returnFromExileEntryLocked(cardID, controller, false, nil, FaceDownNone, nil, host, entryThen{})
}
