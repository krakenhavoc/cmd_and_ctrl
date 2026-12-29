package game

import "github.com/google/uuid"

// spell_copy.go — CR 707.10, copying a spell on the stack.
//
// "Copy target instant or sorcery spell. You may choose new targets
// for the copy." Reverberate, Twincast, Doublecast, Increasing
// Vengeance, Fork, and every storm card in the format run through
// this one primitive.
//
// Three facts about a copy drive the whole design, and each of them
// is a thing the engine would otherwise get wrong by default:
//
//  1. A COPY IS NOT A CAST. CR 707.10 creates it directly on the
//     stack; it was never announced, no cost was paid, and nothing
//     that watches EventCast may fire. That falls out of this file
//     emitting no EventCast — not out of a suppression check
//     somewhere downstream. (A cheaper implementation that reached
//     for CastSpell and skipped the cost would trigger every
//     Storm-Kiln Artist and Aetherflux Reservoir at the table.)
//
//  2. A COPY IS NOT A CARD. CR 707.10 again. When it finishes
//     resolving it ceases to exist rather than going to a graveyard.
//     The stack's ordinary instant/sorcery exit is
//     routeStackCardToGraveyardLocked, so resolveTopOfStackLocked
//     branches on StackItem.IsCopy — see ceaseToExistLocked below.
//     Without the branch, casting Twincast on your own Lightning
//     Bolt would leave two Bolts in your graveyard: countable by
//     Tarmogoyf, returnable by Regrowth, and flashback-castable if
//     the copied spell happened to have flashback. A copy that leaves
//     the stack WITHOUT resolving — countered, bounced, exiled — is
//     ended the same way at the shared exit, routeCardToZoneLocked
//     (#1340, CR 707.10a): see spellCopyLeavesStackLocked below.
//
//  3. THE TARGETS ARE RE-CHOSEN BEFORE IT LANDS. "You may choose new
//     targets for the copy" is resolved by the copy's controller as
//     the copy is created, not afterwards, so the prompt is queued
//     BEFORE anything reaches the stack and the copy is built in the
//     resume. That ordering also gives the copy the top of the stack
//     for free: an open pending choice suppresses every other move, so
//     nothing can be added or resolved while the prompt is waiting.
//
//     That suppression lives where it does for every other prompt kind
//     — legal.anyChoiceOpen for the bot, and the client's own gate —
//     rather than inside PassPriority, which has never carried the
//     check. A test that drives PassPriority directly can therefore
//     resolve the copied spell out from under an unanswered prompt and
//     build the copy onto an empty stack. It is a property of the raw
//     method shared with the scry, search and sacrifice prompts, not
//     something this file introduces; it is written down because for a
//     copy the symptom is a wrong ORDER rather than a stuck prompt,
//     which is the harder one to notice.
//
//  4. A COPY OF A PERMANENT SPELL BECOMES A TOKEN. CR 608.3f: when
//     it would resolve, no permanent card enters — a token that is a
//     copy of the spell does, and the copy ceases to exist. That is
//     resolvePermanentSpellCopyLocked at the bottom of this file. The
//     token is NOT "created" (CR 111.13, #4994), so no doubler doubles
//     it and no "whenever you create a token" sees it, but it takes the
//     ordinary battlefield entry: entry replacements apply, enters
//     triggers fire, and the entry can pause and resume. Until
//     #666 the engine refused instead, on the reasoning that a second
//     card-shaped object carrying the original's oracle ID on the
//     battlefield was worse than nothing; the token is what makes it
//     neither.
//
// Copies of ABILITIES (CR 707.10 covers those too — Strionic
// Resonator, Lithoform Engine, Rings of Brighthearth) live next door
// in ability_copy.go (#1223). They share this file's PROMPT: the
// CR 707.10c "you may choose new targets for the copy" is one
// question with one frame and one submit half, and only the last step
// — build a new card on the stack, or build a new item beside it —
// differs. See copyFrame below.

// CopySpellForEffect creates a copy of the spell `spellID` under
// `controller`'s control, per CR 707.10.
//
// `spellID` may be a spell on the stack (Reverberate's target) or the
// spell currently RESOLVING (#920) — "that player may copy this
// spell", the Chain cycle's own clause, where the copy is created by
// the resolving spell's effect and controlled by the player the card
// says creates it (CR 707.10b), not by the copied spell's controller.
// See stackSpellLocked for how the second one is still findable.
//
// When mayChooseNewTargets is set and the copied spell actually has
// a target clause with at least one legal target on the current
// board, the controller is prompted first and the copy is created
// from their answer. Otherwise the copy is created immediately with
// the original's targets — which is also what CR 707.10c says
// happens when a player declines to change them.
//
// `except` is the card's "except …" clause (CR 707.10a): Double
// Major's "except it isn't legendary if the spell is legendary". It
// edits the COPIABLE VALUES the copy is created with, the same
// PrintedValues an entering permanent's except clause edits (ADR
// 0043), so the modification is on the copy from the moment it
// exists and is still on the token it becomes. Nil for a plain copy.
//
// It is applied HERE, before anything is queued, rather than carried
// into the re-target prompt: the continuation crosses a snapshot and
// a closure cannot, so what the frame carries is the already-edited
// card.
//
// Errors: ErrCardNotFound when the spell is no longer on the stack
// (its controller may have had it countered in response to the copy
// effect, which is a normal outcome and not an engine fault —
// callers should treat it as "the copy effect did nothing"). That is
// the CR 608.2b outcome for a copy effect that TARGETS the spell. One
// that merely names it — storm, Doublecast's "copy that spell" —
// copies from last-known information instead (CR 608.2h) and calls
// CopyLastKnownSpellForEffect (stack_lki.go, #1255).
//
// Caller must hold g.mu. Added in S30 (#95); `except` in S45 (#666).
func (g *Game) CopySpellForEffect(spellID, controller uuid.UUID, mayChooseNewTargets bool, except func(v *PrintedValues)) error {
	src, item, ok := g.stackSpellLocked(spellID)
	if !ok {
		return ErrCardNotFound
	}
	// #5918: one copy instruction (spell_copy_event.go).
	g.copySpellTimesLocked(src, item, controller, 1, mayChooseNewTargets, except, nil)
	return nil
}

// copyGrant is "If the copy is a permanent spell, it gains haste"
// (Spider-Verse, #4460): keywords the copy-making effect gives the COPY
// once it exists, an ability-adding effect of that effect (CR 611.2,
// 613.1f) and not a copiable value (CR 707.2), so a copy of the copy, or
// a Clone of the token it becomes, does not have them. It rides the
// CR 707.10c re-target walk (copyFrame, and copyWalkSnapshot on disk),
// because the copy is created only once the walk is answered. Pure data.
type copyGrant struct {
	// Source is the object whose ability made the copy.
	Source uuid.UUID `json:"source"`
	// Keywords are given to the copy for as long as it is that object,
	// and to the permanent it becomes (CR 400.7a).
	Keywords []string `json:"keywords"`
	// Grants are catalog ability BUNDLES (GrantAbilitiesMod) given to the
	// copy the same way: Mizzix, Replica Rider's "it gains haste and 'At
	// the beginning of your end step, sacrifice this permanent.'" (#6088).
	// Additive within the snapshot version (#522).
	Grants []string `json:"grants,omitempty"`
	// Label is the clause, for the log.
	Label string `json:"label,omitempty"`
}

// CopyLastKnownSpellGainingKeywordsForEffect is CopyLastKnownSpellForEffect
// for a copy that gains keywords once it exists: Spider-Verse's "you may
// copy it. If you do, you may choose new targets for the copy. If the copy
// is a permanent spell, it gains haste." The caller decides whether the
// spell is a permanent spell (the copy has its characteristics, CR 707.10)
// and passes no keywords when it is not. The keywords are given with no
// duration, through GrantKeywordsToSpellForEffect, as the copy is put on
// the stack, however long the re-target walk took.
//
// Errors as CopyLastKnownSpellForEffect. Caller must hold g.mu.
func (g *Game) CopyLastKnownSpellGainingKeywordsForEffect(sourceID, spellID, controller uuid.UUID, mayChooseNewTargets bool, keywords []string, label string) error {
	src, item, ok := g.stackSpellLocked(spellID)
	if !ok {
		src, item, ok = g.lastKnownSpellLocked(spellID)
	}
	if !ok {
		return ErrCardNotFound
	}
	var gains *copyGrant
	if len(keywords) > 0 {
		gains = &copyGrant{Source: sourceID, Keywords: append([]string(nil), keywords...), Label: label}
	}
	// #5918: one copy instruction (spell_copy_event.go).
	g.copySpellTimesLocked(src, item, controller, 1, mayChooseNewTargets, nil, gains)
	return nil
}

