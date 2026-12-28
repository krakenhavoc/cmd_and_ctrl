package game

import "github.com/google/uuid"

// graveyard_set_footprints_8743.go — the dies triggers of #8743 that read a
// whole graveyard or bring other cards out of one: World Shaper, Skyfisher
// Spider, Luminous Broodmoth. (Reveillark's targets are
// FootprintReturnFromGraveyard's.) Each names the cards it acts on, so it
// ties with an item that moves one of them, and diesMoveConflictLocked ties
// it with one that could add to the graveyard it reads.

const (
	// FootprintReturnLandsFromGraveyardTapped: every land card in the item's
	// controller's graveyard returns to the battlefield tapped (World
	// Shaper).
	FootprintReturnLandsFromGraveyardTapped FootprintKind = "return_lands_from_graveyard_tapped"

	// FootprintGainPerGraveyardCreatureExileSource: the item's controller
	// gains 1 life for each creature card in their graveyard, then the
	// item's source is exiled if it is in a graveyard (Skyfisher Spider's
	// "you may", once taken).
	FootprintGainPerGraveyardCreatureExileSource FootprintKind = "gain_per_graveyard_creature_exile_source"

	// FootprintReturnDeadCard: the card whose death triggered the item, if
	// it is in a graveyard, returns to the battlefield under its owner's
	// control with a Counter counter (Luminous Broodmoth). A dies-return
	// (diesReturnStepLocked) of another creature than the source.
	FootprintReturnDeadCard FootprintKind = "return_dead_card"
)

// addReturnLandsFromGraveyardTappedLocked adds a
// FootprintReturnLandsFromGraveyardTapped step. Each land is read as
// addReturnFromGraveyardStepLocked reads a card, and refused when it brings
// a trigger, a static or a choice (Ancient Tomb is fine, Watery Grave is
// not). Two legendary lands of one name are refused: one of them goes back
// (CR 704.5j), which the step doesn't say.
//
// Caller must hold g.mu.
func (g *Game) addReturnLandsFromGraveyardTappedLocked(a *triggerAccess, t *StackItem) bool {
	p := g.playerByIDLocked(t.Controller)
	if p == nil || p.Graveyard == nil {
		return false
	}
	a.readsGraveyardSet(p.ID)
	legends := map[string]bool{}
	for _, c := range p.Graveyard.Cards {
		if !c.IsLand() || c.IsToken() {
			continue
		}
		if len(c.SplitSiblings) > 0 || typeLineHas(c.TypeLine, "legendary") && legends[c.Name] || g.grantsTriggersToEntriesLocked() {
			return false
		}
		legends[c.Name] = true
		counters, ok := g.returningCardInertLocked(c)
		if !ok || !g.addReturningCreatureDeathLocked(a, c, "") {
			return false
		}
		g.addGraveyardLeaveLocked(a, c)
		if counters {
			a.countersOn[c.InstanceID] = true
			a.emit(EventCounterPlaced)
		} else {
			// Its own "enters tapped" is spent on this entry, as for
			// triggerAccess.returned.
			if a.diesMoves.returned == nil {
				a.diesMoves.returned = map[uuid.UUID]bool{}
			}
			a.diesMoves.returned[c.InstanceID] = true
		}
		a.entries = append(a.entries, footprintEntry{controller: c.Owner, nonland: footprintTemplateNonland(c)})
		a.emit(EventETB)
	}
	return true
}

// addGainPerGraveyardCreatureLocked adds a
// FootprintGainPerGraveyardCreatureExileSource step. The gain is the number
// of creature cards there now: an item that moves one of them, or could add
// one, ties with this one. A commander is refused: its owner may put it into
// the command zone instead (CR 903.9).
//
// Caller must hold g.mu.
func (g *Game) addGainPerGraveyardCreatureLocked(a *triggerAccess, t *StackItem) bool {
	p := g.playerByIDLocked(t.Controller)
	if p == nil || p.Graveyard == nil {
		return false
	}
	a.readsGraveyardSet(p.ID)
	n := 0
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() {
			a.reads[c.InstanceID] = true
			n++
		}
	}
	if n > 0 {
		a.life[p.ID] |= lifeUp
		if a.gains == nil {
			a.gains = map[uuid.UUID][]int{}
		}
		a.gains[p.ID] = append(a.gains[p.ID], n)
		a.emit(EventChangeLife)
	}
	a.reads[t.SourceCardID] = true
	z := g.findCardZoneLocked(t.SourceCardID)
	if z == nil || z.Kind != ZoneGraveyard {
		return true
	}
	c, here, ok := g.deadCardLocked(t.SourceCardID)
	if !ok || !here {
		return ok
	}
	if c.CommanderForEffect() {
		return false
	}
	g.addGraveyardLeaveLocked(a, c)
	return true
}

// addReturnDeadCardLocked adds a FootprintReturnDeadCard step.
//
// Caller must hold g.mu.
func (g *Game) addReturnDeadCardLocked(a *triggerAccess, t *StackItem, counter string) bool {
	c, here, ok := g.deadEventCardLocked(a, t)
	if !ok || !here {
		return ok
	}
	if counter == "" || !c.IsPermanent() {
		return false
	}
	g.addGraveyardLeaveLocked(a, c)
	return g.diesReturnStepLocked(a, t, c, counter)
}

// readsGraveyardSet marks the item as one that reads which cards are in p's
// graveyard as it resolves.
func (a *triggerAccess) readsGraveyardSet(p uuid.UUID) {
	a.cards[p] = true
	if a.diesMoves.graveyardSets == nil {
		a.diesMoves.graveyardSets = map[uuid.UUID]bool{}
	}
	a.diesMoves.graveyardSets[p] = true
}

// mayAddToGraveyard reports whether an item could put a card into a
// graveyard: a mill, a permanent it takes off the battlefield or changes, or
// a step movesOnlyNamedCards doesn't know. A card it takes out of one is in
// its writes, and ties there with an item that reads that card.
func mayAddToGraveyard(a *triggerAccess) bool {
	if a.rules || a.pumpRules || len(a.pumped) > 0 || a.emits[EventLTB] || a.emits[EventMill] {
		return true
	}
	return graveyardMayChange(a) && !movesOnlyNamedCards(a)
}
