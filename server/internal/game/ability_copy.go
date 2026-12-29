package game

import "github.com/google/uuid"

// ability_copy.go — CR 707.10, copying an ACTIVATED or TRIGGERED
// ability that is already on the stack (#1223).
//
// "Copy target activated or triggered ability you control. You may
// choose new targets for the copy" (Lithoform Engine), "copy target
// triggered ability you control" (Strionic Resonator), and "whenever
// you activate an ability, if it isn't a mana ability, you may pay
// {2}. If you do, copy that ability" (Rings of Brighthearth).
//
// It is the same rule as a spell copy and it is deliberately not a
// second implementation of one. What CR 707.10 says about an ability
// is what it says about a spell — the copy is a new object with the
// original's characteristics and the choices made when it was put on
// the stack — so the PROMPT, the gate and the re-target frame are
// spell_copy.go's, and this file is the four places the two differ:
//
//  1. THERE IS NO CARD. A spell is a card on the stack, and
//     createSpellCopyLocked builds a second card beside it. An
//     ability is a StackItem alone: its source permanent stays on the
//     battlefield, unaware, and the copy is one more entry in
//     StackMeta. Nothing is pushed into a zone, so nothing has to be
//     removed from one later — which is also why ceaseToExistLocked
//     has no ability twin. CR 608.2n already ends every ability item
//     on resolution, copy or not.
//
//  2. IT WAS NOT ACTIVATED AND IT DID NOT TRIGGER (CR 707.10a). The
//     copy is CREATED. Nothing announced it, nothing paid for it and
//     nothing triggered it, so no EventActivateAbility and no
//     EventTrigger are emitted here — and, exactly as with the spell
//     copy's missing EventCast, that is a fact about what this file
//     DOES NOT DO rather than a suppression flag somebody downstream
//     reads. Rings of Brighthearth copying its own copy forever, and
//     "whenever an opponent activates an ability" firing twice for
//     one activation, are the two bugs the omission prevents.
//
//  3. A MANA ABILITY CANNOT BE COPIED. CR 605.3b: a mana ability
//     resolves immediately and never uses the stack, so there is no
//     item to name. That falls out of the lookup finding nothing
//     (ErrCardNotFound) rather than out of a check, which is the
//     stronger version of the rule: Rings of Brighthearth does not
//     even trigger, because a mana ability announces
//     EventManaAbilityActivated and the card watches the other kind.
//
//  4. THE TRIGGERING EVENT TRAVELS. CR 707.10 copies "any choices
//     made when the ability triggered", and the Strionic Resonator
//     rulings are explicit that the copy remembers the same event: a
//     copied "whenever this deals combat damage to a player, draw
//     that many cards" draws the same number. That is StackItem.Trigger
//     (#1223, trigger_event.go), and it is why the two halves of this
//     issue are one issue — before it, the event lived in the Effect
//     closure, where a copy reached it only by accident of sharing a
//     func pointer and a clause could not reach it at all.

// CopyAbilityForEffect creates a copy of the activated or triggered
// ability item `itemID` under `controller`'s control, per CR 707.10.
//
// `itemID` is a STACK ITEM id, not a card id, and the difference is
// the whole reason Event.StackItemID exists: an ability's source
// permanent stays on the battlefield and may have several of its
// abilities on the stack at once, so naming the card cannot say which
// one. Strionic Resonator gets the id from its target clause
// (AbilityOnStack, targets.go); Rings of Brighthearth gets it off the
// activation event.
//
// When `mayChooseNewTargets` is set and the ability actually has a
// target clause with at least one legal target on the current board,
// the controller is prompted first and the copy is created from their
// answer (CR 707.10c). Otherwise the copy is created immediately with
// the original's targets, which is also what CR 707.10c says happens
// when a player declines to change them.
//
// This is the entry for an effect that TARGETS the ability (Strionic
// Resonator, Lithoform Engine), or that gathers the abilities on the
// stack as it resolves (Ulalek): one that has left is not copied (CR
// 608.2b). An effect that names it without targeting it calls
// CopyLastKnownAbilityForEffect.
//
// Errors: ErrCardNotFound when no such ability is on the stack — it
// may have been countered in response, and a mana ability was never
// there at all (CR 605.3b). Both are normal outcomes and callers should
// treat them as "the copy effect did nothing". ErrInvalidParam when
// `itemID` names a SPELL, which is CopySpellForEffect's job and a
// different shape (a spell copy needs the card).
//
// Caller must hold g.mu.
func (g *Game) CopyAbilityForEffect(itemID, controller uuid.UUID, mayChooseNewTargets bool) error {
	item, ok := g.stackAbilityLocked(itemID)
	if !ok {
		return ErrCardNotFound
	}
	return g.copyAbilityItemLocked(item, controller, mayChooseNewTargets)
}

