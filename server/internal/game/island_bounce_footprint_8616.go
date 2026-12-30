package game

import (
	"strings"

	"github.com/google/uuid"
)

// island_bounce_footprint_8616.go — the trigger-order check's reading of
// Scourge of Fleets' entry (#8616, ADR 0018's amendment for it): "return
// each creature your opponents control with toughness X or less to its
// owner's hand, where X is the number of Islands you control". Salinae's
// token copy of Scourge folds the row into Salinae's own item
// (addTokenCopyLocked), so the copy beside Arixmethes' slumber counter can
// be read instead of asking.

// FootprintBounceOpponentsCreaturesByIslands: X is the number of Islands
// the item's controller controls as it resolves, and each creature an
// opponent of theirs controls with toughness X or less returns to its
// owner's hand, in one event (Scourge of Fleets). It reads neither its
// source nor its targets, so a token copy's row can be folded into the
// item that makes the token.
const FootprintBounceOpponentsCreaturesByIslands FootprintKind = "bounce_opponents_creatures_by_islands"

// islandBounceKind reports this file's step kind. It shows nothing hidden
// (permanents are public, and a returned card goes to a hand from the
// battlefield) and leaves nothing to a player as it resolves, so
// footprintReveals and footprintDecides count it as neither.
func islandBounceKind(k FootprintKind) bool {
	return k == FootprintBounceOpponentsCreaturesByIslands
}

// addIslandBounceLocked adds a FootprintBounceOpponentsCreaturesByIslands
// step.
//
//   - The Islands are read: each Island the controller controls, and each
//     permanent of theirs whose own counter-gated type static could make
//     it one (ownTypeStatics). An item that writes one of those ties on
//     it. What else could change the count is
//     islandBounceConflictLocked's.
//   - Each creature an opponent controls is read (its toughness, through
//     the layers), and so is each permanent of theirs with a counter-gated
//     type static, which could become a creature. Each creature the count
//     reaches is written: a nontoken card
//     moves to its owner's hand, and a token ceases to exist (CR 111.7).
//   - It refuses while a static on the board could give or take a card
//     type or a subtype from other permanents (boardTypeChangesLocked), a
//     permanent has a type static of its own that isn't gated by its own
//     counter (it may read the board), or a static could
//     change text (the row's "Island" is read through text changes, CR
//     612), and while a creature's toughness isn't known. It refuses an
//     opponent's commander the count reaches: its owner may put it into
//     the command zone instead (CR 903.9b), a choice the step doesn't
//     describe.
//
// Caller must hold g.mu.
func (g *Game) addIslandBounceLocked(a *triggerAccess, t *StackItem) bool {
	if g.Battlefield == nil || g.boardTypeChangesLocked().any() || g.boardChangesTextLocked() {
		return false
	}
	if g.TextReaderForEffect(t).TextSubtype("Island") != "Island" {
		// A text change on the source: the row counts another land type,
		// and a token copy folded here has its printed text.
		return false
	}
	you := t.Controller
	x := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != you {
			continue
		}
		if c.IsLand() && c.HasSubtype("Island") {
			x++
			a.reads[c.InstanceID] = true
			continue
		}
		switch has, byCounter := ownTypeStatics(c); {
		case !has:
		case !byCounter:
			return false
		case !c.hasOwnTypeCounter() || strings.Contains(c.TypeLine, "Island"):
			// With its counter or without, it could be an Island.
			a.reads[c.InstanceID] = true
		}
	}
	bounced := false
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == you {
			continue
		}
		if has, byCounter := ownTypeStatics(c); has {
			if !byCounter {
				return false
			}
			// Its own static could make it a creature, or stop it being
			// one, as the batch changes its counters (an opponent's
			// slumbering Arixmethes).
			a.reads[c.InstanceID] = true
		}
		if !c.IsCreature() {
			continue
		}
		if !g.IsOpponent(you, c.Controller) {
			continue
		}
		a.reads[c.InstanceID] = true
		if !c.ToughnessIsKnown() {
			return false
		}
		if c.CurrentToughness() > x {
			continue
		}
		if c.CommanderForEffect() {
			return false
		}
		bounced = true
		a.writes[c.InstanceID] = true
		if !c.IsToken() {
			a.cards[c.Owner] = true
			a.handMoves[c.Owner] |= lifeUp
		}
		if card, may := g.removalMayShrinkLocked(*c); may {
			a.shrinks, a.shrinkCard = true, card
		}
	}
	a.islandBounce = true
	a.charReads = true
	if bounced {
		a.emit(EventZoneMove, EventLTB, EventUnattach)
	}
	return true
}