// CopyLastKnownSpellGainingForEffect is CopyLastKnownSpellGainingKeywordsForEffect
// whose copy also gains catalog ability bundles (GrantAbilitiesMod, ADR
// 0093): Mizzix, Replica Rider's "If the copy is a permanent spell, it
// gains haste and 'At the beginning of your end step, sacrifice this
// permanent.'" (#6088). The bundles are an ability-adding effect on the
// copy (CR 611.2, 613.1f), given as it is put on the stack, for as long as
// it is that object and then the permanent it becomes (CR 400.7a); they are
// not copiable values (CR 707.2). As for the keywords, the caller passes
// none when the spell is not a permanent spell.
//
// Errors as CopyLastKnownSpellForEffect. Caller must hold g.mu.
func (g *Game) CopyLastKnownSpellGainingForEffect(sourceID, spellID, controller uuid.UUID, mayChooseNewTargets bool, keywords, grants []string, label string) error {
	src, item, ok := g.stackSpellLocked(spellID)
	if !ok {
		src, item, ok = g.lastKnownSpellLocked(spellID)
	}
	if !ok {
		return ErrCardNotFound
	}
	var gains *copyGrant
	if len(keywords) > 0 || len(grants) > 0 {
		gains = &copyGrant{Source: sourceID, Keywords: append([]string(nil), keywords...),
			Grants: append([]string(nil), grants...), Label: label}
	}
	g.copySpellTimesLocked(src, item, controller, 1, mayChooseNewTargets, nil, gains)
	return nil
}

// copySpellFromLocked is everything CopySpellForEffect does once it has
// found the spell, shared with CopyLastKnownSpellForEffect (#1255),
// which differs only in WHERE it may find it. `src` is a value copy
// the caller owns; `item` is only read. Caller must hold g.mu.
func (g *Game) copySpellFromLocked(src Card, item *StackItem, controller uuid.UUID, mayChooseNewTargets bool, except func(v *PrintedValues), gains *copyGrant) {
	// "This spell can't be copied" (See Double): CR 101.2's "can't"
	// wins, so the copy effect resolves and does nothing. Refused
	// before the re-target prompt, for the reason CopyAbilityForEffect
	// refuses an Uncopyable ability there.
	if spellPrintsCantBeCopied(src) {
		return
	}
	if except != nil {
		v := CopiableValuesOf(src)
		except(&v)
		// `src` is already a value copy off the stack, so this can
		// never reach the spell being copied.
		src.setPrintedValues(v)
	}
	// S8-39: "A copy of a spell is itself a spell, even though it has no
	// spell card associated with it" (CR 707.10), so it has no printing:
	// no finish, set, border or watermark of a card (PrintedFacts).
	src.Printed = nil
	src.PrintingOverride = nil
	spec := castTargetSpecForItem(CatalogKey(src), item)
	g.offerCopyTargetsLocked(src, item, controller, spec, mayChooseNewTargets, gains)
}

// offerCopyTargetsLocked is CR 707.10c, shared by the spell copy
// above and the ability copy in ability_copy.go: open the "you may
// choose new targets for the copy" prompt, or create the copy now
// with the original's targets.
//
// `src` is the object the copy's legality is judged from — the copied
// SPELL for a spell copy (CR 707.10: the copy has the original's
// characteristics, so protection is tested against the original's
// colour and type), and the ability's SOURCE PERMANENT for an ability
// copy (CR 702.16b tests an ability's quality against the permanent
// it came from; when that permanent has left, the copy is judged
// against its last-known record instead, see copyTargetSourceLocked,
// #1449). `item` decides which copy gets built on the far side, off
// its Kind, which is the only thing the two paths do differently.
//
// The prompt walks the copied announcement one target STEP at a time
// (#2622), the way a trigger's CR 603.3d walk does: one step per clause
// of each chosen mode, in the order they were chosen. Each step is
// asked over exactly the number of targets the original chose for it,
// because CR 115.7 changes which objects are targeted and never how
// many, and each step's offer holds that step's original targets as
// well as its legal new ones, because CR 707.10c lets the player leave
// any target unchanged "even if those targets would be illegal".
// Before #2622 the prompt asked the FIRST clause only and checked the
// answer against the whole list, so every answer to a copy of a spell
// with two clauses (Bite Down) or targets in two modes (Dromoka's
// Command) was refused and a bot table stopped.
//
// A step with nothing to change to — no legal target but the ones it
// already has — is not asked: its targets stay, which is the only
// thing the player could choose. When no step is asked the copy is
// created at once with the original's targets, and that is the printed
// outcome rather than a shortcut: the card does not offer the choice,
// the original named no target anybody chose, or nothing on the board
// qualifies any more. A copy that keeps an illegal target is countered
// by game rules on resolution, which is what the card does in paper.
// The alternative is a prompt with no answers, which since #791 is a
// table that cannot move.
//
// `spec` is the clause list a caller already knows; the frame's steps
// come from the item when it carries its own (see copyStepsFor).
//
// Caller must hold g.mu.
func (g *Game) offerCopyTargetsLocked(src Card, item *StackItem, controller uuid.UUID, spec *TargetSpec, mayChooseNewTargets bool, gains *copyGrant) {
	if !mayChooseNewTargets || !itemHasChosenTarget(item) {
		g.createCopyLocked(src, item, controller, item.Targets, gains)
		return
	}
	steps := copyStepsFor(src, item, spec)
	if len(steps) == 0 {
		g.createCopyLocked(src, item, controller, item.Targets, gains)
		return
	}
	orig := assignAnnouncedSlots(steps, item.Targets)
	frame := &copyFrame{
		src:        src,
		item:       *item,
		controller: controller,
		steps:      steps,
		orig:       orig,
		next:       append([]TargetRef(nil), orig...),
		gains:      gains,
	}
	g.queueCopyTargetStepLocked(frame)
}

// copyStepsFor is the copied announcement's target steps: the item's
// own clause list when it carries one (a cast spell, an ability), and
// otherwise the catalog's for the copied card — the modal list when the
// card is modal, so a target chosen for the second mode is asked as the
// second mode's (#2622). `spec` is the fallback a caller computed.
func copyStepsFor(src Card, item *StackItem, spec *TargetSpec) []AnnouncedClause {
	var steps []AnnouncedClause
	key := CatalogKey(src)
	switch {
	case item.modeSpec != nil && len(item.Modes) > 0:
		steps = AnnouncedClauses(nil, item.modeSpec, item.Modes)
	case item.targetSpec != nil:
		steps = AnnouncedClauses(item.targetSpec, nil, nil)
	case item.Kind == StackItemSpell && TargetSpecFor(key) == nil && ModeSpecFor(key) != nil:
		steps = AnnouncedClauses(nil, ModeSpecFor(key), item.Modes)
	default:
		steps = AnnouncedClauses(spec, nil, nil)
	}
	bindStepsBound(steps, AnnouncedBound{X: item.XValue, CountersRemoved: item.Paid.CountersRemoved})
	return steps
}

// copyFrame is the continuation for the CR 707.10c "you may choose
// new targets" prompt, for a copy of a spell OR of an ability. It
// carries VALUE copies of the source and its stack item,
// deliberately: between the prompt and the answer the original can be
// countered, and the copy is unaffected by that (CR 707.10 — the
// copy's characteristics are locked in when it is created, and a copy
// of a countered spell still resolves).
//
// `item.Kind` is the discriminator, and it is the only one needed.
// `src` means slightly different things on the two paths and both
// readings are the object CR 702.16b tests targeting against: for a
// SPELL copy it is the copied spell itself, for an ABILITY copy the
// permanent the ability came from. Nothing between here and
// createCopyLocked has to know which.
//
// `steps` is the copied announcement's step list, `orig` the original's
// targets stamped with their steps, and `next` the copy's targets so
// far: `orig` with each answered step's picks in place. `step` is the
// step the open prompt asks. Answering moves `step` and rewrites `next`,
// so an undo snapshot gets its own copy of both (cloneCopyFrame).
//
// #4361 S15: a restore point writes the frame as data
// (pendingChoices[].copyWalk, copy_walk_keyed.go): `item` through the
// stack-item mirror, `src` through the card mirror, and `steps` listed
// again from the rebuilt item on restore.
type copyFrame struct {
	src        Card
	item       StackItem
	controller uuid.UUID
	steps      []AnnouncedClause
	orig       []TargetRef
	next       []TargetRef
	step       int
	// gains is what the copy gains once it exists (copyGrant), nil for
	// nearly every copy.
	gains *copyGrant
}

