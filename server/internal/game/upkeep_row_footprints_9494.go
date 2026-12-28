package game

// upkeep_row_footprints_9494.go — the trigger-order check's reading of five
// upkeep triggers that said nothing it could compare, or said too much
// (#9494, ADR 0018's amendment for it): March of the Canonized's devotion,
// Karn, Legacy Reforged's mana, Hag of Scoured Thoughts' exile, Cinder
// Giant's damage and Descent into Avernus' Treasures and damage.

const (
	// FootprintCondDevotion: the item's controller's devotion to some
	// colours (March of the Canonized, CR 700.5): the mana costs of the
	// permanents they control. A narrower FootprintCondBoard: a token with
	// no mana cost changes no devotion.
	FootprintCondDevotion FootprintCond = "devotion"

	// FootprintManaPerArtifact: add mana to the item's controller's pool for
	// each artifact they control as it resolves (Karn, Legacy Reforged). The
	// colour is fixed, so nothing is picked.
	FootprintManaPerArtifact FootprintKind = "mana_per_artifact"

	// FootprintExileOpponentsGraveyards: exile each opponent's graveyard
	// (Hag of Scoured Thoughts).
	FootprintExileOpponentsGraveyards FootprintKind = "exile_opponents_graveyards"

	// FootprintDamageEachOtherCreature: the item's source deals N damage to
	// each other creature its controller controls (Cinder Giant).
	FootprintDamageEachOtherCreature FootprintKind = "damage_each_other_creature"

	// FootprintEachPlayerTokensAndDamagePerCounter: each player creates X of
	// the token the token fields describe, then the item's source deals X
	// damage to each player, X the Counter counters on the source once the
	// item's own earlier steps have put theirs there (Descent into Avernus).
	FootprintEachPlayerTokensAndDamagePerCounter FootprintKind = "each_player_tokens_and_damage_per_counter"
)

// upkeepRowKind reports this file's step kinds. None of them shows a hidden
// card (graveyards, permanents and life totals are public), and none leaves
// anything to a player as it resolves, so footprintReveals and
// footprintDecides count none of them.
func upkeepRowKind(k FootprintKind) bool {
	switch k {
	case FootprintManaPerArtifact, FootprintExileOpponentsGraveyards, FootprintDamageEachOtherCreature,
		FootprintEachPlayerTokensAndDamagePerCounter:
		return true
	}
	return false
}

// addUpkeepRowStepLocked adds one of this file's steps.
//
// Caller must hold g.mu.
func (g *Game) addUpkeepRowStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	switch s.Kind {
	case FootprintManaPerArtifact:
		// The restriction and the "you don't lose this mana" mark are the
		// mana's own, and no described step reads them.
		if g.effectManaOfReplacedLocked(t.Controller, t.SourceCardID, "C") {
			return false
		}
		a.artifactReads = true
		a.manaPools[t.Controller] = true
		a.emit(EventManaAdded)
		return true
	case FootprintExileOpponentsGraveyards:
		return g.addExileOpponentsGraveyardsLocked(a, t)
	case FootprintDamageEachOtherCreature:
		return g.addDamageEachOtherCreatureLocked(a, t, s)
	case FootprintEachPlayerTokensAndDamagePerCounter:
		return g.addEachPlayerTokensAndDamageLocked(a, t, s)
	}
	return false
}

// addExileOpponentsGraveyardsLocked adds a FootprintExileOpponentsGraveyards
// step. Each opponent's cards are touched beyond a draw, and the ones in a
// graveyard now are written, so one whose text could shape the rules from
// there (Anger) makes the item conflict with every other. It refuses while
// an opponent's commander is in a graveyard, or in a library a mill could
// take it from: its owner may put it into the command zone instead (CR
// 903.9), a choice the step doesn't describe. A static that sizes creatures by graveyards can kill one as the
// cards go, as for FootprintExileGraveyardCardByType.
//
// Caller must hold g.mu.
func (g *Game) addExileOpponentsGraveyardsLocked(a *triggerAccess, t *StackItem) bool {
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.ID == t.Controller {
			continue
		}
		a.cards[p.ID] = true
		a.beyondDraw[p.ID] = true
		for _, z := range []*Zone{p.Graveyard, p.Library} {
			if z == nil {
				continue
			}
			for i := range z.Cards {
				if z.Cards[i].CommanderForEffect() {
					return false
				}
				if z == p.Graveyard {
					a.writes[z.Cards[i].InstanceID] = true
				}
			}
		}
	}
	a.emit(EventZoneMove)
	// One that reads only permanents sees no graveyard.
	if st := g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool { return s.GrowsWithPermanents }); st.ptTaxOpen {
		a.shrinks, a.shrinkCard = true, st.ptOpenCard
		a.emit(EventLTB)
	}
	return true
}

