package game

// sacrifice_any_footprint.go — what the trigger-order check makes of
// Asmoranomardicadaistinaculdacar's Kitchen's chaos ability (#8746): "you
// may sacrifice any number of artifacts or creatures. Draw that many cards
// and lose that much life." (FootprintSacrificeAnyDrawAndLose).
//
// THE PICK. The player picks the permanents as the item resolves, from
// the artifacts and creatures they control then (CR 608.2d, CR 701.21a),
// and none is a legal pick. So the item is read as an optional one its
// controller decides (optionalOrderShows): another item that shows that
// player a hidden card, or that itself decides something, can change the
// pick. Every candidate is written, as any may be sacrificed, and the set
// is read: a creature or an artifact another item puts onto the
// battlefield under that player can join it.
//
// THE DRAW AND THE LOSS. Their size is the number sacrificed, at most the
// candidates the board holds now. The step declares that many, an upper
// bound, so the elimination rules (a library that runs out, a life total
// that reaches 0) read the worst case.

// FootprintSacrificeAnyDrawAndLose: the item's controller may sacrifice
// any number of the artifacts and creatures they control, then draws that
// many cards and loses that much life (Asmoranomardicadaistinaculdacar's
// Kitchen, #8746). See sacrifice_any_footprint.go.
const FootprintSacrificeAnyDrawAndLose FootprintKind = "sacrifice_any_draw_lose"

// addSacrificeAnyDrawAndLoseLocked adds a FootprintSacrificeAnyDrawAndLose
// step. A controller who has left the game is refused.
//
// Caller must hold g.mu.
func (g *Game) addSacrificeAnyDrawAndLoseLocked(a *triggerAccess, t *StackItem) bool {
	you := t.Controller
	if p := g.playerByIDLocked(you); p == nil || p.Eliminated || g.Battlefield == nil {
		return false
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != you || (!c.IsCreature() && !c.IsArtifact()) {
			continue
		}
		n++
		a.reads[c.InstanceID] = true
		a.writes[c.InstanceID] = true
		if !c.IsToken() {
			a.cards[c.Owner] = true
		}
	}
	// Whether each is an artifact or a creature is read through the
	// layers, and so is the set.
	a.traitReads = true
	a.artifactCreatureSetReads = true
	// The pick is the controller's, none a legal answer: an optional item.
	a.optional = true
	a.cards[you] = true
	a.draws[you] += n
	a.life[you] |= lifeDown
	a.lifeLoss[you] += n
	a.emit(EventCardsChosen, EventSacrifice, EventZoneMove, EventLTB, EventUnattach, EventDrawCard, EventChangeLife)
	return true
}