// CopyLastKnownAbilityForEffect is CopyAbilityForEffect for a copy effect
// that does NOT target the ability it copies (CR 608.2h, #9429): "copy that
// ability" (Rings of Brighthearth, Illusionist's Bracers) copies it from the
// stack when it is still there, and otherwise as it last existed on it, the
// ability having been countered in response. Rings of Brighthearth's ruling:
// the trigger and the copy "resolve even if that ability is countered". The
// ability twin of CopyLastKnownSpellForEffect; the record is
// Game.lastKnownAbilities (roll_cause.go), and why the two entries are
// separate is stack_lki.go's file comment.
//
// Errors: CopyAbilityForEffect's, ErrCardNotFound meaning that no ability of
// that ID is on the stack or recorded this turn.
//
// Caller must hold g.mu.
func (g *Game) CopyLastKnownAbilityForEffect(itemID, controller uuid.UUID, mayChooseNewTargets bool) error {
	item, ok := g.stackOrLastKnownAbilityLocked(itemID)
	if !ok {
		return ErrCardNotFound
	}
	return g.copyAbilityItemLocked(item, controller, mayChooseNewTargets)
}

// copyAbilityItemLocked is the copy both entries make, from the ability's
// item wherever it was found. Caller must hold g.mu.
func (g *Game) copyAbilityItemLocked(item *StackItem, controller uuid.UUID, mayChooseNewTargets bool) error {
	if item.Kind == StackItemSpell {
		return ErrInvalidParam
	}
	// "This ability can't be copied" (Gogo, Master of Mimicry; #1574,
	// ADR 0043 Decision 20). Refused HERE, before the CR 707.10c
	// re-target prompt, because this is the one door every ability
	// copy comes through: a targeted copier (Lithoform Engine,
	// Strionic Resonator, another Gogo) and an untargeted one (Rings
	// of Brighthearth) both end at this call. Nil, not an error: the
	// copy effect resolved and did nothing, which is CR 101.2's
	// "can't" winning, not a card that threw — the same posture a
	// counterspell aimed at an uncounterable spell has.
	if item.Uncopyable {
		return nil
	}
	// The object the copy's targeting legality is judged from: the
	// SOURCE PERMANENT, because an ability's characteristics for
	// CR 702.16b are its source's (docs/decisions/0072-protection.md
	// §2), and a value copy of it because the permanent can leave
	// between the prompt and the answer — the copy still resolves
	// (CR 608.2), and it is judged on what the source was. When the
	// source has ALREADY left, copyTargetSourceLocked judges against
	// its last-known record rather than this card (#1449).
	src := g.abilitySourceCardLocked(item)
	g.offerCopyTargetsLocked(src, item, controller, item.targetSpec, mayChooseNewTargets, nil)
	return nil
}

