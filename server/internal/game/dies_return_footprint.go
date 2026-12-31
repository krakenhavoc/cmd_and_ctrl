package game

import "github.com/google/uuid"

// dies_return_footprint.go — the footprint of undying's, persist's and
// oildying's return (#8284, ADR 0018's thirty-sixth amendment). Without
// one, every batch a dies-return joined asked for an order: a sweeper
// over Young Wolf and Blood Artist asked "The game can't yet compare
// Young Wolf's trigger with the others".
//
// The body (resolveDiesReturn, undying_persist.go) reads two things:
// the departed permanent's last-known counters (CR 603.4's second
// check, which reads the same frozen record as the first, so nothing in
// the batch can change it), and whether its card is still the graveyard
// object it became (CR 400.7e). It writes one thing: that card leaves
// its owner's graveyard and enters the battlefield under its owner's
// control with one counter. So what another item can see is the card
// itself (another return of the same card, an exile from the graveyard,
// a graveyard count), its owner's graveyard, and the entry, which is
// read as a flicker's return is (returningCardRestInertLocked,
// delayed_footprint_return.go): a card that brings a static, a
// replacement beyond its own "enters tapped" or "enters with counters",
// text left to the table, or a legend rule choice leaves the item
// undescribed, and the batch asks as before. Its own "When this enters"
// triggers are read as part of the return where they can be
// (dies_return_entry_footprint.go, #8297); any other triggered ability
// leaves the item undescribed too.
//
// Two instances on one card (a printed undying and Mikaeus's grant,
// undying and persist on Murderous Redcap) both read and write that card,
// so the check still asks for them: only the first returns it.

// addReturnSourceFromGraveyardStepLocked adds a
// FootprintReturnSourceFromGraveyard step.
//
// Caller must hold g.mu.
func (g *Game) addReturnSourceFromGraveyardStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.Counter == "" {
		return g.addReturnThisCardFromGraveyardLocked(a, t)
	}
	ref := t.SourceObject
	if ref.ID == uuid.Nil || ref.ID != t.SourceCardID || t.Trigger == nil || t.Trigger.Object == nil || s.Counter == "" {
		return false
	}
	// The body looks for its card as it resolves, wherever it is.
	a.reads[ref.ID] = true
	departed, ok := g.lastKnownPermanentLocked(t.Trigger.Object.Ref())
	if !ok {
		return false
	}
	if departed.Counters[s.Counter] > 0 {
		// The intervening "if" fails, and always will: the item does
		// nothing.
		return true
	}
	z := g.findCardZoneLocked(ref.ID)
	if z == nil || z.Kind != ZoneGraveyard || g.cardObjectEpochLocked(ref.ID) != ref.Epoch {
		// A different object, or gone: the item does nothing. Another
		// item that moves the card ties with this one through the read.
		return true
	}
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.IsToken() || !c.IsPermanent() {
		return false
	}
	// A creature its own -1/-1 counter kills at once (CR 704.5f) dies
	// again, and its death is an event the step does not describe.
	if s.Counter == CounterMinusOne && c.IsCreature() && c.Toughness <= 1 {
		return false
	}
	return g.diesReturnStepLocked(a, t, c, s.Counter)
}

// addReturnThisCardFromGraveyardLocked is a FootprintReturnSourceFromGraveyard
// step with no counter: a row that watches from its card's graveyard and
// returns that card to the battlefield (Bloodghast's landfall, "you may
// return this card from your graveyard to the battlefield", #10346). The
// card is the item's source object, the graveyard card the row triggered
// from. If it has since left that graveyard it is a new object (CR 400.7)
// and the item does nothing; another item that moves it ties with this one
// through the read. Otherwise it enters under its owner with no counter,
// read as a dies-return's entry is.
//
// Caller must hold g.mu.
func (g *Game) addReturnThisCardFromGraveyardLocked(a *triggerAccess, t *StackItem) bool {
	ref := t.SourceObject
	if ref.ID == uuid.Nil || ref.ID != t.SourceCardID || t.Trigger == nil {
		return false
	}
	a.reads[ref.ID] = true
	z := g.findCardZoneLocked(ref.ID)
	if z == nil || z.Kind != ZoneGraveyard || g.cardObjectEpochLocked(ref.ID) != ref.Epoch {
		return true
	}
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.IsToken() || !c.IsPermanent() {
		return false
	}
	return g.diesReturnStepLocked(a, t, c, "")
}
