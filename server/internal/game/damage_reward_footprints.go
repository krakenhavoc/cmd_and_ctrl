package game

import "github.com/google/uuid"

// damage_reward_footprints.go — steps of "whenever ~ deals combat damage to
// a player" abilities that give their controller something for the hit
// (#8848): a token sized by the damage, the top card of that player's
// library face down, a card exiled from a graveyard and a reward for what
// it was, or a creature card out of that player's graveyard.

const (
	// FootprintTokenSizedByDamage: a FootprintCreateToken of one X/X token,
	// X the triggering damage (Quartzwood Crasher). The token fields are the
	// template's. X is the event's amount, settled before the batch exists,
	// so the token's power is known as its entry is read.
	FootprintTokenSizedByDamage FootprintKind = "token_sized_by_damage"

	// FootprintManifestThatPlayersTop: the item's controller manifests the
	// top card of the library of the player the triggering event names: the
	// one dealt damage (Orochi Soul-Reaver), or the one whose upkeep it is
	// (Thieving Amalgam). FootprintManifest with that player's library
	// touched, and the 2/2 still entering under the item's controller, who
	// may look at it, so the step counts as one that reveals.
	FootprintManifestThatPlayersTop FootprintKind = "manifest_that_players_top"

	// FootprintExileGraveyardCardByType: exile the target card from a
	// graveyard, then the reward for what it was: Options holds the step for
	// a creature card, the one for a land card, and the one for a card that
	// is neither (Misfortune Teller). A card in a graveyard keeps its types,
	// so they are read now; an item that moves the card first ties on it.
	// With one option the target is a creature card and Options[0] is its
	// reward, a token that gets a +1/+1 counter when the card's mana value
	// is at least CounterAtManaValue (Summoner's Sending, #8461). The mana
	// value is read now too.
	FootprintExileGraveyardCardByType FootprintKind = "exile_graveyard_card_by_type"

	// FootprintMayPutGraveyardTargetUnderYou: the item's controller may put
	// the target creature card from a graveyard onto the battlefield under
	// their control (Ink-Eyes, Servant of Oni). Described only for a card
	// that brings nothing another item can feel
	// (addMayPutGraveyardTargetLocked).
	FootprintMayPutGraveyardTargetUnderYou FootprintKind = "may_put_graveyard_target_under_you"
)

// FootprintTargetsAGraveyardCard reports this file's kinds that act on the
// item's chosen target, which need a declared target clause.
func FootprintTargetsAGraveyardCard(k FootprintKind) bool {
	return k == FootprintExileGraveyardCardByType || k == FootprintMayPutGraveyardTargetUnderYou
}

// addDamageRewardStepLocked adds one of this file's steps.
//
// Caller must hold g.mu.
func (g *Game) addDamageRewardStepLocked(a *triggerAccess, t *StackItem, s FootprintStep, targets []uuid.UUID) bool {
	you := t.Controller
	switch s.Kind {
	case FootprintTokenSizedByDamage:
		if t.Trigger == nil || t.Trigger.Event.Kind != EventDealDamage || t.Trigger.Event.Amount <= 0 {
			return false
		}
		a.ownReads = true
		s.Kind, s.N = FootprintCreateToken, 1
		s.TokenPower, s.TokenPowerKnown = t.Trigger.Event.Amount, true
		g.addTokenDeathOnEntryLocked(a)
		return g.addFootprintStepLocked(a, t, s, targets)
	case FootprintManifestThatPlayersTop:
		return g.addManifestThatPlayersTopLocked(a, t)
	case FootprintExileGraveyardCardByType:
		return g.addExileGraveyardCardByTypeLocked(a, t, s, targets)
	case FootprintMayPutGraveyardTargetUnderYou:
		return g.addMayPutGraveyardTargetLocked(a, you, targets)
	}
	return false
}

// addTokenDeathOnEntryLocked says that a creature token may die as it enters
// (CR 704.5f), while a static on the board could lower its toughness: a
// watcher of creatures dying then sees the step.
//
// Caller must hold g.mu.
func (g *Game) addTokenDeathOnEntryLocked(a *triggerAccess) {
	if _, may := g.enteringToughnessStaticLocked(); may {
		a.emit(EventLTB)
	}
}

// addManifestThatPlayersTopLocked adds a FootprintManifestThatPlayersTop
// step. It refuses a board with a static that could give the 2/2 a toughness
// of 0 as it enters: the card would then turn up in a graveyard, a death
// the step does not describe.
//
// Caller must hold g.mu.
func (g *Game) addManifestThatPlayersTopLocked(a *triggerAccess, t *StackItem) bool {
	if t.Trigger == nil {
		return false
	}
	var who uuid.UUID
	switch t.Trigger.Event.Kind {
	case EventDealDamage:
		who = t.Trigger.Event.Target
	case EventBeginUpkeep:
		who = t.Trigger.Event.Actor
	}
	p := g.playerByIDLocked(who)
	if p == nil || p.Eliminated {
		return false
	}
	if _, may := g.enteringToughnessStaticLocked(); may {
		return false
	}
	a.ownReads = true
	a.cards[p.ID] = true
	a.beyondDraw[p.ID] = true
	a.entries = append(a.entries, footprintEntry{controller: t.Controller, nonland: true, typeLine: "Creature", power: 2, powerKnown: true, untapped: true})
	a.emit(EventETB, EventZoneMove)
	return true
}

// graveyardTargetLocked is the item's one target, a nontoken card in a
// graveyard now. A commander is refused: its owner may move it to the
// command zone instead (CR 903.9), a choice the steps don't describe.
//
// Caller must hold g.mu.
func (g *Game) graveyardTargetLocked(targets []uuid.UUID) (Card, bool) {
	if len(targets) != 1 {
		return Card{}, false
	}
	z := g.findCardZoneLocked(targets[0])
	c, ok := g.LookupCardForEffect(targets[0])
	if !ok || z == nil || z.Kind != ZoneGraveyard || c.IsToken() || c.CommanderForEffect() {
		return Card{}, false
	}
	return c, true
}

