package game

// may_pay_life_footprint_9493.go — "you may pay N life" as a declared step
// (#9493, ADR 0018's amendment for it): the cumulative upkeeps whose cost
// is life (Morinfen, Gallowbraid, Inner Sanctum, Glacial Chasm, Dystopia;
// CR 702.24a).
//
// The item's controller is asked as the item resolves, so it is an
// optional item, as FootprintMayPayMana's is: a card another item shows
// them first can change the answer, and it asks beside one. What the
// payment touches is their life total:
//
//   - It reads it. A player can pay life only with at least that much
//     (CR 119.4), and what they have can change the answer, so another
//     item that moves that total either way ties with it. Two payments of
//     one player, or a payment beside a drain, always ask.
//   - It writes it, down (CR 119.4: paying life is losing it), with the
//     most it can cost, for the elimination rule (CR 704.5a).
//   - The event of a life change, for watchers (payLifeAsCostLocked emits
//     EventChangeLife).
//
// The step refuses a board where the payment could do more than that: a
// player whose life total can't change, who can't lose life or whose life
// loss is locked (CR 119.8), since another item could take that rule away.

// FootprintMayPayLife: the controller may pay N life as the item resolves,
// or N for each counter of kind Counter on the item's source when Counter
// is set (a cumulative upkeep's age counters). The steps after it are what
// the item does either way; it is in neither footprintReveals's nor
// footprintDecides's list, since a payment is a decision.
const FootprintMayPayLife FootprintKind = "may_pay_life"

// addMayPayLifeLocked adds a FootprintMayPayLife step.
//
// Caller must hold g.mu.
func (g *Game) addMayPayLifeLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	if s.N <= 0 || p == nil || p.Eliminated {
		return false
	}
	if g.playerLifeTotalCantChangeLocked(p) || g.playerLifeLossLockedLocked(p) || g.playerCantLoseLifeLocked(p) {
		return false
	}
	amount := s.N
	if s.Counter != "" {
		// The counters there now, and those the item's own steps put
		// first (a cumulative upkeep's age counter).
		src := t.SourceCardID
		a.reads[src] = true
		a.countersOn[src] = true
		n := a.sourceCounters[s.Counter]
		if c, ok := g.LookupCardForEffect(src); ok {
			n += c.Counters[s.Counter]
		}
		amount = s.N * n
	}
	// The item is its controller's to decide.
	a.optional, a.chooser = true, you
	a.lifeReads[you] |= lifeUp | lifeDown
	if amount > 0 {
		a.life[you] |= lifeDown
		a.lifeLoss[you] += amount
		a.emit(EventChangeLife)
	}
	return true
}
