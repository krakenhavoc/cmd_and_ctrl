package game

import "github.com/google/uuid"

// battle.go is the S27 battle lifecycle (CR 310): the defense
// counters a battle enters with, the protector its controller
// chooses, and the defeated trigger that fires as the last defense
// counter comes off.
//
// The shape mirrors sagas.go and the planeswalker starting-loyalty
// stamp deliberately: all three are printed rules that key off the
// card's TYPE rather than off a catalog entry, so a battle nobody has
// written a Spec for still enters with its printed defense and still
// gets a protector. What the catalog adds is the battle's ABILITIES.
//
// The one thing about battles that has no analogue elsewhere in the
// engine is the protector. Every other permanent is defended by its
// controller; a battle is cast by one player and defended by ANOTHER,
// chosen as it enters (CR 310.9a). That inversion is the whole
// mechanic — "you and others can attack it" on a Siege means everyone
// except the protector — and it is why ProtectorPlayerID cannot be
// derived and has to be stored and chosen.

// PendingChoiceChooseProtector is the "as this battle enters, choose
// an opponent to protect it" prompt (CR 310.9a). Answered with the
// same `{target: {kind: "player", id}}` payload the pick_target
// prompts use, because it is the same question shape — pick one
// player from a server-computed set — and reusing it means the
// client's existing player-highlight flow needs a route rather than a
// component.
//
// Declared here rather than in pending_choice.go's const block for
// the reason PendingChoiceEntryPayLife is: the kind, its queue path
// and its resume path are one mechanism, and keeping them in one file
// is what makes it reviewable.
//
// The chooser is the battle's CONTROLLER — the player who cast it —
// and the options are their opponents. It is not a target: a battle
// entering is not a spell or ability choosing targets (CR 115.1), so
// hexproof-style restrictions are irrelevant and there is nothing to
// re-check at resolution.
const PendingChoiceChooseProtector PendingChoiceKind = "choose_protector"

// CatalogBattleDefense returns the catalog's declared defense for an
// oracle ID, or 0. A FALLBACK only, exactly like
// CatalogStartingLoyalty: the printed value on Card.StartingDefense,
// stamped by the deck importer from Scryfall, always wins. The
// catalog answer exists for cards that never went through deck import
// — tokens, test fixtures, the demo seed.
var CatalogBattleDefense func(oracleID string) int

// stampBattleEntryLocked runs the two things that happen as a battle
// crosses onto the battlefield (CR 310.4, 310.9a): the printed defense
// counters, and the protector choice.
//
// Called from fireETBHookLocked beside the starting-loyalty stamp and
// the Saga's lore counter, and unconditionally for the same reason —
// it is printed rules behaviour keyed on the card's type, so it must
// not sit behind the oracle-ID / nil-catalog guards.
//
// Caller must hold g.mu.
func (g *Game) stampBattleEntryLocked(cardID uuid.UUID, oracleID string) {
	card := findBattlefieldCard(g, cardID)
	if card == nil || !card.IsBattle() {
		return
	}
	controller := card.Controller
	// The already-has-counters guard makes the call idempotent for the
	// entry paths that fire the ETB hook more than once, and stops a
	// battle that entered with counters from some other effect being
	// double-stamped.
	if card.Counters[CounterDefense] <= 0 {
		defense := card.StartingDefense
		if defense <= 0 && CatalogBattleDefense != nil && oracleID != "" {
			defense = CatalogBattleDefense(oracleID)
		}
		if defense > 0 {
			// Through the CR 614 pipeline, like the loyalty stamp:
			// "enters with N defense counters" is a counter placement
			// an effect causes, so a Doubling Season doubles it.
			// #3942, CR 122.6a: put by the battle's controller.
			if err := g.AddCounterByForEffect(controller, cardID, CounterDefense, defense); err != nil {
				g.EmitEvent(Event{Kind: EventEffectError, Source: cardID, ErrorMsg: err.Error()})
			}
		}
		// A battle with nothing printed and nothing in the catalog
		// enters at zero and the CR 704.5v/w SBA takes it, exactly as a
		// planeswalker with no loyalty is taken by 704.5i. Inventing a
		// number here would make battles unbeatable.
	}
	// S9-18: a Control Point ("Any opponent may attack this battle")
	// chooses no protector. CR 310.12 defines no rule for its type, so it
	// is CR 310.9a's battle with no battle type: only its controller can
	// protect it, and by CR 310.9b every opponent may attack it. That is
	// the battle with no protector (defendingPlayerForAttackLocked).
	if IsControlPoint(card) {
		return
	}
	g.queueChooseProtectorLocked(cardID, controller)
}

