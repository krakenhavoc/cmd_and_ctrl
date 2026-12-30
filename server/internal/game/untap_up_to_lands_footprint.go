package game

// untap_up_to_lands_footprint.go — what the trigger-order check makes of
// "untap up to N lands" (Peregrine Drake, Palinchron, Great Whale, #10049):
// FootprintUntapUpToLands.
//
// THE PICK. The controller chooses, as the item resolves, up to N lands on
// the battlefield: any player's, since the clause says neither "target"
// nor "you control" (effects.UntapUpToLands offers every tapped land at the
// table). Nothing is targeted, so the choice is made then (CR 608.2d), and
// the item is read as one its controller decides (optionalOrderShows): an
// item that shows that player a hidden card first, a draw among them, or
// one that itself decides something, can change the pick. That is the
// batch the audit found (154001 T7, beside Solemn Simulacrum's draw), and
// it still asks, with the decision sentence.
//
// THE LANDS. Every land on the battlefield is read, through the layers,
// and every tapped one is written: any may be untapped. An untapped land
// isn't, since untapping it does nothing (CR 701.26b). The set is read
// too (anyLandSetReads): a land another item puts onto the battlefield,
// under any player, may join it, and one entering tapped is a new pick.
// It emits EventCardsChosen and EventUntapCard.

// FootprintUntapUpToLands: the item's controller untaps up to N lands on
// the battlefield, any player's, chosen as it resolves (Peregrine Drake's
// "untap up to five lands", #10049). See untap_up_to_lands_footprint.go.
const FootprintUntapUpToLands FootprintKind = "untap_up_to_lands"

// addUntapUpToLandsLocked adds a FootprintUntapUpToLands step. A
// controller who has left the game is refused.
//
// Caller must hold g.mu.
func (g *Game) addUntapUpToLandsLocked(a *triggerAccess, t *StackItem) bool {
	if p := g.playerByIDLocked(t.Controller); p == nil || p.Eliminated || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !c.IsLand() {
			continue
		}
		a.reads[c.InstanceID] = true
		if c.Tapped {
			a.writes[c.InstanceID] = true
		}
	}
	a.traitReads = true
	a.anyLandSetReads = true
	// The pick is the controller's, made as it resolves, and none is a
	// legal answer: an optional item that picks.
	a.optional = true
	a.picks = true
	a.emit(EventCardsChosen, EventUntapCard)
	return true
}

// landMayEnterLocked reports whether a may put a land onto the
// battlefield, under any player: an entry it doesn't describe, one whose
// type it doesn't know, or any entry while a static on the board could
// make a permanent a land. That land joins an anyLandSetReads item's set.
//
// Caller must hold g.mu.
func (g *Game) landMayEnterLocked(a *triggerAccess) bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	entries := g.entriesWithAddersLocked(a)
	if len(entries) == 0 {
		return false
	}
	if g.boardTypeChangesLocked().cardTypes {
		return true
	}
	for _, e := range entries {
		if !e.nonland {
			return true
		}
	}
	return false
}
