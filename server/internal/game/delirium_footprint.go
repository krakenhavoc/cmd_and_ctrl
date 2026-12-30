package game

import "github.com/google/uuid"

// delirium_footprint.go — what the trigger-order check makes of Demolisher
// Spawn's trigger (#8508): "if there are four or more card types among cards
// in your graveyard" (FootprintCondCardTypesInGraveyard), and "other
// attacking creatures get +N/+N until end of turn"
// (FootprintPumpOtherAttackers).
//
// THE CONDITION. A count of card types only grows while cards only join the
// graveyard. So once there are enough, another item can break the condition
// only by taking a card out of that graveyard or changing one that is
// there: graveyardMayShrinkLocked. An item that moves cards is taken to do
// that unless every step it declares is on a short list of steps that only
// add. While the condition does not hold yet, any card that joins can make
// it true, so the item is read like any other graveyard condition
// (graveyardReads).
//
// THE PUMP. The set of attackers is locked in as the item resolves (CR
// 611.2c). Every other attacking creature is read and pumped, whoever
// controls it, and the set itself is read: another item that puts a
// creature onto the battlefield attacking joins it only if it resolves
// first.

const (
	// FootprintCondCardTypesInGraveyard: there are N or more card types
	// among the cards in the item's controller's graveyard (delirium with
	// N 4, #8508).
	FootprintCondCardTypesInGraveyard FootprintCond = "card_types_in_graveyard"

	// FootprintPumpOtherAttackers: each attacking creature but the item's
	// source, whoever controls it, gets a positive pump until end of turn
	// (Demolisher Spawn, #8508). Each of those creatures is read and
	// pumped, and the set is read as the item resolves. Registering the
	// record emits no event.
	FootprintPumpOtherAttackers FootprintKind = "pump_other_attackers"
)

// addCardTypesConditionLocked adds the read of a
// FootprintCondCardTypesInGraveyard condition.
//
// Caller must hold g.mu.
func (g *Game) addCardTypesConditionLocked(a *triggerAccess, you uuid.UUID, n int) bool {
	p := g.playerByIDLocked(you)
	if n <= 0 || p == nil || p.Graveyard == nil {
		return false
	}
	seen := map[string]bool{}
	for i := range p.Graveyard.Cards {
		_, types, _ := ParseTypeLine(p.Graveyard.Cards[i].TypeLine)
		for _, t := range types {
			seen[t] = true
		}
	}
	if len(seen) >= n {
		a.graveyardGrowOnly = true
	} else {
		a.graveyardReads = true
	}
	return true
}

// graveyardOnlyGrows are the steps that move no card out of a graveyard: a
// mill, a surveil and a token's creation, and the steps that move no card
// between public zones at all and so may stand beside them.
var graveyardOnlyGrows = map[FootprintKind]bool{
	FootprintMill: true, FootprintMillEachOpponent: true, FootprintDamagedPlayerMills: true, FootprintTargetPlayerMills: true, FootprintSurveil: true,
	FootprintCreateToken: true, FootprintInvestigate: true, FootprintCreateOneOfTokens: true, FootprintFabricate: true,
	FootprintDraw: true, FootprintDrawEachPlayer: true, FootprintScry: true, FootprintGainLife: true, FootprintLoseLife: true,
	FootprintLoseLifeEachOpponent: true, FootprintDamageEachOpponent: true, FootprintDamageController: true,
	FootprintEnergy: true, FootprintPlayerCounter: true, FootprintMonarch: true, FootprintCounterOnSource: true,
	FootprintCondition: true, FootprintLeaverOpponentsDraw: true, FootprintLeaverOpponentsGainLife: true,
}

// graveyardMayShrinkLocked reports whether a can take a card out of you's
// graveyard, or change one that is in it.
//
// Caller must hold g.mu.
func (g *Game) graveyardMayShrinkLocked(a *triggerAccess, you uuid.UUID) bool {
	if a.rules || a.pumpRules {
		return true
	}
	for id := range a.writes {
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
			return true
		}
	}
	if !a.emits[EventZoneMove] && !a.emits[EventLTB] && !a.emits[EventMill] && !a.emits[EventETB] {
		return false
	}
	if len(a.steps) == 0 {
		return true
	}
	for _, s := range a.steps {
		if !graveyardOnlyGrows[s.Kind] {
			return true
		}
	}
	// A card that joins the graveyard can itself take cards out of it:
	// Kozilek, Butcher of Truth shuffles the graveyard into the library,
	// above the items still waiting.
	return a.graveyardFeed && a.cards[you] && g.hiddenCardReactsFromGraveyardLocked(you)
}

