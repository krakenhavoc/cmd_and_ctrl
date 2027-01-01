package game

// payload_exiled_footprint_9881.go — #9881 (judged125's audit): Valakut
// Exploration's end step, "put them into their owner's graveyard, then
// this enchantment deals that much damage to each opponent", was a
// closure, and its Build freezes the cards exiled with it on the item's
// Payload, which the check refused outright. It now declares one step.

// FootprintPayloadExiledToGraveyardDamageEachOpponent: each card the
// item's Payload names that is still in exile as it resolves goes to its
// owner's graveyard, then the item's source deals that many damage to
// each opponent (Valakut Exploration, #9881). The Payload was frozen as
// the trigger was put on the stack, so it is a constant of the item. The
// count is read from where those cards are: every one is read, so an item
// that moves one of them ties with this one. See
// addPayloadExiledToGraveyardLocked.
const FootprintPayloadExiledToGraveyardDamageEachOpponent FootprintKind = "payload_exiled_to_graveyard_damage_each_opponent"

// readsItemPayload reports a footprint with a step that reads the item's
// Payload cards, so a Payload on the item is described, not refused.
func readsItemPayload(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.Kind == FootprintPayloadExiledToGraveyardDamageEachOpponent {
			return true
		}
	}
	return false
}

// addPayloadExiledToGraveyardLocked adds the step: the Payload's cards are
// read, the ones still in exile written and moved to their owners'
// graveyards (a card put into a graveyard from anywhere but the
// battlefield, as a mill's is), and then each opponent takes that many
// damage from the source. A Payload naming anything but cards is refused.
// With no card left in exile, it does nothing.
func (g *Game) addPayloadExiledToGraveyardLocked(a *triggerAccess, t *StackItem) bool {
	if len(t.Payload) == 0 {
		return false
	}
	n := 0
	for _, ref := range t.Payload {
		if ref.Kind != TargetCard {
			return false
		}
		a.reads[ref.ID] = true
		z := g.findCardZoneLocked(ref.ID)
		if z == nil || z.Kind != ZoneExile {
			continue
		}
		c, ok := g.LookupCardForEffect(ref.ID)
		if !ok {
			return false
		}
		a.writes[ref.ID] = true
		a.cards[c.Owner] = true
		n++
	}
	if n == 0 {
		return true
	}
	a.graveyardFeed = true
	a.emit(EventZoneMove)
	return g.addFootprintStepLocked(a, t, FootprintStep{Kind: FootprintDamageEachOpponent, N: n}, nil)
}