// BattleSubtypeControlPoint is the Unknown Event battle type "Control
// Point" (Occupation of Kulrath, Occupation of Llanowar): "Any opponent
// may attack this battle. When an opponent defeats this, exile it, then
// put it onto the battlefield under that player's control." The first
// sentence is stampBattleEntryLocked's; the second is each card's own
// trigger, which reads the defeater off EventBattleDefeated.
const BattleSubtypeControlPoint = "Control Point"

// IsControlPoint reports whether c is a Control Point battle. The type
// line's parser splits a subtype at its space, so the two words are
// read as two subtypes.
func IsControlPoint(c *Card) bool {
	return c != nil && c.IsBattle() && hasSubtype(c, "Control") && hasSubtype(c, "Point")
}

// queueChooseProtectorLocked asks the battle's controller which
// opponent protects it (CR 310.9a).
//
// No prompt is queued when there is nobody to choose, and the answer is
// false: the CR 704.5x/y check then puts the battle into its owner's
// graveyard (battleProtectorSBALocked).
//
// A single eligible opponent is still PROMPTED rather than
// auto-assigned. Auto-assignment would be right on the rules and
// wrong on the interface: a prompt that only ever has one answer
// still tells the table who is defending, and the click is the
// cheapest way to make sure they saw it.
//
// Caller must hold g.mu.
func (g *Game) queueChooseProtectorLocked(battleID, controller uuid.UUID) bool {
	var options []uuid.UUID
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !g.IsOpponent(controller, p.ID) {
			continue
		}
		options = append(options, p.ID)
	}
	if len(options) == 0 {
		return false
	}
	name := "Battle"
	if c, ok := g.LookupCardForEffect(battleID); ok && c.Name != "" {
		name = c.Name
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:              PendingChoiceChooseProtector,
		Chooser:           controller,
		Count:             1,
		Source:            battleID,
		Reason:            name + " — choose an opponent to protect it",
		PickTargetPlayers: options,
		PickTargetMin:     1,
		PickTargetMax:     1,
	})
	return true
}

// battleProtectorSBALocked is CR 704.5x and 704.5y (CR 310.11): a battle
// whose protector has left the game, or is a player who can't be its
// protector (the player who has just gained control of a Siege it was
// protecting, CR 310.12a), has a new one chosen by its controller. With
// nobody to choose, the battle goes to its owner's graveyard, and its ID
// is in the returned list for the caller's simultaneous sweep.
//
// A battle whose protector is not in the game waits while creatures are
// attacking it (704.5x); one whose protector can't be its protector does
// not (704.5y). A Control Point has no protector on purpose
// (stampBattleEntryLocked), and a battle at zero defense is leaving.
// `queued` reports that a prompt was opened, which counts as an action
// performed, as the legend rule's does.
//
// Caller must hold g.mu.
func (g *Game) battleProtectorSBALocked() (queued bool, doomed []uuid.UUID) {
	type battle struct{ id, controller uuid.UUID }
	var need []battle
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !c.IsBattle() || c.Counters[CounterDefense] <= 0 || IsControlPoint(c) || g.zoneChangePausedLocked(c.InstanceID) {
			continue
		}
		p := g.playerByIDLocked(c.ProtectorPlayerID)
		switch {
		case p == nil || p.Eliminated:
			if g.beingAttackedLocked(c.InstanceID) {
				continue
			}
		case g.IsOpponent(c.Controller, p.ID):
			continue
		}
		if g.protectorPromptOpenLocked(c.InstanceID, c.Controller) {
			continue
		}
		need = append(need, battle{c.InstanceID, c.Controller})
	}
	for _, b := range need {
		if g.queueChooseProtectorLocked(b.id, b.controller) {
			queued = true
		} else {
			doomed = append(doomed, b.id)
		}
	}
	return queued, doomed
}