// currentClause is the clause the open step asks about, or nil.
func (f *copyFrame) currentClause() *TargetClause {
	if f == nil || f.step < 0 || f.step >= len(f.steps) {
		return nil
	}
	return &f.steps[f.step].Clause
}

// stepRefs is the positions in `next` that answer the current step.
func (f *copyFrame) stepRefs() []int {
	if f.step < 0 || f.step >= len(f.steps) {
		return nil
	}
	st := f.steps[f.step]
	var out []int
	for i, t := range f.next {
		if (t.Kind == TargetCard || t.Kind == TargetPlayer) && t.Mode == st.Mode && t.Slot == st.Slot {
			out = append(out, i)
		}
	}
	return out
}

// copyStepCandidatesLocked is what the current step offers: every
// legal target of its clause that the CR 115.7 gate accepts in one of
// the step's slots, then the step's original targets, which may always
// stay (CR 707.10c), unless the step depends on an anchor the walk has
// changed (#4862). `fresh` reports whether anything but the
// originals is on offer.
//
// Caller must hold g.mu.
func (g *Game) copyStepCandidatesLocked(f *copyFrame, pos []int) (lt LegalTargets, fresh bool) {
	src := g.copyTargetSourceLocked(f)
	st := f.steps[f.step]
	isOrig := make(map[uuid.UUID]bool, len(pos))
	for _, p := range pos {
		isOrig[f.orig[p].ID] = true
	}
	// #4862: the step's other picks stay open too, so a candidate of a
	// many-pick dependent clause fits when the rest of the clause can
	// follow it to the new anchor.
	open := make(map[int]bool)
	for i := range f.next {
		for _, later := range f.steps[f.step:] {
			if f.next[i].Mode == later.Mode && f.next[i].Slot == later.Slot {
				open[i] = true
			}
		}
	}
	fits := func(ref TargetRef) bool {
		ref.Mode, ref.Slot = st.Mode, st.Slot
		trial := append([]TargetRef(nil), f.next...)
		for _, p := range pos {
			trial[p] = ref
			if g.relatedTargetsCanFinishLocked(src, f.steps, f.orig, trial, f.step, func(i int) bool { return i != p && open[i] }) {
				return true
			}
			trial[p] = f.next[p]
		}
		return false
	}
	// An original may stay without a check, except a dependent one: see
	// below.
	stays := func(id uuid.UUID) bool { return isOrig[id] && st.Clause.Relation == nil }
	offered := g.legalTargetsLocked(src, &st.Clause)
	seen := make(map[uuid.UUID]bool)
	for _, id := range offered.Players {
		if stays(id) || fits(TargetRef{Kind: TargetPlayer, ID: id}) {
			lt.Players = append(lt.Players, id)
			seen[id] = true
			fresh = fresh || !isOrig[id]
		}
	}
	for _, id := range offered.Cards {
		if stays(id) || fits(TargetRef{Kind: TargetCard, ID: id}) {
			lt.Cards = append(lt.Cards, id)
			seen[id] = true
			fresh = fresh || !isOrig[id]
		}
	}
	for _, p := range pos {
		o := f.orig[p]
		if seen[o.ID] {
			continue
		}
		// #4862: a dependent pick may stay only while its anchor still
		// admits it; once the anchor has changed, the CR 115.7 gate
		// refuses an unchanged pick it made illegal, so offering it
		// would offer an answer that is refused.
		if st.Clause.Relation != nil && !fits(o) {
			continue
		}
		seen[o.ID] = true
		if o.Kind == TargetPlayer {
			lt.Players = append(lt.Players, o.ID)
		} else {
			lt.Cards = append(lt.Cards, o.ID)
		}
	}
	return lt, fresh
}

// queueCopyTargetStepLocked opens the prompt for the first step from
// `f.step` on that has something to change to, or — when none has —
// creates the copy with the targets the walk arrived at. It reports
// whether a prompt is open.
//
// Caller must hold g.mu.
func (g *Game) queueCopyTargetStepLocked(f *copyFrame) bool {
	for ; f.step < len(f.steps); f.step++ {
		pos := f.stepRefs()
		if len(pos) == 0 {
			// "Up to one target" with nothing chosen: there is no
			// target to change, and CR 115.7 adds none.
			continue
		}
		lt, fresh := g.copyStepCandidatesLocked(f, pos)
		if !fresh {
			continue
		}
		label := f.steps[f.step].Clause.Label
		if label == "" {
			label = "targets"
		}
		g.QueueChoiceForEffect(PendingChoice{
			Kind:              PendingChoicePickTarget,
			Chooser:           f.controller,
			Count:             1,
			Source:            f.src.InstanceID,
			Reason:            "Choose new " + label + " for the copy (or re-pick the same)",
			PickTargetPlayers: lt.Players,
			PickTargetCards:   lt.Cards,
			PickTargetMin:     len(pos),
			PickTargetMax:     len(pos),
			copyResume:        f,
		})
		return true
	}
	item := f.item
	// CR 115.7f: the division stays as it was, carried onto whichever
	// object took each divided slot.
	item.Distribution = remapDistributionLocked(item.Distribution, f.orig, f.next)
	item.KeywordDivision = remapKeywordDivisionLocked(item.KeywordDivision, f.orig, f.next)
	g.createCopyLocked(f.src, &item, f.controller, f.next, f.gains)
	return false
}

// copyTargetSourceLocked is the TargetSource a copy's new targets are
// judged under (CR 707.10c), at all three places that judge them: the
// offer above, the answer (resolveCopyTargetsLocked) and the #809
// refresh of an open prompt (refreshTargetChoicesLocked).
//
// Ordinarily that is a snapshot of the frame's `src`: the copied spell
// for a spell copy, the source permanent for an ability copy.
//
// The exception is an ABILITY whose source permanent has left the
// battlefield (#1449). Then `src` is whatever card the lookup found in
// the zone it went to — its graveyard card, a new object with printed
// characteristics (CR 400.7) — and the copy's targets are judged
// against the source as it LAST EXISTED on the battlefield (CR 608.2h),
// read the way the CR 608.2b re-check of the original reads it
// (stackItemSourceLocked, #1429): departedAbilitySourceLocked on the
// frame's item, whose SourceObject is the original's (#1418) and is the
// copy's too (createAbilityCopyLocked carries it).
//
// It is read afresh at each check rather than frozen at the offer, so
// a source that leaves while the prompt is open is judged as it last
// existed by the answer. A spell never takes the branch: a spell's
// source is the spell, and a card that was a permanent earlier in the
// turn is a different object now — the same guard stackItemSourceLocked
// carries, for the same reason.
//
// Caller must hold g.mu.
func (g *Game) copyTargetSourceLocked(cf *copyFrame) TargetSource {
	if cf.item.Kind != StackItemSpell && cf.item.SourceCardID != uuid.Nil {
		if rec, ok := g.departedAbilitySourceLocked(&cf.item); ok {
			src := SourceSnapshot(cf.controller, lastKnownSourceCharacteristics(rec))
			// #5718: a copy of a triggered ability is one (CR 707.10).
			src.triggered = cf.item.Kind == StackItemTriggered
			return src
		}
	}
	src := SourceSnapshot(cf.controller, SourceCharacteristics(&cf.src))
	src.spell = cf.item.Kind == StackItemSpell
	src.triggered = cf.item.Kind == StackItemTriggered
	// #5860, CR 707.10: a copy keeps what its original fixed as it was cast.
	src.castValues = cf.item.CastValues
	// #5771, CR 707.10: and the opponent who chose its mode.
	src.modeChooser = cf.item.ModeChooser
	return src
}

// createCopyLocked puts the copy on the stack: a new spell object for
// a spell, a new item beside the source permanent for an ability.
//
// The ONE branch in the copy path, and it is here rather than at each
// call site so that everything before it — the re-target offer, the
// prompt, the submit gate, the #809 refresh that re-reads a frozen
// legal set — is written once for both shapes.
//
// Caller must hold g.mu.
func (g *Game) createCopyLocked(src Card, item *StackItem, controller uuid.UUID, targets []TargetRef, gains *copyGrant) {
	if item.Kind == StackItemSpell {
		g.createSpellCopyLocked(src, item, controller, targets)
		g.grantCopyKeywordsLocked(gains)
		return
	}
	g.createAbilityCopyLocked(item, controller, targets)
}