// stackAbilityLocked returns the ABILITY item for `itemID` — on the
// stack, or the one currently RESOLVING.
//
// The resolving branch is the ability twin of stackSpellLocked's
// (#920) and exists for the same reason: resolveTopAbilityLocked
// deletes the item from StackMeta before it runs the Effect, so an
// effect that copies the ability it is part of would find nothing.
// No printed card reaches it today — every ability-copy card in the
// catalog copies an ability that is still on the stack UNDER the one
// doing the copying — and the branch is here because the parked slot
// already has the answer (resolving_item.go's beginResolvingLocked
// says so in as many words) and because a reader who finds the hole
// later has no way to tell "not written" from "deliberately absent".
//
// Narrow on purpose, like the spell one: it answers only for the
// resolving item's OWN id, so a Strionic Resonator pointed at an
// ability that was countered in response still gets nothing. "Copy that
// ability" reads stackOrLastKnownAbilityLocked.
//
// Caller must hold g.mu.
func (g *Game) stackAbilityLocked(itemID uuid.UUID) (*StackItem, bool) {
	if item := g.StackMeta[itemID]; item != nil {
		return item, true
	}
	if r := g.resolving; r != nil && r.item != nil && !r.hasCard && r.item.ID == itemID {
		return r.item, true
	}
	return nil, false
}

// stackOrLastKnownAbilityLocked is stackAbilityLocked for an effect that
// names the ability without targeting it: one that has left the stack is
// answered from its record (CR 608.2h). Caller must hold g.mu.
func (g *Game) stackOrLastKnownAbilityLocked(itemID uuid.UUID) (*StackItem, bool) {
	if item, ok := g.stackAbilityLocked(itemID); ok {
		return item, true
	}
	return g.lastKnownAbilityLocked(itemID)
}

// abilitySourceCardLocked is a value copy of the permanent an ability
// came from, or a bare Card carrying just the controller when it can
// no longer be found.
//
// A bare Card is not a hole: an ability whose source has left still
// resolves (CR 608.2), and the copy's re-target prompt judges its
// picks against a source with no qualities.
//
// A source that has left but is still FINDABLE (its graveyard card) is
// returned as that card, and the card is NOT what the copy's targets
// are judged against: copyTargetSourceLocked (spell_copy.go) reads the
// source's last-known record instead (CR 608.2h), the same read the
// CR 608.2b re-check of the original makes (stackItemSourceLocked,
// #1429). The Card here only fills the frame's `src` and the prompt's
// Source id. ADR 0072 amendment 2026-09-24 (#1449).
//
// Caller must hold g.mu.
func (g *Game) abilitySourceCardLocked(item *StackItem) Card {
	if c, ok := g.LookupCardForEffect(item.SourceCardID); ok {
		return c
	}
	return Card{InstanceID: item.SourceCardID, Controller: item.Controller}
}