// beingAttackedLocked reports whether an announced attacker is attacking
// the permanent. Caller must hold g.mu.
func (g *Game) beingAttackedLocked(target uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		a := &g.Battlefield.Cards[i]
		if a.AttackingTarget == target && g.announcedAttacks[a.InstanceID] {
			return true
		}
	}
	return false
}

// protectorPromptOpenLocked reports whether `controller` already owes the
// protector choice for the battle. Caller must hold g.mu.
func (g *Game) protectorPromptOpenLocked(battleID, controller uuid.UUID) bool {
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Kind == PendingChoiceChooseProtector && ch.Source == battleID && ch.Chooser == controller {
			return true
		}
	}
	return false
}

// ResolveChooseProtector records the controller's answer to a
// PendingChoiceChooseProtector prompt.
//
// Validated against the prompt's own option list rather than
// recomputed: a seat eliminated between the prompt and the answer is
// rejected here, and re-deriving "the controller's opponents" would
// have to agree with the list the client was shown.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveChooseProtector(choiceID, chooserID, protectorID uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx := -1
	for i, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	choice := g.PendingChoices[idx]
	if choice.Kind != PendingChoiceChooseProtector {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	legal := false
	for _, id := range choice.PickTargetPlayers {
		if id == protectorID {
			legal = true
			break
		}
	}
	if !legal {
		return ErrIllegalTarget
	}
	if p := g.playerByIDLocked(protectorID); p == nil || p.Eliminated {
		return ErrIllegalTarget
	}
	battleID := choice.Source
	g.dequeueChoiceLocked(idx)
	if card := findBattlefieldCard(g, battleID); card != nil && card.IsBattle() && card.ProtectorPlayerID != protectorID {
		// CR 506.4: an attacked battle whose protector changes is removed
		// from combat. Its first protector (CR 310.9a) replaces nobody.
		if card.ProtectorPlayerID != uuid.Nil {
			g.removeAttackedFromCombatLocked(battleID)
		}
		card.ProtectorPlayerID = protectorID
	}
	// The battle may already have been destroyed while the prompt sat
	// unanswered — a wrath in response to its own ETB. Dropping the
	// assignment silently is right; the prompt is drained either way
	// so priority can move again.
	g.runStateChecksLocked()
	return nil
}

// announceDefeatedBattlesLocked emits EventBattleDefeated for every battle
// that has lost its last defense counter and has not been announced for it
// (CR 310.12b). The state-based-action pass calls it before it collects
// what CR 704.5v/w puts into a graveyard, so a Siege's defeated trigger is
// waiting when battleAtZeroStaysLocked looks for it.
//
// Caller must hold g.mu.
func (g *Game) announceDefeatedBattlesLocked() {
	var defeated []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsBattle() && c.Counters[CounterDefense] <= 0 && !g.zoneChangePausedLocked(c.InstanceID) &&
			g.lastDefenseCounterJustRemovedLocked(c.InstanceID) {
			defeated = append(defeated, c.InstanceID)
		}
	}
	for _, id := range defeated {
		g.emitBattleDefeatedLocked(id)
	}
}

