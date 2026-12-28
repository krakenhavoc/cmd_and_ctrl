package game

import "github.com/google/uuid"

// dies_reward_footprints_8743.go — what the other dies and
// leaves-the-battlefield triggers of #8743 pay out: cards drawn for what the
// permanent had or was dealt (Bloodtracker, Grothama), and the dead card
// exiled with a counter (Mari, the Killing Quill).

const (
	// FootprintDrawPerSourceCounter: the item's controller draws a card for
	// each Counter counter the source had as it last existed on the
	// battlefield (Bloodtracker; CR 603.10a, 608.2h).
	FootprintDrawPerSourceCounter FootprintKind = "draw_per_source_counter"

	// FootprintDrawDamageDealtToSource: each player still in the game draws
	// cards equal to the damage dealt to the source this turn by sources
	// they controlled (Grothama, All-Devouring).
	FootprintDrawDamageDealtToSource FootprintKind = "draw_damage_dealt_to_source"

	// FootprintExileDeadCardWithCounter: the card whose death triggered the
	// item, if it is in a graveyard, is exiled with N Counter counters on it
	// (Mari, the Killing Quill).
	FootprintExileDeadCardWithCounter FootprintKind = "exile_dead_card_with_counter"
)

// departedSourceLocked is the item's source as it last existed on the
// battlefield. False for an item that doesn't name its object, and for a
// source still on the battlefield, whose counters and damage can change.
//
// Caller must hold g.mu.
func (g *Game) departedSourceLocked(t *StackItem) (PermanentInfo, bool) {
	ref := t.SourceObject
	if ref.ID == uuid.Nil || ref.ID != t.SourceCardID || findBattlefieldCard(g, ref.ID) != nil {
		return PermanentInfo{}, false
	}
	return g.lastKnownPermanentLocked(ref)
}

// addDrawPerSourceCounterLocked adds a FootprintDrawPerSourceCounter step:
// FootprintDraw of a number nothing in the batch can change.
//
// Caller must hold g.mu.
func (g *Game) addDrawPerSourceCounterLocked(a *triggerAccess, t *StackItem, counter string) bool {
	info, ok := g.departedSourceLocked(t)
	if !ok || counter == "" {
		return false
	}
	if n := info.Counters[counter]; n > 0 {
		a.cards[t.Controller] = true
		a.draws[t.Controller] += n
		a.emit(EventDrawCard)
	}
	return true
}

// addDrawDamageDealtToSourceLocked adds a FootprintDrawDamageDealtToSource
// step. The body reads the damage of the object the card most recently was,
// so an item that puts the card back on the battlefield changes the answer:
// the card is read, and ties with whatever moves it.
//
// Caller must hold g.mu.
func (g *Game) addDrawDamageDealtToSourceLocked(a *triggerAccess, t *StackItem) bool {
	if _, ok := g.departedSourceLocked(t); !ok {
		return false
	}
	a.reads[t.SourceCardID] = true
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if n := g.DamageDealtToObjectThisTurnByControlledForEffect(t.SourceCardID, p.ID); n > 0 {
			a.cards[p.ID] = true
			a.draws[p.ID] += n
			a.emit(EventDrawCard)
		}
	}
	return true
}

// addExileDeadCardWithCounterLocked adds a FootprintExileDeadCardWithCounter
// step. The card goes to the end of exile, so a step that takes a counter off
// the first such card there finds the one it would have. A commander is
// refused: its owner may put it into the command zone instead (CR 903.9), a
// choice the step doesn't describe.
//
// Caller must hold g.mu.
func (g *Game) addExileDeadCardWithCounterLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.Counter == "" || s.N <= 0 {
		return false
	}
	c, here, ok := g.deadEventCardLocked(a, t)
	if !ok || !here {
		return ok
	}
	if c.CommanderForEffect() {
		return false
	}
	g.addGraveyardLeaveLocked(a, c)
	a.countersOn[c.InstanceID] = true
	a.emit(EventCounterPlaced)
	return true
}