// createAbilityCopyLocked puts the copy of an ability on the stack.
// Caller must hold g.mu.
//
// What travels is CR 707.10's "the characteristics, plus the choices
// made when it was put on the stack": the kind, the source, the
// label, the resolution behaviour (Effect, and the specs the CR
// 608.2b re-check reads), the targets, the modes, X, the division,
// the reflexive payload, and the triggering event.
//
// What does NOT travel, and why each one is a decision rather than an
// omission:
//
//   - THE MANA. Nothing was spent to create a copy (CR 707.10, the
//     Dawnglow Infusion ruling), so Paid's mana half is left at its
//     zero value, and that zero is a real answer rather than a gap
//     (#761): NoManaSpent is true of a copy and should be. The rest
//     of the record — counters removed or added, life paid, the
//     optional costs chosen, and since ADR 0109 §8 every object the
//     cost discarded, exiled, sacrificed or returned — DOES travel, because those are what the
//     resolution reads back as facts about the announcement ("for
//     each counter removed this way"), the same argument #664 makes
//     for carrying OptionalCosts onto a spell copy. A copy that
//     zeroed them would silently resolve those clauses for nothing,
//     which is a worse answer than the rule's.
//   - DoubledBy. CR 603.2d attribution names the permanent that
//     added an extra INSTANCE of a trigger; a copy was added by a
//     copy effect, which is a different sentence, and leaving the
//     field clear keeps the stack overlay honest about which is
//     which.
//   - Ordered. A copy is put straight onto the stack rather than
//     through the CR 603.3b APNAP queue, so the flag has nothing to
//     say about it.
//   - HoldPriority, CastFromZone, AltCost, Foretold, FaceDown,
//     AltCostExiles. Every one of these is a fact about a CAST, and
//     none of them is meaningful on an ability item in the first place.
//
// SplitSecond IS copied (S11-13): on an ability item it is the
// ability's own "This can't be responded to" (The Fearsome Flock's split
// second level up), part of the text a copy has (CR 707.10).
func (g *Game) createAbilityCopyLocked(item *StackItem, controller uuid.UUID, targets []TargetRef) {
	if g.StackMeta == nil {
		g.StackMeta = make(map[uuid.UUID]*StackItem)
	}
	copyID := uuid.New()
	meta := &StackItem{
		ID:           copyID,
		Kind:         item.Kind,
		Controller:   controller,
		Owner:        controller,
		SourceCardID: item.SourceCardID,
		SourceEpoch:  item.SourceEpoch,
		SourceObject: item.SourceObject,
		// CR 707.10: a copy has the original's source, and CR 701.28e's
		// reference point with it (ADR 0152 §3).
		SourceTurnOvers: item.SourceTurnOvers,
		SourceUntapped:  item.SourceUntapped,
		// A copy of a delayed trigger has the same objects (CR 707.10).
		TargetsAreObjects: item.TargetsAreObjects,
		// ADR 0109 §2: a copy of a granted ability copies its text, and
		// the text is the grantor's — a copied Teferi's Talent −12 still
		// makes the Talent's emblem (CR 707.10, CR 114.2).
		GrantedBy: item.GrantedBy,
		Label:     item.Label,
		Targets:   append([]TargetRef(nil), targets...),
		Payload:   append([]TargetRef(nil), item.Payload...),
		Trigger:   cloneTriggerContext(item.Trigger),
		Modes:     append([]int(nil), item.Modes...),
		XValue:    item.XValue,
		// CR 707.10: a copy of a cycling ability is one too (#6169).
		Cycling:      item.Cycling,
		SplitSecond:  item.SplitSecond,
		Distribution: cloneDistributionLocked(item.Distribution),
		// S82 GAP12: the keyword division is announced with the targets,
		// and the copy keeps it (CR 707.10).
		KeywordDivision: cloneKeywordDivision(item.KeywordDivision),
		Paid:            copiedPaidCost(item.Paid),
		// #2055, CR 707.10: the opponents named are a choice made as
		// the original was announced, and the copy keeps them.
		TargetChoosers: copyTargetChoosers(item.TargetChoosers),
		Effect:         item.Effect,
		// A copy of a keyed item (a fired delayed trigger, #1497) is
		// keyed too, so it stays data on the stack and the table stays
		// a restore point while it waits (#1568 review).
		Body:   item.Body,
		Params: cloneEffectParams(item.Params),
		// CR 707.10: the copy has the original's text, "you may" and
		// all, so it asks its own question as it resolves (ADR 0197
		// §10, #2731). Before this a copied optional ability resolved
		// as if its controller had said yes.
		Optional:   cloneOptionalTrigger(item.Optional),
		targetSpec: item.targetSpec,
		modeSpec:   item.modeSpec,
		IsCopy:     true,
		Seq:        g.nextStackSeqLocked(),
	}
	g.StackMeta[copyID] = meta
	if meta.SplitSecond {
		g.SplitSecondActive = true
	}

	// CR 707.10a, said by omission: no EventActivateAbility and no
	// EventTrigger. The copy was created, not activated and not
	// triggered, so "whenever you activate an ability", "whenever an
	// opponent activates an ability" and the CR 732 loop breaker's
	// player-decision notch all correctly see nothing here.
	//
	// EventBecomesTarget still fans out — the copy is an ability and
	// the things it points at have become the target of one
	// (CR 115.3), which is what a ward trigger or Monk Gyatso is
	// watching for, and what the ordinary activation path emits at
	// the same point in its own announcement.
	g.emitBecameTargetLocked(controller, meta.SourceCardID, meta.ID, meta.Targets)

	// S8-30: the copy is on the stack (Geometric Weird).
	g.noteStackSourcesLocked()

	// "Whenever a spell or ability is put onto the stack" (Grip of
	// Chaos, #4050) counts the copy, and neither kind above is for it.
	// Gated on a watcher so a table without one keeps its event log.
	if g.battlefieldWatchesLocked(EventAbilityCopied) {
		g.EmitEvent(Event{
			Kind:        EventAbilityCopied,
			Actor:       controller,
			Source:      meta.SourceCardID,
			StackItemID: meta.ID,
			Label:       meta.Label,
		})
	}
}