// grantCopyKeywordsLocked gives the copy createSpellCopyLocked just put on
// top of the stack what the copy-making effect says it gains (copyGrant).
// A no-op for nil, and for a copy the verb refused to make (the top of
// the stack is then not a copy). Caller must hold g.mu.
func (g *Game) grantCopyKeywordsLocked(gains *copyGrant) {
	if gains == nil || (len(gains.Keywords) == 0 && len(gains.Grants) == 0) || g.Stack == nil || len(g.Stack.Cards) == 0 {
		return
	}
	top := g.Stack.Cards[len(g.Stack.Cards)-1].InstanceID
	if meta, ok := g.StackMeta[top]; !ok || meta == nil || !meta.IsCopy {
		return
	}
	if len(gains.Keywords) > 0 {
		g.GrantKeywordsToSpellForEffect(gains.Source, top, gains.Keywords, IndefiniteDuration(), gains.Label)
	}
	if len(gains.Grants) > 0 {
		// #6088: pinned to the copy and handed to the token it becomes
		// (CR 400.7a), which is a new object with a new ID.
		g.GrantAbilitiesToPermanentSpellForEffect(gains.Source, top, gains.Grants, IndefiniteDuration(), gains.Label)
	}
}

// stackSpellLocked returns the card and stack item for a spell on the
// stack — or for the spell currently RESOLVING, which is the same
// object one step later in its life (#920).
//
// The resolving branch is CR 707.10's "copy this spell", the Chain
// cycle's clause. A resolving spell is off the stack by every measure
// this function used to take: its meta is out of StackMeta and, once
// the copy decision pauses on a prompt, its card is out of the Stack
// zone and in a graveyard. In the RULES it is still there — a spell is
// put into its owner's graveyard as the final step of its own
// resolution (CR 608.2n) — so the copy is made from last-known
// information, which is what Game.resolving holds.
//
// It is narrow on purpose: resolvingSpellLocked answers only for the
// resolving item's own ID, so Reverberate pointed at a spell that was
// countered in response still gets ErrCardNotFound, which is the
// outcome its callers are written for.
//
// Caller must hold g.mu.
func (g *Game) stackSpellLocked(spellID uuid.UUID) (Card, *StackItem, bool) {
	if g.Stack != nil {
		// By index: a Card is large, and copying each one the loop
		// passes made the view's per-spell reads slow on a deep stack
		// (#7021).
		for i := range g.Stack.Cards {
			if g.Stack.Cards[i].InstanceID != spellID {
				continue
			}
			item, ok := g.StackMeta[spellID]
			if !ok || item == nil {
				break
			}
			return g.Stack.Cards[i], item, true
		}
	}
	return g.resolvingSpellLocked(spellID)
}

// itemHasChosenTarget reports whether the item names at least one
// real target. TargetSelf and TargetNone slots are not choices
// anybody made, so a spell carrying only those gets no re-target
// prompt.
func itemHasChosenTarget(item *StackItem) bool {
	for _, t := range item.Targets {
		if t.Kind == TargetCard || t.Kind == TargetPlayer {
			return true
		}
	}
	return false
}