// hiddenCardReactsFromGraveyardLocked reports whether a card in you's
// library or hand could do something as it is put into a graveyard: a
// triggered ability that watches that from there, a static ability that
// works from there, or text the engine doesn't run. The two hidden zones are
// read together, as discardPoolInertLocked reads them, so an answer doesn't
// say which of them holds the card.
//
// Caller must hold g.mu.
func (g *Game) hiddenCardReactsFromGraveyardLocked(you uuid.UUID) bool {
	p := g.playerByIDLocked(you)
	if p == nil {
		return true
	}
	for _, z := range []*Zone{p.Library, p.Hand} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			key := catalogKeyOf(c)
			if UnimplementedOf(c) || staticZones.declares(key) {
				return true
			}
			if !triggerZones.declares(key) {
				continue
			}
			for _, k := range []EventKind{EventZoneMove, EventMill, EventLTB, EventDiscardCard} {
				if declaredZoneRowWatches(*c, ZoneGraveyard, k, batchCounters{}) {
					return true
				}
			}
		}
	}
	return false
}

// addPumpOtherAttackersLocked adds a FootprintPumpOtherAttackers step.
//
// Caller must hold g.mu.
func (g *Game) addPumpOtherAttackersLocked(a *triggerAccess, t *StackItem) bool {
	return g.addAttackerSetPumpLocked(a, t, true)
}

// addAttackerSetReadLocked adds the read of the whole set of attacking
// creatures, whoever controls them, as the item resolves: each attacker is
// read, every player still in the game is read (who leaves takes their
// attackers with them and ends the attacks at them), whether each is a
// creature is read through the layers, and the set is read
// (allAttackersRead), so an item that puts a creature onto the battlefield
// attacking joins it only if it resolves first. With pump, each attacking
// creature but the item's source is pumped too (FootprintPumpOtherAttackers);
// without, the source is read with the rest ("add {R} for each attacking
// creature", FootprintAddMana with PerAttacker, #8729).
//
// Caller must hold g.mu.
func (g *Game) addAttackerSetReadLocked(a *triggerAccess, t *StackItem, pump bool) bool {
	if pump {
		return g.addAttackerSetPumpLocked(a, t, true)
	}
	return g.attackerSetLocked(a, t, false, false)
}

// addAttackerSetPumpLocked is addAttackerSetReadLocked with each attacking
// creature pumped: all but the item's source with others
// (FootprintPumpOtherAttackers), the source too without
// (FootprintPumpEachCreature with Attacking, #8852).
//
// Caller must hold g.mu.
func (g *Game) addAttackerSetPumpLocked(a *triggerAccess, t *StackItem, others bool) bool {
	return g.attackerSetLocked(a, t, true, others)
}

// attackerSetLocked is the shared read of addAttackerSetReadLocked and
// addAttackerSetPumpLocked.
//
// Caller must hold g.mu.
func (g *Game) attackerSetLocked(a *triggerAccess, t *StackItem, pump, others bool) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget == uuid.Nil || (others && c.InstanceID == t.SourceCardID) {
			continue
		}
		a.reads[c.InstanceID] = true
		if pump && c.IsCreature() {
			a.pumped[c.InstanceID] = true
		}
	}
	// Who leaves the game takes attackers with them and ends the attacks
	// at them.
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			a.playerReads[p.ID] = true
		}
	}
	// Whether each is a creature is read through the layers.
	a.traitReads = true
	a.boardReads = a.boardReads || g.boardChangesCreatureOrControlLocked()
	a.allAttackersRead = true
	return true
}

// boardChangesCreatureOrControlLocked reports a static on the board, one
// that applies only to its own source included, that could change whether a
// permanent is a creature or who controls it (which takes an attacker out
// of combat).
//
// Caller must hold g.mu.
func (g *Game) boardChangesCreatureOrControlLocked() bool {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for _, st := range d.Static {
				if st.Layer == Layer1Copy || st.Layer == Layer2Control || (st.Layer == Layer4Type && !st.SubtypesOnly) {
					return true
				}
			}
		}
	}
	return false
}

// attackersMayGrow reports whether a can put a creature onto the
// battlefield attacking, under any player: a token that enters attacking, a
// permanent the footprint doesn't type, or an entry it doesn't record.
func (a *triggerAccess) attackersMayGrow() bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if e.attacking || e.typeLine == "" {
			return true
		}
	}
	return false
}