// ownTypeStatics reports whether a permanent has a static in layer 4 or a
// copy effect (has), and whether each is one that applies to it alone while
// a counter is on it (byCounter: StaticAbility.WhileOwnCounter, a
// slumbering Arixmethes). boardTypeChangesLocked has refused every other
// type static but one that applies to its own source, and such a one may
// read the board, which the step doesn't describe; one that reads its own
// counter changes only when an item writes the permanent, an object tie.
func ownTypeStatics(c *Card) (has, byCounter bool) {
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return false, false
	}
	byCounter = true
	for _, st := range d.Static {
		if st.Layer != Layer4Type && st.Layer != Layer1Copy {
			continue
		}
		has = true
		if st.Layer != Layer4Type || !st.SelfOnly || st.WhileOwnCounter == "" || st.WhileOwnCounterAtLeast > 1 {
			byCounter = false
		}
	}
	return has, has && byCounter
}

// hasOwnTypeCounter reports a permanent whose WhileOwnCounter type statics
// all apply now. Applying, such a static sets its types, and one on a
// permanent that is no Island now and wasn't printed one makes no Island
// with its counter or without it (Arixmethes' sets its subtypes to none).
func (c *Card) hasOwnTypeCounter() bool {
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return false
	}
	for _, st := range d.Static {
		if st.WhileOwnCounter != "" && c.Counters[st.WhileOwnCounter] <= 0 {
			return false
		}
	}
	return true
}

// boardChangesTextLocked reports a static on the battlefield or an emblem
// in layer 3, which could change the word a row reads ("Island").
//
// Caller must hold g.mu.
func (g *Game) boardChangesTextLocked() bool {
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
				if st.Layer == Layer3Text {
					return true
				}
			}
		}
	}
	return false
}

// islandBounceConflictLocked is accessesConflictLocked's question for a
// FootprintBounceOpponentsCreaturesByIslands step of b's: whether a,
// resolving first, can change the count of b's controller's Islands or
// which creatures b's controller's opponents control. The objects b reads
// are object ties already; this is the rest.
//
//   - a gives a permanent a type, or changes who controls one.
//   - a puts a permanent onto the battlefield under b's controller that
//     could be an Island, or one under an opponent of theirs that could be
//     a creature. An entry the footprint doesn't place is anyone's.
//   - a writes a land b's controller controls that is no Island now, by
//     more than its counters: a counter changes no subtype but through
//     the land's own static, which ownTypeStatics reads.
//   - a can take a player out of the game: their permanents leave with
//     them, and what they owned comes back (CR 800.4a).
//
// Caller must hold g.mu.
func (g *Game) islandBounceConflictLocked(a, b *triggerAccess, eliminable map[uuid.UUID]bool) triggerOrderWhy {
	if !b.islandBounce {
		return triggerOrderWhy{}
	}
	changed := triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: "your Islands and your opponents' creatures"}
	if a.grantsTypes || a.emits[EventControlChanged] || a.rules {
		return changed
	}
	if a.emits[EventETB] && len(a.entries) == 0 {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
	}
	cardTypes := g.boardTypeChangesLocked().cardTypes
	for _, e := range g.entriesWithAddersLocked(a) {
		if e.controller == b.controller && e.mayHaveSubtype([]string{"Island"}, g.boardTypeChangesLocked().any()) ||
			e.controller != b.controller && g.IsOpponent(b.controller, e.controller) && e.mayBeCreature(cardTypes) {
			return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: g.whyCardNameLocked(b.source), event: EventETB}
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if !a.writes[c.InstanceID] || c.Controller != b.controller || !c.IsLand() || c.HasSubtype("Island") {
				continue
			}
			if !a.countersOn[c.InstanceID] || !countersOnlySteps(a.steps) {
				return changed
			}
		}
	}
	for _, p := range sortedIDs(eliminable) {
		if g.accessCanEliminateLocked(a, p) {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
		}
	}
	return triggerOrderWhy{}
}

// countersOnlySteps reports a footprint whose every step only puts counters
// on, or takes them from, its source.
func countersOnlySteps(steps []FootprintStep) bool {
	for _, s := range steps {
		switch s.Kind {
		case FootprintRemoveCounterFromSource, FootprintCounterOnSource:
		default:
			return false
		}
	}
	return len(steps) > 0
}