// copiedPaidCost is the announcement record a CR 707.10 copy carries:
// everything the resolution reads back as a fact about the original's
// announcement, and none of the mana.
//
// See createAbilityCopyLocked's doc for the argument. OnPaper is
// deliberately left false alongside the empty Mana slice: "the engine
// waived a charge" is a statement about a payment that was made, and
// no payment was made here — the copy's record is KNOWN and known to
// be nothing, which is exactly what #761 built the distinction for.
func copiedPaidCost(p PaidCost) PaidCost {
	return PaidCost{
		CountersRemoved: p.CountersRemoved,
		CountersAdded:   p.CountersAdded,
		LifePaid:        p.LifePaid,
		OptionalCosts:   append([]int(nil), p.OptionalCosts...),
		// #759: a copy of a station ability reads the SAME tapped
		// creature the original does — what to tap was chosen when
		// the original was put on the stack, which is what CR 707.10
		// says a copy carries. Its own slice, so the exit hook's
		// rewrite of one record never reaches the other through a
		// shared backing array; both are rewritten, independently.
		TappedOthers: append([]PaidTap(nil), p.TappedOthers...),
		// A copy of a spell that chose or revealed an object reads the same
		// one (CR 707.10), rewritten independently on its exit.
		Chosen: append([]PaidTap(nil), p.Chosen...),
		// ADR 0109 §8: every other object the original's cost moved,
		// for the same CR 707.10 reason — "if an effect of the copy
		// refers to objects used to pay its costs, it uses the objects
		// used to pay the costs of the original". A copied Land's Edge
		// ability asks about the card the original discarded, a copied
		// Holistic Wisdom about the card it exiled, a copied Radiant
		// Lotus counts the artifacts it sacrificed, and a copied
		// ninjutsu reads what the returned creature was attacking.
		// Their own slices, so neither record can reach the other's.
		Discarded: append([]uuid.UUID(nil), p.Discarded...),
		Exiled:    append([]uuid.UUID(nil), p.Exiled...),
		// #9535: with the power each had in the graveyard.
		ExiledPowers: append([]PaidExile(nil), p.ExiledPowers...),
		Sacrificed:   p.Sacrificed,
		// ADR 0113 §1 (#2072): and which permanents they were, so a
		// copied Jarad ability reads the creature the original
		// sacrificed.
		SacrificedObjects: append([]ObjectRef(nil), p.SacrificedObjects...),
		ReturnedAttacking: p.ReturnedAttacking,
		ReturnedBlocking:  p.ReturnedBlocking,
		ReturnedObjects:   append([]ObjectRef(nil), p.ReturnedObjects...),
		// #9430: the cards a cost processed from exile are objects it was
		// paid with too, and a die its cost rolled is not rolled again: the
		// copy uses the original's result.
		Processed: append([]uuid.UUID(nil), p.Processed...),
		Rolled:    append([]int(nil), p.Rolled...),
	}
}

// AbilityItemOnStackForEffect reports whether `itemID` names an
// activated or triggered ability currently on the stack, and who
// controls it.
//
// The read a copy card's target clause and its bot enumeration both
// need, and the one that cannot be spelled as a card lookup: the id
// belongs to a StackItem, and the card it names is a permanent
// standing on the battlefield doing nothing.
//
// Caller must hold g.mu.
func (g *Game) AbilityItemOnStackForEffect(itemID uuid.UUID) (kind StackItemKind, controller uuid.UUID, ok bool) {
	item := g.StackMeta[itemID]
	if item == nil || item.Kind == StackItemSpell {
		return "", uuid.Nil, false
	}
	return item.Kind, item.Controller, true
}