// createSpellCopyLocked puts the copy on the stack. Caller must hold
// g.mu.
//
// The copy is a new object with a fresh InstanceID carrying the
// original's COPIABLE VALUES (CR 707.2) — printed name, type line,
// mana cost, oracle ID and faces — which is exactly the value copy
// of the Card minus its identity and zone bookkeeping. The oracle ID
// riding along is what makes the copy resolve: the catalog's
// OnResolve is dispatched by oracle ID, so the copy runs the same
// effect the original will.
//
// Owner is set to the copy's controller rather than the original
// owner. A copy has no owner in the rules (it is not a card) and the
// field is only read by the graveyard routing this file's
// ceaseToExistLocked bypasses — but pointing it at the controller
// means that if a future path ever does route it, it does not
// silently hand a card to a player who never had one.
func (g *Game) createSpellCopyLocked(src Card, item *StackItem, controller uuid.UUID, targets []TargetRef) {
	// The copy-making verb itself refuses an uncopyable spell, so a path
	// that reaches it without passing copySpellFromLocked (Chef's Kiss's
	// keep-the-targets copy) cannot make one either.
	if spellPrintsCantBeCopied(src) {
		return
	}
	copyCard := src
	copyCard.InstanceID = uuid.New()
	g.noteCreatedSourceLocked(copyCard.InstanceID)
	copyCard.Owner = controller
	copyCard.Controller = controller
	copyCard.KnownBy = nil
	copyCard.Counters = nil
	copyCard.Stickers = nil
	copyCard.CounterStampedAt = nil
	copyCard.LostLastCounter = false
	copyCard.AttachedTo = TargetRef{}
	copyCard.AttachedEpoch = 0
	copyCard.AttachedPinned = false
	copyCard.effective = nil
	// CR 707.2: a keyword an effect GAVE the original spell (ADR 0107
	// §3) is not a copiable value. The next stack step gives the copy
	// whatever applies to it on its own.
	copyCard.stackGranted = nil
	copyCard.stackColors, copyCard.stackColored = nil, false
	copyCard.stackSubtypes, copyCard.stackSubtyped = nil, false
	// CR 903.3: the commander designation is an attribute of the
	// physical card, not a copiable characteristic (CR 707.2), so a
	// copy is never a commander — issue #1363. Left uncleared, a copy
	// of a commander spell would carry `is_commander` onto the stack
	// object, which is wrong even though the CR 903.9 command-zone
	// prompt is separately skipped for every copy leaving the stack
	// (#1340, zone_route.go's stackCopyLocked check): anything else
	// that reads IsCommander off a stack object — commander damage
	// attribution, tax, a future "commander spell" check — would see
	// the copy as one.
	copyCard.IsCommander = false
	// ADR 0249: nor a signature spell.
	copyCard.IsSignatureSpell = false
	// CR 903.4b: the chosen colour belongs to the commander card, not
	// to a copy of its spell (CR 707.2).
	copyCard.CommanderColor = ""
	g.Stack.PushTop(copyCard)
	// A spell on the stack is public information, copy or not.
	g.markCardKnownInZoneLocked(g.Stack, copyCard.InstanceID)

	// A game restored with an empty stack has no StackMeta map, and
	// since ADR 0041 P9 (#1497) a copy made from a carried
	// lastKnownStack record can be the first thing put on it.
	if g.StackMeta == nil {
		g.StackMeta = make(map[uuid.UUID]*StackItem)
	}
	meta := &StackItem{
		ID:           copyCard.InstanceID,
		Kind:         StackItemSpell,
		Controller:   controller,
		Owner:        controller,
		SourceCardID: copyCard.InstanceID,
		Targets:      append([]TargetRef(nil), targets...),
		// ADR 0202, CR 707.10: the copy copies the spell's text, the
		// spliced text included, and the targets chosen for it.
		Spliced:      cloneSplicedTexts(item.Spliced),
		Modes:        append([]int(nil), item.Modes...),
		XValue:       item.XValue,
		Distribution: cloneDistributionLocked(item.Distribution),
		AltCost:      item.AltCost,
		AltCostLabel: item.AltCostLabel,
		// #2055, CR 707.10: the opponents named are a choice made as
		// the original was announced, and the copy keeps them.
		TargetChoosers: copyTargetChoosers(item.TargetChoosers),
		// #5771, CR 707.10: the mode is copied, and so is who chose it,
		// the "that player" of its text.
		ModeChooser: item.ModeChooser,
		SplitSecond: item.SplitSecond,
		// #3781, CR 707.10: what the original fixed as it was cast.
		CastValues: copyStringIntMap(item.CastValues),
		IsCopy:     true,
		Seq:        g.nextStackSeqLocked(),
	}
	// CantBeCountered is deliberately left empty too (ADR 0106 §4
	// decision 4): a mark is an EFFECT on the original object, not a
	// copiable value (CR 707.2), so a copy of a spell Vexing Shusher
	// marked, or of one that spent an Insist, can be countered. A
	// printed "This spell can't be countered" is copiable and still
	// reaches the copy, through the oracle ID the gate reads.
	//
	// CastFromZone is deliberately left empty. The copy was not cast
	// from anywhere (CR 707.10), so Wash Away's "target spell that
	// wasn't cast from its owner's hand" reads it as exactly that.
	//
	// Paid's MANA half is left at its zero value for the same reason,
	// and the zero value is a REAL answer rather than a gap (#761):
	// mana is not an object, so nothing was spent to cast the copy
	// (the Dawnglow Infusion ruling under CR 707.10). A copied Vexing
	// Bauble trigger counters the copy, a copied converge spell
	// converges for nothing, and both are correct.
	//
	// #664 is the one part of the record that DOES travel. CR 707.10
	// copies the choices made when the spell was cast, and "was it
	// kicked" is one of them — a copy of a kicked Rite of Replication
	// is kicked, the same way it keeps the modes and the X above.
	// Copied through paidWithOptionalCosts' output rather than the
	// wire list so a copy of a copy stays stable.
	if len(item.Paid.OptionalCosts) > 0 {
		meta.Paid.OptionalCosts = append([]int(nil), item.Paid.OptionalCosts...)
	}
	// #5428, CR 707.10: and the granted optional costs whose payoff is an
	// ability of the permanent the spell becomes (offspring from Zinnia,
	// Valley's Voice). The others (casualty, conspire, replicate) pay off
	// as the spell is CAST, which a copy is not, so they stay behind.
	meta.Paid.GrantedOptional = grantedOptionalWithEntryTrigger(item.Paid.GrantedOptional)
	// ADR 0089 §2: and so is "was the gift promised, and to whom" —
	// the gift cost is paid by that choice (CR 702.174a), and a copy
	// of a promised spell gives its gift to the same opponent.
	meta.Paid.GiftOpponent = item.Paid.GiftOpponent
	// #4646, CR 707.10: a copy of a sneaked spell copies the sneak cost
	// (AltCost above), and with it who the returned creature was
	// attacking, which the token it becomes attacks (sneak.go).
	meta.Paid.ReturnedAttacking = item.Paid.ReturnedAttacking
	// ADR 0100 §2: the either/or branch is one of the "additional or
	// alternative costs" CR 707.10 copies, and the discarded cards are
	// "objects used to pay its costs", which a copy reads off the
	// original — so a copied Grab the Prize asks about the card the
	// original discarded.
	meta.Paid.CostBranch = item.Paid.CostBranch
	// #5184: and whether that branch foraged.
	meta.Paid.Foraged = item.Paid.Foraged
	if len(item.Paid.Discarded) > 0 {
		meta.Paid.Discarded = append([]uuid.UUID(nil), item.Paid.Discarded...)
	}
	if len(item.Paid.Beheld) > 0 {
		meta.Paid.Beheld = append([]uuid.UUID(nil), item.Paid.Beheld...)
	}
	// #9430: and the creature type named with them, "a creature type you
	// control or reveal" being a choice made as the spell was cast.
	meta.Paid.BeholdType = item.Paid.BeholdType
	// ADR 0113 §1 (#2072): the permanents the original's cost sacrificed
	// are "objects used to pay its costs" too (CR 707.10), so a copied
	// Tend the Pests makes the original's number of Pests — its ruling
	// says so — and a copied Fling deals the original's damage. The
	// count travels with them: before this a copied Vicious Betrayal
	// read zero sacrifices, which was the copy forgetting a fact rather
	// than the copy paying nothing. Its own slice, so neither record can
	// reach the other's.
	meta.Paid.Sacrificed = item.Paid.Sacrificed
	if len(item.Paid.SacrificedObjects) > 0 {
		meta.Paid.SacrificedObjects = append([]ObjectRef(nil), item.Paid.SacrificedObjects...)
	}
	// #3402: and the permanents an exile-a-permanent additional cost took.
	if len(item.Paid.Exiled) > 0 {
		meta.Paid.Exiled = append([]uuid.UUID(nil), item.Paid.Exiled...)
	}
	// #9535: and the power each exiled card had in the graveyard.
	if len(item.Paid.ExiledPowers) > 0 {
		meta.Paid.ExiledPowers = append([]PaidExile(nil), item.Paid.ExiledPowers...)
	}
	if len(item.Paid.ExiledObjects) > 0 {
		meta.Paid.ExiledObjects = append([]ObjectRef(nil), item.Paid.ExiledObjects...)
	}
	// ADR 0135 §4: and the objects the original's alternative cost paid
	// with — a copied emerge spell reads the creature the original
	// sacrificed (CR 707.10).
	if len(item.Paid.AltCostObjects) > 0 {
		meta.Paid.AltCostObjects = append([]ObjectRef(nil), item.Paid.AltCostObjects...)
	}
	// #5688: and the permanents the original's own tap cost tapped, the
	// same "objects used to pay its costs": a copied Burn at the Stake
	// deals the original's damage, as its card file has always said. A
	// conspired one is the first spell copy that reads them.
	if len(item.Paid.TappedOthers) > 0 {
		meta.Paid.TappedOthers = append([]PaidTap(nil), item.Paid.TappedOthers...)
	}
	// #9430: and the object an additional cost chose or revealed, as
	// copiedPaidCost carries it for an ability: a copied Living Destiny
	// gains life for the card the original revealed. Its own slice, so the
	// exit hook rewrites each record by itself.
	if len(item.Paid.Chosen) > 0 {
		meta.Paid.Chosen = append([]PaidTap(nil), item.Paid.Chosen...)
	}
	g.StackMeta[copyCard.InstanceID] = meta
	g.recomputeSplitSecondLocked()

	// No EventCast: a copy is created, not cast. EventBecomesTarget
	// still fans out — the copy is a spell and the things it points
	// at have become the target of one (CR 115.3), which is what a
	// ward trigger or Monk Gyatso is watching for.
	g.emitBecameTargetLocked(controller, copyCard.InstanceID, copyCard.InstanceID, meta.Targets)

	// The copy is created, not cast (no EventCast), but "whenever you
	// cast or copy" watches for it (magecraft). After the targets event
	// so a ward trigger sorts first, as it does for a cast.
	g.EmitEvent(Event{
		Kind:   EventSpellCopied,
		Actor:  controller,
		Source: src.InstanceID,
		CardID: copyCard.InstanceID,
	})
}

// resolveCopyTargetsLocked is the submit half of the CR 707.10c
// re-target prompt, reached from ResolvePickTargets when the choice
// carries a copyFrame. The refs answer the walk's current step: they
// are put in that step's slots, the whole list is checked, and the
// walk goes on to the next step or, after the last, creates the copy
// on top of the stack.
//
// #1196: the check is the CR 115.7 one (retargetCheckLocked), not the
// announce gate. "You may choose new targets for the copy" is CR
// 707.10c, which says what CR 115.7d says for "choose new targets" —
// so a target the player LEFT ALONE may stay even if it has since
// become illegal, and the NUMBER of targets may not change.
// validateTargetsLocked had both backwards: it refused the first and
// allowed the second. What is still this file's own is the
// APPLICATION — a copy builds a new object rather than rewriting one,
// because its characteristics are a snapshot and the original may be
// gone.
//
// An answer is a SET of objects for the step (#2622): one that names a
// target the step already had keeps it in the slot it held, so leaving
// a target alone does not depend on the order the picks were listed
// in, and the rest fill the step's other slots in order.
//
// Caller must hold g.mu and must have located the choice at `idx`.
func (g *Game) resolveCopyTargetsLocked(idx int, cf *copyFrame, targets []TargetRef) error {
	for _, t := range targets {
		if t.Kind != TargetPlayer && t.Kind != TargetCard {
			return ErrInvalidParam
		}
	}
	pos := cf.stepRefs()
	if len(pos) == 0 || len(targets) != len(pos) {
		return ErrInvalidParam
	}
	st := cf.steps[cf.step]
	trial := append([]TargetRef(nil), cf.next...)
	kept := make([]bool, len(pos))
	var moved []TargetRef
	for _, t := range targets {
		t.Mode, t.Slot = st.Mode, st.Slot
		placed := false
		for j, p := range pos {
			if !kept[j] && cf.orig[p].Kind == t.Kind && cf.orig[p].ID == t.ID {
				trial[p], kept[j], placed = t, true, true
				break
			}
		}
		if !placed {
			moved = append(moved, t)
		}
	}
	for j, p := range pos {
		if !kept[j] {
			trial[p], moved = moved[0], moved[1:]
		}
	}
	// A SNAPSHOT, deliberately: the original spell can be countered
	// between the prompt and the answer, and the copy's
	// characteristics are the original's as they were (CR 707.10).
	// cf.src is the value copy the frame kept for exactly this — or,
	// for an ability whose source has left, the source's last-known
	// record (#1449).
	if !g.copyTargetsCanFinishLocked(g.copyTargetSourceLocked(cf), cf.steps, cf.orig, trial, cf.step+1) {
		if err := g.retargetCheckLocked(g.copyTargetSourceLocked(cf), cf.steps, cf.orig, trial, RetargetChooseNew); err != nil {
			return err
		}
		return ErrIllegalTarget
	}
	g.dequeueChoiceLocked(idx)
	cf.next = trial
	cf.step++
	if !g.queueCopyTargetStepLocked(cf) {
		g.runStateChecksLocked()
	}
	return nil
}