// addDamageEachOtherCreatureLocked adds a FootprintDamageEachOtherCreature
// step: FootprintDamageSubject's reading of each creature the item's
// controller controls but its source, and a read of the set, as
// FootprintCounterOnEachCreature's. It refuses what that kind refuses (a
// source with lifelink, infect or wither, a creature with a regeneration
// shield), a creature the damage would take loyalty or defense counters
// from, and one that is a commander and could die (CR 903.9).
//
// Caller must hold g.mu.
func (g *Game) addDamageEachOtherCreatureLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.N <= 0 || g.Battlefield == nil {
		return false
	}
	deathtouch, ok := g.footprintDamagePermanentSourceLocked(a, t.SourceCardID)
	if !ok {
		return false
	}
	lethal := false
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != t.Controller || !c.IsCreature() || c.InstanceID == t.SourceCardID {
			continue
		}
		if c.IsPlaneswalker() || c.IsBattle() || !g.footprintDestroyableLocked(c.InstanceID) {
			return false
		}
		a.reads[c.InstanceID] = true
		a.writes[c.InstanceID] = true
		if !g.footprintDamageMayKillLocked(c.InstanceID, s.N, deathtouch) {
			continue
		}
		if c.CommanderForEffect() {
			return false
		}
		lethal = true
		if !c.IsToken() {
			// A card put into a graveyard from the battlefield and nothing
			// else, so a scry or a draw doesn't see it (buries, #8572).
			a.buries[c.Owner] = true
		}
		if card, may := g.removalMayShrinkLocked(*c); may {
			a.shrinks, a.shrinkCard = true, card
		}
	}
	a.creatureSetReads = true
	a.charReads = true
	a.ownedSetReads = true
	a.boardReads = a.boardReads || g.boardChangesCreatureOrControlLocked()
	a.emit(EventDealDamage)
	if lethal {
		a.emit(EventZoneMove, EventLTB, EventUnattach)
	}
	return true
}

// addEachPlayerTokensAndDamageLocked adds a
// FootprintEachPlayerTokensAndDamagePerCounter step: the token step under
// each player still in the game (the token enters under the player who
// creates it, CR 111.2), and the loss of X life for each. X is known only
// while nothing changes how many counters the item's own earlier step puts
// (counterPlacementReplacedLocked). Another item that puts one on the
// source, or takes one off, ties on it: ownReads keeps two items of the one
// source from being read as interchangeable, since the second's X is bigger.
//
// Caller must hold g.mu.
func (g *Game) addEachPlayerTokensAndDamageLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.Counter == "" || g.counterPlacementReplacedLocked() {
		return false
	}
	a.ownReads = true
	a.reads[t.SourceCardID] = true
	src := findBattlefieldCard(g, t.SourceCardID)
	if src == nil {
		// Gone: the step does nothing, and nothing brings the object back
		// (CR 400.7).
		return true
	}
	x := src.Counters[s.Counter] + a.sourceCounters[s.Counter]
	if x <= 0 {
		return true
	}
	if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
		return false
	}
	token := s
	token.Kind, token.N, token.Counter = FootprintCreateToken, x, ""
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		creator := *t
		creator.Controller = p.ID
		if !g.addFootprintStepLocked(a, &creator, token, nil) {
			return false
		}
		a.life[p.ID] |= lifeDown
		a.lifeLoss[p.ID] += x
	}
	a.emit(EventDealDamage, EventChangeLife)
	return true
}

// readsOwnedSet reports an item that counts, or acts on, a set of permanents
// its controller controls that this file reads: a player who leaves the game
// takes their permanents along and gives back what they controlled (CR
// 800.4a), either of which changes the set.
func (a *triggerAccess) readsOwnedSet() bool {
	return a.devotionReads || a.artifactReads || a.ownedSetReads
}