// addExileGraveyardCardByTypeLocked adds a FootprintExileGraveyardCardByType
// step. Its owner's cards are touched, as FootprintReturnFromGraveyard's
// are: a draw leaves a graveyard alone, and a mill, surveil or scry of that
// player ties. A static that sizes creatures by what is in a graveyard can
// kill one as the card leaves it, so while one may be in play the step
// counts as taking creatures off the battlefield, and as able to shrink one.
//
// Caller must hold g.mu.
func (g *Game) addExileGraveyardCardByTypeLocked(a *triggerAccess, t *StackItem, s FootprintStep, targets []uuid.UUID) bool {
	c, ok := g.graveyardTargetLocked(targets)
	if !ok || len(s.Options) != 3 && (len(s.Options) != 1 || !c.IsCreature()) {
		return false
	}
	a.writes[c.InstanceID] = true
	a.cards[c.Owner] = true
	a.emit(EventZoneMove)
	if st := g.layerStaticsLocked(); st.ptTaxOpen {
		a.shrinks, a.shrinkCard = true, st.ptOpenCard
		a.emit(EventLTB)
	}
	var rewards []FootprintStep
	if c.IsCreature() {
		r := s.Options[0]
		if s.CounterAtManaValue > 0 && c.ManaValue() >= s.CounterAtManaValue {
			r.TokenPlusOneCounters++
		}
		rewards = append(rewards, r)
		g.addTokenDeathOnEntryLocked(a)
	}
	if len(s.Options) == 3 && c.IsLand() {
		rewards = append(rewards, s.Options[1])
	}
	if len(s.Options) == 3 && len(rewards) == 0 {
		rewards = append(rewards, s.Options[2])
	}
	for _, r := range rewards {
		if !g.addFootprintStepLocked(a, t, r, nil) {
			return false
		}
	}
	return true
}

// addMayPutGraveyardTargetLocked adds a FootprintMayPutGraveyardTargetUnderYou
// step for player you. The card must be one a flicker's return could bring
// back unseen (returningCardInertLocked: no trigger, static, replacement or
// other rules-bearing slot beyond its own plain entry, nothing left to the
// table), and not legendary: that legend rule check reads the owner's side.
// It also refuses a board with any static that sets power or toughness. One
// could kill the creature as it enters, or read the graveyard it left.
//
// Whether to do it is decided as the item resolves, so the item is optional.
//
// Caller must hold g.mu.
func (g *Game) addMayPutGraveyardTargetLocked(a *triggerAccess, you uuid.UUID, targets []uuid.UUID) bool {
	c, ok := g.graveyardTargetLocked(targets)
	if !ok || !c.IsCreature() || c.IsLegendary() || g.layerStaticsLocked().pt {
		return false
	}
	counters, ok := g.returningCardInertLocked(c)
	if !ok {
		return false
	}
	if counters || c.IsPlaneswalker() {
		a.countersOn[c.InstanceID] = true
		a.emit(EventCounterPlaced)
	}
	a.optional = true
	a.writes[c.InstanceID] = true
	a.cards[c.Owner] = true
	a.entries = append(a.entries, footprintEntry{controller: you, nonland: footprintTemplateNonland(c)})
	a.emit(EventETB, EventZoneMove)
	return true
}

// removalMayShrinkLocked reports whether a static on the board could lower a
// creature's toughness when permanent c is destroyed: one that counts
// permanents. One that reads only creatures doesn't see another permanent go,
// and one that only grows with the graveyards can't shrink from it. The card
// is the one the static is on.
//
// Caller must hold g.mu.
func (g *Game) removalMayShrinkLocked(c Card) (card string, may bool) {
	st := g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool { return s.GrowsWithGraveyards || s.GraveyardCDA })
	return st.ptOpenCard, st.ptTaxOpen || st.ptOpen && c.IsCreature()
}

// shrinkConflictLocked is accessesConflictLocked's question for an item that
// can lower a creature's toughness by what it removes (triggerAccess.shrinks):
// whether b could raise it back, or save the creature. With b first the
// creature may never reach 0 toughness or lethal damage; with b second it is
// already in the graveyard (CR 704.5f, CR 704.5g).
//
// What the static counts isn't known here, so anything b does to the board or
// to a graveyard counts, and a life total, a hand or a library only when a
// static declares that it reads one. Another delayed exile only takes
// permanents away, which raises nothing when every static that counts them
// declares that it grows with them (GrowsWithPermanents, #9122).
//
// Caller must hold g.mu.
func (g *Game) shrinkConflictLocked(a, b *triggerAccess) triggerOrderWhy {
	if !a.shrinks {
		return triggerOrderWhy{}
	}
	st := g.layerStaticsLocked()
	leaving := !b.exileOnly || !g.exileNeverRaisesLocked()
	raises := len(b.entries) > 0 || b.emits[EventETB] || leaving && b.emits[EventLTB] || b.emits[EventControlChanged] || b.graveyardFeed ||
		len(b.countersOn) > 0 || b.grantsTypes || st.life && len(b.life) > 0 || st.cards && (len(b.cards) > 0 || len(b.draws) > 0)
	for id := range b.writes {
		raises = raises || leaving && findBattlefieldCard(g, id) != nil
	}
	for p := range b.cards {
		raises = raises || b.beyondDraw[p]
	}
	if raises {
		return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: a.shrinkCard}
	}
	return triggerOrderWhy{}
}