// resolvePermanentSpellCopyLocked is CR 608.3f: "if a copy of a
// spell is in a zone other than the stack, it ceases to exist … if
// the copy is of a permanent spell, it becomes a token as it
// resolves."
//
// Three things fall out of doing it this way rather than by pushing
// the copy onto the battlefield:
//
//   - No card-shaped object carrying the original's oracle ID ever
//     reaches the battlefield. A copy is not a card (CR 707.10), so a
//     bounce spell cannot turn it into a card in somebody's hand, and
//     the CR 704.5d existence check removes it from any zone but the
//     battlefield (token_existence.go) — both for free, off
//     `Card.IsToken`, because the template carries the Token
//     supertype.
//   - It is NOT a created token. CR 111.13: "The token is not
//     'created' for the purposes of any replacement effects or
//     triggered abilities that refer to creating a token", and CR
//     608.3f says the same for "any rules or effects". So no
//     RepEventCreateTokens window opens on it (Doubling Season,
//     Parallel Lives and Academy Manufactor never see it), and its
//     arrival is an EventZoneMove from no zone rather than an
//     EventTokenCreated, so no "whenever you create a token" trigger
//     and no tokens-created tally counts it (putSpellCopyTokenLocked;
//     #4994, ADR 0043's 2026-11-20 amendment). It still takes the
//     ordinary battlefield entry: enters-tapped, enters-with-counters,
//     `fireETBHookLocked`, EventETB and a resumable pause included.
//   - The copy's own modifications ride along. The token is a copy of
//     the SPELL, and the spell on the stack already carries whatever
//     its "except" clause said (Double Major's "it isn't legendary"),
//     because CopySpellForEffect wrote those values into it when the
//     copy was created.
//
// The copy leaves the stack FIRST. The token's entry can pause on a CR
// 616 ordering prompt, and a copy still sitting on the stack whose
// StackMeta the resolver has already deleted is an object nothing can
// resolve.
//
// Caller must hold g.mu.
func (g *Game) resolvePermanentSpellCopyLocked(top Card, item *StackItem) error {
	// ADR 0104 (CR 400.7a, CR 110.2b): a copy whose control was
	// changed on the stack keeps that change as the token it becomes.
	// The copy's object is gone before the token exists, so the
	// records are copied out here and re-pinned in the creation's
	// continuation; the originals end with the stack object. #4361 S12
	// (owner decision D6): the copies ride the tail as data
	// (KeyedTail.Records), so a creation that stops on a CR 616 prompt
	// is a restore point whether or not the control changed.
	controlRecords := g.spellControlRecordsLocked(top.InstanceID, top.ObjectEpoch)
	controlBase := item.BaseController
	// #7650, CR 614.12: a token that would have no abilities has no
	// "enters with X counters" of its own. Asked while the copy is still
	// on the stack for the look-ahead to find.
	wasCast := item.WasCast()
	castCounters := spellCopyCastEntryCounters(top, item)
	castDoors := castDoorsOf(top, item)
	if wasCast {
		// CR 707.12: a copy that was cast is a spell like any other, so
		// everything a cast card's entry is seeded with is counted here,
		// by the same function: its own clauses, off its own payment,
		// and the marks and promises that name a spell that was cast.
		seed := &ReplacementEvent{
			Kind: RepEventMove, CardID: top.InstanceID, OldZone: ZoneStack, NewZone: ZoneBattlefield, Actor: item.Controller,
		}
		g.applyCastEntryCountersLocked(seed, top, item)
		castCounters = seed.EntersWithCounters
	} else if len(castCounters) > 0 && g.entryLookAheadLocked(&ReplacementEvent{
		Kind: RepEventMove, CardID: top.InstanceID, NewZone: ZoneBattlefield, Actor: item.Controller,
	}).ownRemoved {
		castCounters = nil
	}
	g.ceaseToExistLocked(top.InstanceID)
	tmpl := tokenCopyOfSpell(top)
	// CR 707.10b / CR 400.7d: the optional additional costs the copy
	// "paid" travel onto the permanent it becomes, exactly as they do
	// on the ordinary permanent-resolution branch — a Double Major on
	// a KICKED Wolfbriar Elemental makes a token that counts the
	// kicks. This is NOT a copiable value and deliberately not on
	// PrintedValues: it is cast-time state stamped at entry, and
	// #988's createSpellCopyLocked is what put it on the copy's item
	// in the first place. mintTokenLocked does not clear it, so the
	// template is the right place to carry it.
	if len(item.Paid.OptionalCosts) > 0 {
		tmpl.Provenance.OptionalCosts = append([]int(nil), item.Paid.OptionalCosts...)
	}
	tmpl.Provenance.GiftOpponent = item.Paid.GiftOpponent
	// #5428: and the granted costs whose payoff is the permanent's own
	// enters trigger (grantedEntryTriggersFor reads them off the token).
	tmpl.Provenance.GrantedOptional = grantedOptionalWithEntryTrigger(item.Paid.GrantedOptional)
	// #4673, CR 707.10, CR 107.3m: and so does X. The copy copied the
	// X chosen for the spell (createSpellCopyLocked), so the token is a
	// permanent whose spell had that X: an enters trigger that reads it
	// (CastX), and The Ruinous Wrecking Crew's "choose up to X", see the
	// same value the original does, not 0.
	tmpl.Provenance.X = item.XValue
	// #9430, CR 707.10, CR 400.7d: and the alternative cost, with the
	// objects that paid it, so "if its spectacle cost was paid" and "the
	// sacrificed creature" answer for the token. The copy wasn't cast, so
	// the token has no FromZone and no Caster, and a clause that says "was
	// cast" asks CastProvenance.WasCast as well. Escape is the one cost
	// left out: "escaped" itself means cast from a graveyard (CR 702.138b).
	if item.AltCost != AltCostKeyEscape {
		tmpl.Provenance.AltCost = item.AltCost
		tmpl.Provenance.AltCostObjects = append([]ObjectRef(nil), item.Paid.AltCostObjects...)
	}
	// A copy of an AURA spell enters attached to the object or player
	// it targets (CR 303.4f, CR 707.10): the same attach a resolving
	// Aura card gets in attachResolvedAuraLocked. The token is created
	// with no host, so without this the CR 704.5m check would put it
	// straight into the graveyard and a storm or Fork on an Aura would
	// do nothing. Done in the creation's continuation — before the
	// state-based actions run, and after a pause on a CR 616 prompt —
	// and from a copy of the targets, so nothing captured is the live
	// stack item.
	targets := append([]TargetRef(nil), item.Targets...)
	// ADR 0141, CR 702.103c: a copy of a bestowed Aura spell is a
	// bestowed Aura spell, and the token it becomes a bestowed Aura,
	// attached the same way. Bestowed is not a copiable value, so the
	// template does not carry it; the copy's stack card does.
	bestowed := top.Bestowed
	// #3158: the copy NAMES its host, so the token enters attached to it
	// rather than being asked CR 303.4f's question (aura_host.go). A
	// bestowed copy is a creature card until it is seeded in the tail,
	// which the entry does not see as an Aura, so it keeps the attach
	// after.
	var entry TokenEntryOptions
	if host, ok := singleAuraHost(targets); ok && !bestowed && !wasCast && tmpl.IsAura() {
		entry.AttachedTo = host
	}
	// "It enters tapped" from a permission or a mark on the spell.
	entry.Tapped = item.EntersTapped
	// #4673, CR 614.1c: the copy's own "enters with X counters" clauses,
	// counted off the copy's announcement as the ordinary permanent
	// branch counts them (applyCastEntryCountersLocked). A token's entry
	// has no stack item to read, so the counters ride the group as data
	// and go through the same CR 614 counter window (Doubling Season).
	entry.Counters = castCounters
	// CR 707.10, CR 702.190b: a copy of a sneaked permanent spell copied
	// the sneak cost, so its token enters tapped and attacking the
	// original's defender (sneak.go). Data on the group, so a creation
	// paused on a CR 616 prompt is still a restore point.
	sneakAttacking := applySneakCopyEntry(&entry, tmpl, item)
	grp := TokenGroup{Template: tmpl, Count: 1, Entry: entry, Attacking: sneakAttacking}
	// #4253 slice 6: the rest is data: the targets ride the asking item,
	// the two flags ride N. A creation that stops on a CR 616 prompt is
	// then a restore point.
	n := 0
	if bestowed {
		n |= spellCopyTokenBestowed
	}
	if entry.AttachedTo.Kind == "" && (bestowed || !wasCast) {
		// A cast copy's Aura is attached as a cast Aura's is, off the item
		// its entry carries (announceEntryLocked).
		n |= spellCopyTokenAttachResolved
	}
	tail := KeyedTail{
		Ref: spellCopyTokenRef, Player: item.Controller, Source: item.SourceCardID, N: n, Asked: NewAskedItem(item),
	}
	if len(controlRecords) > 0 {
		// #4361 S12: the control records and the base controller the
		// token is stamped with. A key of its own, so a binary from
		// before it refuses the file rather than restoring a token that
		// silently goes back to the copy's first controller.
		tail.Ref = spellCopyTokenControlRef
		tail.Records = controlRecords
		if controlBase != uuid.Nil {
			tail.Carry = []uuid.UUID{controlBase}
		}
	}
	// #4783, CR 707.10: the copy copied the alternative cost the original
	// was cast for, so the token gets the entry riders that cost attaches
	// to "the permanent this spell becomes": evoke's sacrifice (CR
	// 702.74a), dash's haste and return (CR 702.109a), blitz's haste, draw
	// and sacrifice (CR 702.152a), warp's exile (CR 702.185a). They run
	// once the token has entered, as they do for a cast permanent
	// (queueAltCostEntryTriggerLocked), from a tail of their own chained
	// after this one, so a binary that does not know it refuses the file
	// rather than restoring a token without them.
	//
	// Escape is deliberately absent. "Escaped" means the spell was CAST
	// from a graveyard with an escape ability (CR 702.138b), and a copy of
	// a spell isn't cast (CR 707.10), so the token neither escaped nor
	// gets the "escapes with" counters (CR 702.138c).
	//
	// A copy that WAS cast (CR 707.12) has its riders run by the entry
	// itself, off the item it carries (runEntryHooksLocked).
	if !wasCast && altCostHasEntryRider(tmpl, item) {
		tail.Next = &KeyedTail{Ref: spellCopyTokenAltCostRef, Player: item.Controller, Source: item.SourceCardID, Word: item.AltCost}
	}
	if wasCast {
		return g.putSpellCopyTokenLocked(grp, item.Controller, item.SourceCardID, tail, item, castDoors)
	}
	return g.putSpellCopyTokenLocked(grp, item.Controller, item.SourceCardID, tail, nil, castDoors)
}