// lastDefenseCounterJustRemovedLocked reads the log for "the last defense
// counter is removed" (CR 310.12b): the battle at zero defense had one
// taken off, and that removal has not been announced yet. A Siege whose
// defeated trigger was countered is not defeated again, and a battle that
// never had a defense counter (it entered with none) is not defeated at
// all.
//
// Caller must hold g.mu.
func (g *Game) lastDefenseCounterJustRemovedLocked(battleID uuid.UUID) bool {
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := &g.Events[i]
		switch {
		case ev.Kind == EventETB && ev.CardID == battleID, ev.Kind == EventBattleDefeated && ev.CardID == battleID:
			return false
		case ev.Kind == EventCounterPlaced && ev.Target == battleID && ev.Label == CounterDefense && ev.Amount <= 0:
			// Amount is the count after.
			return true
		}
	}
	return false
}

// battleAtZeroStaysLocked is CR 704.5v's exception: a Siege at zero defense
// that is "the source of an ability that has triggered but not yet left the
// stack" stays on the battlefield. A battle of any other type has no such
// exception (704.5w). A trigger still waiting to go on the stack, or on a
// player's answer, has not left it either.
//
// Caller must hold g.mu.
func (g *Game) battleAtZeroStaysLocked(c *Card) bool {
	if !hasSubtype(c, "Siege") {
		return false
	}
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == StackItemTriggered && item.SourceCardID == c.InstanceID {
			return true
		}
	}
	for _, item := range g.PendingTriggers {
		if item != nil && item.SourceCardID == c.InstanceID {
			return true
		}
	}
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Source == c.InstanceID && ch.Kind != PendingChoiceChooseProtector {
			return true
		}
	}
	return false
}

// emitBattleDefeatedLocked announces a battle's defeat so a
// DefeatedTrigger can harvest it (CR 310.12b), with the battle still on
// the battlefield.
//
// Caller must hold g.mu.
func (g *Game) emitBattleDefeatedLocked(battleID uuid.UUID) {
	c := findBattlefieldCard(g, battleID)
	if c == nil {
		return
	}
	g.EmitEvent(Event{
		Kind:            EventBattleDefeated,
		Actor:           c.Controller,
		Source:          battleID,
		Target:          battleID,
		CardID:          battleID,
		CauseController: g.battleDefeaterLocked(battleID),
	})
}

// battleDefeaterLocked is the player who defeated a battle (S9-18,
// Control Point's "when an opponent defeats this"): the one whose damage,
// or whose effect, removed the last defense counter. The CR names no
// defeating player, so it is read the plain way, off the log: the latest
// damage dealt to the battle (its source's controller, the event's Actor)
// or the latest removal of its defense counters that names who removed
// them, whichever came last (a removal is read only when it left none).
// Damage that removes counters is all one
// player's in practice, since only the active player attacks. uuid.Nil
// when neither is found (a counter removal that names nobody, such as a
// rule's), and then no player defeated it.
//
// Caller must hold g.mu.
func (g *Game) battleDefeaterLocked(battleID uuid.UUID) uuid.UUID {
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := &g.Events[i]
		switch {
		case ev.Kind == EventETB && ev.CardID == battleID:
			// Nothing before its entry is about this object (CR 400.7).
			return uuid.Nil
		case ev.Target != battleID:
		case ev.Kind == EventDealDamage && ev.Amount > 0:
			if ev.Actor != uuid.Nil {
				return ev.Actor
			}
			// An effect's damage names no Actor: its source's controller,
			// last known if it has left the battlefield.
			if src, ok := g.LookupCardForEffect(ev.Source); ok {
				if src.Controller != uuid.Nil {
					return src.Controller
				}
				return src.Owner
			}
			return uuid.Nil
		case ev.Kind == EventCounterPlaced && ev.Label == CounterDefense && ev.Amount <= 0 && ev.Actor != uuid.Nil:
			// Amount is the count after: this removal took the last one.
			return ev.Actor
		}
	}
	return uuid.Nil
}

// BattleDefeaterOf is the player who defeated the battle of an
// EventBattleDefeated (battleDefeaterLocked), or uuid.Nil.
func BattleDefeaterOf(ev Event) uuid.UUID {
	if ev.Kind != EventBattleDefeated {
		return uuid.Nil
	}
	return ev.CauseController
}
