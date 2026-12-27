package game

import "github.com/google/uuid"

// power_comparison_footprint.go — what the trigger-order check makes of
// Pelt Collector's intervening "if" (#8754): "if that creature's power is
// greater than this creature's" (FootprintCondSubjectOutpowersSource).
//
// THE READ. The "if" is checked as the trigger fires and again as the
// item resolves (CR 603.4). It reads two powers through the layers: the
// creature the triggering event names, as it is now or as it last existed
// (CR 608.2h), and the item's source. So the item reads both objects and
// their characteristics, and nothing else on the board.
//
// WHAT CAN'T CHANGE IT. Another item that puts the same number of +1/+1
// counters on both of them adds the same amount to each power, so the
// comparison comes out the same whether it resolves first or second
// (addsSameToBothLocked): Cathars' Crusade's counter on each creature its
// controller controls, when both are on the battlefield. A replacement that
// changes how many counters are put is refused, since it could treat the
// two differently. Any other change to either object, a permanent entering
// or leaving (it could bring or take a static), or a change to the rules,
// can change the comparison, and the batch asks.

// FootprintCondSubjectOutpowersSource: the power of the creature the
// triggering event names is greater than the item's source's (Pelt
// Collector, #8754). See power_comparison_footprint.go.
const FootprintCondSubjectOutpowersSource FootprintCond = "subject_outpowers_source"

// addPowerComparisonLocked adds the read of a
// FootprintCondSubjectOutpowersSource condition. An item with no
// triggering object is refused.
//
// Caller must hold g.mu.
func (g *Game) addPowerComparisonLocked(a *triggerAccess, t *StackItem) bool {
	if t.Trigger == nil || t.Trigger.Event.CardID == uuid.Nil {
		return false
	}
	subject := t.Trigger.Event.CardID
	a.reads[subject] = true
	a.reads[t.SourceCardID] = true
	a.charReads = true
	a.powerCompared = [2]uuid.UUID{subject, t.SourceCardID}
	return true
}

// addsSameToBothLocked reports an item that puts the same number of
// +1/+1 counters on both ids and does nothing else: every step a counter
// on each creature its controller controls, both of them written and on
// the battlefield, and no replacement that changes how many are put.
//
// Caller must hold g.mu.
func (g *Game) addsSameToBothLocked(a *triggerAccess, x, y uuid.UUID) bool {
	if !a.writes[x] || !a.writes[y] || !plusCounterOnlyAccess(a) {
		return false
	}
	for _, s := range a.steps {
		if s.Kind != FootprintCounterOnEachCreature || s.Attacking {
			return false
		}
	}
	for _, id := range []uuid.UUID{x, y} {
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
			return false
		}
	}
	return !g.counterPlacementReplacedLocked()
}

// powerComparisonSeesLocked reports whether a can change the comparison
// b's FootprintCondSubjectOutpowersSource reads.
//
// Caller must hold g.mu.
func (g *Game) powerComparisonSeesLocked(a, b *triggerAccess) bool {
	subject, source := b.powerCompared[0], b.powerCompared[1]
	if subject == uuid.Nil {
		return false
	}
	if a.rules || a.pumpRules || a.emits[EventETB] || a.emits[EventZoneMove] || a.emits[EventLTB] || a.emits[EventAttach] || a.emits[EventUnattach] {
		return true
	}
	if !a.writes[subject] && !a.writes[source] && !a.pumped[subject] && !a.pumped[source] {
		return false
	}
	return !g.addsSameToBothLocked(a, subject, source)
}

// comparisonCommutesOnLocked reports a tie on id the order can't show
// (#8754): one of the two items compares powers, id is one of the two it
// compares, the other adds the same to both (addsSameToBothLocked), and
// the comparing item's other steps only put +1/+1 counters, which commute
// with the other's as plusCountersCommuteOn says.
//
// Caller must hold g.mu.
func (g *Game) comparisonCommutesOnLocked(a, b *triggerAccess, id uuid.UUID) bool {
	for _, p := range [2][2]*triggerAccess{{a, b}, {b, a}} {
		cmp, other := p[0], p[1]
		subject, source := cmp.powerCompared[0], cmp.powerCompared[1]
		if subject == uuid.Nil || (id != subject && id != source) || cmp.rules {
			continue
		}
		if !g.addsSameToBothLocked(other, subject, source) {
			continue
		}
		only := len(cmp.steps) > 0
		for _, s := range cmp.steps {
			isCmp := s.Kind == FootprintCondition && s.Cond == FootprintCondSubjectOutpowersSource
			isCounter := plusCounterSteps[s.Kind] && s.Counter == CounterPlusOne && s.N > 0
			if !isCmp && !isCounter {
				only = false
			}
		}
		if only {
			return true
		}
	}
	return false
}