// putSpellCopyTokenLocked puts the one token a resolving copy of a
// permanent spell becomes onto the battlefield (CR 608.3f, CR 707.10f).
//
// It is the creation path with the creation taken out. CR 111.13: "The
// token is not 'created' for the purposes of any replacement effects or
// triggered abilities that refer to creating a token." So no
// RepEventCreateTokens window opens (#4994): the group is minted as it
// stands, one token, and entered through the staged entry a created
// token takes (enterStagedTokensLocked), on a run marked NotCreated, so
// its arrival is announced as a move from no zone rather than as a
// creation (announceEntryLocked). Everything about the token ENTERING
// still happens: the CR 614 entry window (enters tapped, enters with
// counters), the enters triggers, and a pause on a CR 616 prompt there,
// which is a restore point because the rest rides the run as data.
//
// `then` runs with the token's ID once it has landed, or with none when
// its entry was replaced away.
//
// `cast` is the copy's own item when the copy was CAST (CR 707.12), and nil
// for a copy put onto the stack (CR 707.10). It rides the entry event as a
// resolving card's does, across a pause too, so the entry window's readers
// ("a creature you cast from exile", "the mana spent to cast it") and the
// permanent's cast record (CR 400.7d, "if you cast it") see a spell that was
// cast. `doors` is the Room door its cast half unlocks (CR 709.5d).
//
// Caller must hold g.mu.
func (g *Game) putSpellCopyTokenLocked(grp TokenGroup, controller, source uuid.UUID, then KeyedTail, cast *StackItem, doors DoorMask) error {
	tok := g.mintTokenLocked(grp, controller)
	// CR 508.4a, as applyResolvedTokenCreationLocked does for a created
	// token: a sneaked copy's token enters attacking what the original's
	// returned creature attacked, unless that can no longer be attacked.
	if grp.Attacking != uuid.Nil && g.classifyAttackTargetLocked(grp.Attacking) != AttackTargetNone {
		tok.AttackingTarget = grp.Attacking
	}
	g.enteringTokens = append(g.enteringTokens, tok)
	run := &tokenEntryRun{
		Rest:       []tokenEntryStep{{ID: tok.InstanceID, Entry: snapshotTokenEntry(grp.Entry)}},
		Source:     source,
		Then:       snapshotKeyedTail(then),
		NotCreated: true,
	}
	ev := createdTokenEntryEvent(tok, grp.Entry, source)
	ev.stackItem = cast
	ev.EntersUnlocked = doors
	return g.enterStagedTokenEventLocked(run, run.Rest, ev)
}

// altCostHasEntryRider reports whether `item` was cast for (or is a copy
// of a spell cast for) an alternative cost of `card`'s catalog row that
// attaches a clause to the permanent's entry: the clauses
// queueAltCostEntryTriggerLocked applies. Nil-safe.
func altCostHasEntryRider(card Card, item *StackItem) bool {
	if item == nil || item.AltCost == "" {
		return false
	}
	// #5428: a granted evoke has no row on the card; its sacrifice is read
	// off the key (queueAltCostEntryTriggerLocked).
	// #5667: so has a granted blitz.
	if item.AltCost == GrantedAltCostEvoke || item.AltCost == GrantedAltCostBlitz || item.AltCost == GrantedAltCostBlitzFixed {
		return true
	}
	alt := AlternativeCostByKey(CatalogKey(card), item.AltCost)
	return alt != nil && (alt.SacrificeOnEntry || alt.Dash || alt.Blitz || alt.WarpExile)
}

// spellCopyTokenAltCostRef is the spell-copy token tail's Next when the
// copy was of a spell cast for an alternative cost with entry riders
// (#4783): Word is the alternative cost's key, Player the copy's
// controller, and the outcome's IDs the tokens the copy became. An on-disk
// key: never renamed, never reused. Assigned in init: a var initialiser
// would be an initialisation cycle through the trigger harvest back to
// resolvePermanentSpellCopyLocked, the shape dashReturnBody's comment
// explains.
var spellCopyTokenAltCostRef TailRef

func init() {
	spellCopyTokenAltCostRef = RegisterTail("engine/spell-copy-token-alt-cost", runSpellCopyTokenAltCostTail)
}

// runSpellCopyTokenAltCostTail applies the alternative cost's entry riders
// to each token that is on the battlefield, through the same
// queueAltCostEntryTriggerLocked a cast permanent's entry runs.
func runSpellCopyTokenAltCostTail(g *Game, o TailOutcome) error {
	item := &StackItem{AltCost: o.Tail.Word, Controller: o.Tail.Player}
	for _, id := range o.IDs {
		if tok := findBattlefieldCard(g, id); tok != nil {
			g.queueAltCostEntryTriggerLocked(*tok, item)
		}
	}
	return nil
}

// spellCopyCastEntryCounters is the counters a copy of a permanent spell's
// own cast-read "enters with counters" text gives the token it becomes, or nil.
// Its EntryCountersFromCast clauses (#4673) read the copy's item through
// castCountsFor, the one reader of a resolving announcement: the X and the
// optional costs the copy copied (CR 707.10), and no mana, since none was spent
// to cast a copy. The mana-based seeds applyCastEntryCountersLocked also runs
// (spend riders, sunburst, a promise) are zero for a copy for that reason.
//
// An alternative cost is copied as well, so a copy of a spell cast for its
// impending cost enters with the time counters (CR 702.176a). Not escape: a copy
// that wasn't cast didn't escape (CR 702.138b).
func spellCopyCastEntryCounters(card Card, item *StackItem) map[string]int {
	if item == nil {
		return nil
	}
	counters := map[string]int{}
	if clauses := EntersWithCountersFromCastFor(CatalogKey(card)); len(clauses) > 0 {
		cast := castCountsFor(card, item)
		for _, clause := range clauses {
			if clause.Count == nil {
				continue
			}
			if n := clause.Count(cast); n > 0 {
				counters[clause.Kind] += n
			}
		}
	}
	if item.AltCost != AltCostKeyEscape {
		if alt := AlternativeCostByKey(CatalogKey(card), item.AltCost); alt != nil && alt.EntersWithCounterName != "" && alt.EntersWithCounterCount > 0 {
			counters[alt.EntersWithCounterName] += alt.EntersWithCounterCount
		}
	}
	if len(counters) == 0 {
		return nil
	}
	return counters
}