// upkeepRowConflictLocked is accessesConflictLocked's question for the two
// counts this file reads: whether a can change the devotion or the number of
// artifacts b's controller has as b resolves.
//
// Caller must hold g.mu.
func (g *Game) upkeepRowConflictLocked(a, b *triggerAccess, statics func() layerStatics) bool {
	if b.devotionReads && g.countMayChangeLocked(a, statics, false, func(e footprintEntry) bool {
		return e.controller == b.controller && !e.noManaCost
	}) {
		return true
	}
	return b.artifactReads && g.countMayChangeLocked(a, statics, true, func(e footprintEntry) bool {
		return e.controller == b.controller && (e.typeLine == "" || Card{TypeLine: e.typeLine}.IsArtifact())
	})
}

// countMayChangeLocked reports whether what a does can change a count of
// permanents: boardConditionSees, but past an item that changes no permanent
// already there and puts only tokens onto the battlefield, none of which
// joins the count, on a board where nothing can carry their arrival to a
// permanent that does (staticsMayMoveCountLocked). A card that moves between
// a library, a hand, a graveyard and exile is in no such count either: every
// step that takes a permanent off the battlefield emits EventLTB, and every
// one that puts a card there records it or emits EventETB with none
// recorded. types is whether the count reads card types.
//
// Caller must hold g.mu.
func (g *Game) countMayChangeLocked(a *triggerAccess, statics func() layerStatics, types bool, joins func(footprintEntry) bool) bool {
	if !boardConditionSees(a, statics) {
		return false
	}
	if len(a.pumped) > 0 || a.monarch || a.rules || a.pumpRules {
		return true
	}
	for id := range a.writes {
		// A card in a graveyard is no permanent.
		if z := g.findCardZoneLocked(id); z == nil || z.Kind == ZoneBattlefield {
			return true
		}
	}
	for _, k := range []EventKind{EventLTB, EventCounterPlaced, EventPlayerCounterPlaced, EventControlChanged} {
		if a.emits[k] {
			return true
		}
	}
	if (a.emits[EventETB] || a.emits[EventTokenCreated]) && len(a.entries) == 0 {
		return true
	}
	if (len(a.life) > 0 && statics().anyLife) || (len(a.cards) > 0 && statics().anyCards) {
		return true
	}
	for _, e := range g.entriesWithAddersLocked(a) {
		// The legend rule could put a counted permanent into a graveyard
		// (CR 704.5j).
		if !e.token || e.typeLine == "" || (Card{TypeLine: e.typeLine}).IsLegendary() || joins(e) {
			return true
		}
	}
	return g.staticsMayMoveCountLocked(types)
}

// staticsMayMoveCountLocked reports a static on the board that could carry a
// token's arrival, or a card moved outside the battlefield, to a permanent
// already there: change what it is a copy of, who controls it, its text or
// its abilities, its card types when types is set, or a toughness it dies
// without (CR 704.5f, 704.5g). A God's own "isn't a creature" changes no
// other type. A static that adds a fixed amount to its host, one that no
// arrival lowers, one that never sets a toughness below 1, and an anthem no
// creature on the board needs to live, are read past.
//
// Caller must hold g.mu.
func (g *Game) staticsMayMoveCountLocked(types bool) bool {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	anthems := 0
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for j := range d.Static {
				st := &d.Static[j]
				if st.RemovesAbilities {
					return true
				}
				switch st.Layer {
				case Layer1Copy, Layer2Control, Layer3Text:
					return true
				case Layer4Type:
					if types && !st.SubtypesOnly && !(st.SelfOnly && st.DevotionGateThreshold > 0) {
						return true
					}
				case Layer7PT:
					switch {
					case st.FixedPT, st.GrowsWithPermanents, st.GraveyardCDA:
					case st.Anthem != nil && st.Anthem.Toughness >= 0:
						anthems += st.Anthem.Toughness
					default:
						return true
					}
				}
			}
		}
	}
	return g.creatureNeedsAnthemsLocked(anthems)
}

// creatureNeedsAnthemsLocked reports whether a creature on the battlefield
// could die with n less toughness than it has, or may already (its toughness
// isn't known).
//
// Caller must hold g.mu.
func (g *Game) creatureNeedsAnthemsLocked(n int) bool {
	if n == 0 || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsCreature() && (!c.ToughnessIsKnown() || c.CurrentToughness()-n <= c.DamageMarked) {
			return true
		}
	}
	return false
}