// The two flags a spellCopyTokenRef tail carries in N.
const (
	// spellCopyTokenBestowed: the copy is a bestowed Aura spell (CR 702.103c),
	// so the token it becomes is seeded as a bestowed Aura.
	spellCopyTokenBestowed = 1 << iota
	// spellCopyTokenAttachResolved: the token enters with no named host, so it
	// is attached the way a resolving Aura is (attachResolvedAuraLocked).
	spellCopyTokenAttachResolved
)

// spellCopyTokenRef is resolvePermanentSpellCopyLocked's continuation as a
// registered tail (#4253 slice 6), for a copy whose control was never
// changed: seed a bestowed copy, attach a copy of an Aura spell to the
// object it targeted. The copy's targets ride the asking item. An on-disk
// key: never renamed, never reused.
var spellCopyTokenRef = RegisterTail("engine/spell-copy-token", runSpellCopyTokenTail)

// spellCopyTokenControlRef is spellCopyTokenRef for a copy whose control
// was changed on the stack (ADR 0104, #4361 S12): the tail's Records are
// the copy's control records, re-pinned onto each token, and Carry[0],
// when present, is the base controller the token is stamped with (CR
// 110.2b). An on-disk key: never renamed, never reused.
var spellCopyTokenControlRef = RegisterTail("engine/spell-copy-token-control", runSpellCopyTokenTail)

// runSpellCopyTokenTail is the body both spell-copy token keys run.
func runSpellCopyTokenTail(g *Game, o TailOutcome) error {
	var targets []TargetRef
	if o.Tail.Asked != nil {
		targets = copyTargetRefs(o.Tail.Asked.Targets)
	}
	var base uuid.UUID
	if len(o.Tail.Carry) > 0 {
		base = o.Tail.Carry[0]
	}
	for _, id := range o.IDs {
		if o.Tail.N&spellCopyTokenBestowed != 0 {
			g.seedBestowedEntryLocked(id, nil)
		}
		if o.Tail.N&spellCopyTokenAttachResolved != 0 {
			g.attachResolvedAuraLocked(id, &StackItem{Targets: targets})
		}
		g.adoptSpellControlLocked(o.Tail.Records, id, base)
	}
	// #4783: the alternative cost's entry riders, after the control
	// records, so they see the token under the controller it ends with.
	if o.Tail.Next != nil {
		return g.runKeyedTailLocked(*o.Tail.Next, o.IDs, 0)
	}
	return nil
}

// tokenCopyOfSpell builds the token template a resolving copy of a
// permanent spell becomes: the spell's copiable values (CR 707.2),
// plus the Token supertype.
//
// The face is settled first, for the same reason the ordinary
// permanent-resolution branch settles it (ADR 0034): an MDFC or a
// transform card resolves as the face that was cast, and an adventure
// resolves front-up. Copying Layout and Faces across is CR 707.10g —
// a copy of a double-faced permanent spell is double-faced too.
//
// The card-carried ability slices come across for the same reason
// applyCopy carries them: they are the only source of truth when the
// thing being copied is itself a token.
func tokenCopyOfSpell(src Card) Card {
	src.SetFace(faceOnResolve(src.Layout, src.ActiveFace))
	v := CopiableValuesOf(src)
	v.MakeToken()
	var tok Card
	tok.setPrintedValues(v)
	tok.ManaAbilities = append([]ManaAbilityShape(nil), src.ManaAbilities...)
	tok.ActivatedAbilities = append([]ActivatedAbilityShape(nil), src.ActivatedAbilities...)
	return tok
}

// ceaseToExistLocked removes a resolved or countered COPY from the
// stack without sending it anywhere (CR 707.10 — a copy is not a
// card, so it has no owner's graveyard to go to).
//
// Emits an EventZoneMove with an empty NewZone so the client's stack
// view drops the item and the event log shows what happened; nothing
// in the engine watches for a move to nowhere, which is the point.
//
// Caller must hold g.mu.
func (g *Game) ceaseToExistLocked(cardID uuid.UUID) {
	if g.Stack == nil {
		return
	}
	// #7596: read before the copy goes, as a token's is.
	names := g.spellCopyNamesLocked(cardID)
	if _, err := g.Stack.Remove(cardID); err != nil {
		// Already gone — a copy that was countered and cleaned up by
		// some other path. Nothing to do, and not an error: "it no
		// longer exists" is the postcondition either way.
		return
	}
	g.EmitEvent(Event{
		Kind:        EventZoneMove,
		CardID:      cardID,
		OldZone:     ZoneStack,
		PublicNames: names,
	})
}

// stackCopyLocked reports whether the object `cardID` on the stack is
// a COPY of a spell (StackItem.IsCopy) — whether it is still waiting on
// the stack (StackMeta) or is the item currently resolving, whose meta
// the resolver has already taken out of StackMeta while the card is
// still standing on the stack (#920's slot). The second case is a copy
// whose own effect moves it ("shuffle this spell into its owner's
// library"): it leaves the stack by the same route a counterspell
// uses, and it is no more a card for having done it itself.
//
// Caller must hold g.mu.
func (g *Game) stackCopyLocked(cardID uuid.UUID) bool {
	if item, ok := g.StackMeta[cardID]; ok && item != nil {
		return item.IsCopy
	}
	_, item, ok := g.resolvingSpellLocked(cardID)
	return ok && item.IsCopy
}

// spellCopyLeavesStackLocked is the exit route's answer for a COPY of a
// spell (#1340): countered, returned to hand, exiled, tucked, or moved
// by hand in the sandbox, it goes nowhere. CR 707.10a: "If a copy of a
// spell is in a zone other than the stack, it ceases to exist"; CR
// 704.5e says the same as a state-based action. The engine never lets
// the copy reach the other zone at all, rather than landing it there
// and sweeping it a beat later, because nothing may observe it in
// between — a copy is not a card, so no "put into a graveyard from
// anywhere" trigger, no Tarmogoyf, no Regrowth and no flashback may
// ever see it.
//
// What it owes is the route's EVENT, minus the landing:
//
//   - a counterspell still COUNTERED it, so a Countered route emits
//     EventCounterSpell exactly as it does for a card (CR 701.6a — the
//     counter happened; only the destination is missing), and every
//     "whenever a spell is countered" watcher sees it;
//   - every other route emits the ceasing-to-exist shape
//     ceaseToExistLocked and prepareCopyCeasesLocked already use: an
//     EventZoneMove out of the stack with NO NewZone. Never a move to a
//     graveyard, a hand or exile — the copy was never there.
//
// The stack record goes with it, as it does on every stack exit
// (#1318). The last-known record has already been taken by the caller
// (routeCardToZoneLocked), so a copy that is countered can itself still
// be copied from last-known information by an effect that names it
// (CR 608.2h).
//
// Caller must hold g.mu.
func (g *Game) spellCopyLeavesStackLocked(cardID uuid.UUID, r zoneRoute) {
	if g.Stack == nil {
		return
	}
	names := g.spellCopyNamesLocked(cardID)
	if _, err := g.Stack.Remove(cardID); err != nil {
		return
	}
	if _, ok := g.StackMeta[cardID]; ok {
		delete(g.StackMeta, cardID)
		g.recomputeSplitSecondLocked()
	}
	var out Event
	if r.Countered {
		out = Event{Kind: EventCounterSpell, Target: cardID, CardID: cardID}
	} else {
		out = Event{
			Kind:    EventZoneMove,
			Actor:   r.Actor,
			Source:  r.Source,
			CardID:  cardID,
			OldZone: ZoneStack,
		}
	}
	out.PublicNames = names
	r.Cause.stampCause(&out)
	if r.Countered {
		g.stampCounterSourceLocked(&out, r.Cause.Item)
	}
	g.EmitEvent(out)
	// The two prunes every landed exit runs: a prompt that still offers
	// the copy as a candidate, or asks about another move of it, is
	// asking about an object that no longer exists.
	g.pruneCardSetChoicesLocked()
	g.pruneStaleZoneChangeChoicesLocked()
}
