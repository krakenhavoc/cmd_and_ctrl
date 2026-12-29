package game

import (
	"errors"
	"slices"

	"github.com/google/uuid"
)

// damage_tail.go is the single answer to "what still has to happen once
// the CR 614 replacement pipeline has settled a damage event?", and it
// exists for the same reason permanent_damage.go does: the answer used
// to be written out once per entry point, and one of those copies was
// wrong.
//
// Issue #694: six call sites build a RepEventDamage, run
// applyReplacementsLocked, and then finish the job inline. When two or
// more replacements apply, the pipeline returns errReplacementPending
// and every one of those six returns early — the damage lands later,
// from the CR 616 resume in applyResolvedReplacementEventLocked. That
// resume was a seventh copy of the tail, cloned from the oldest and
// simplest entry point (the manual MarkDamage sandbox verb): it marked
// DamageMarked on a battlefield card and returned ErrCardNotFound for
// anything else. So ordering two damage replacements silently dropped
// the player's life loss, the CR 120.3 planeswalker/battle split,
// deathtouch, lifelink and commander damage — a Lightning Bolt aimed at
// an opponent under Torbran + Angrath's Marauders changed nobody's life
// total, and the action came back as an error with the prompt already
// dequeued.
//
// The fix is the one #529 used for zone moves: the event carries its
// own tail, and there is exactly one implementation of it. Each entry
// point fills in a damageTail before it calls the pipeline, then calls
// applyResolvedDamageLocked with the settled event — and so does the
// resume. A paused damage event now ends where an unpaused one would.
//
// THE TAIL IS A SNAPSHOT, ON PURPOSE. Deathtouch, lifelink, the actor
// and "is this source a commander" are read off the source when the
// event is CREATED, not when the damage lands. Before #694 the two
// non-frame combat paths read them afterwards, which is fine when
// nothing pauses and wrong when something does: a CR 616 prompt in the
// middle of the combat damage step is answered after the blockers'
// damage has already been applied and swept by SBAs, so the attacker
// whose lifelink and deathtouch are being asked about may be in a
// graveyard by then. The two DamageAssignmentFrame paths already
// snapshotted for exactly this reason (see DamageAssignmentFrame); the
// tail generalises it to all of them.
//
// WHAT THE TAIL DELIBERATELY DOES NOT DO. It never runs state-based
// actions. The combat paths must not — all combat damage is dealt
// simultaneously and the sweep belongs after the whole step (CR 510.2)
// — and the effect paths get theirs from the resolution bookend around
// resolveTopOfStackLocked. The two callers that owe a sweep
// (markDamageWithKind, and the CR 616 resume, which is an action
// boundary like every other Resolve* handler) run it themselves.
//
// THE SECOND HALF OF THE TAIL: WHAT THE EVENT OWES ITS CALLER (#807).
// Everything above is what the ENGINE still owes a settled damage
// event. `damageTail.keyed` (and a keyed Each walk's `each`) is the
// other half, and it is the same idea life_tail.go's lifeTail carries:
// the rest of the EFFECT that asked for the damage, run with the amount
// that actually landed. It is data (#4253, #4361 S8): the closure form,
// `damageTail.then`, is gone.
//
// "This creature deals 1 damage to each opponent. You gain life equal
// to the damage dealt this way" (Creeping Bloodsucker) used to read
// each opponent's life total back on the line after dealing the
// damage. A damage event runs the CR 614 window, so it can pause on a
// CR 616 ordering prompt when two DIFFERENT damage replacements apply
// to one target — and then the read-back happens before the prompt is
// answered, that opponent counts as having taken nothing, and the gain
// is short by everything they took. Exactly #793's bug with
// DealDamageToPlayerForEffect in place of ChangePlayerLifeForEffect.
//
// So damage gets the same public continuation life got:
// DealDamageToPlayerKeyedForEffect / DealDamageToCreatureKeyedForEffect
// for one target, DealDamageEachKeyedForEffect for the batch, and
// runDamageTailLocked is the one place the continuation runs. Card authors learn
// `...ThenForEffect` once and it means the same thing on both sides.

// damageTailKind selects which shape of tail a settled damage event
// gets. It is about the TARGET and the entry point's contract, not
// about combat: whether the damage is combat damage is a separate
// flag, because both a player and a permanent can take either kind.
type damageTailKind uint8

const (
	// damageTailManualMark is the MarkDamage / MarkCombatDamage
	// sandbox verb: a signed delta written straight onto
	// Card.DamageMarked and clamped at zero, with no CR 120.3 split
	// and no combat riders. It is the sandbox's "fix the board by
	// hand" affordance, not a rules path, and it is the shape the
	// pre-#694 resume applied to every damage event.
	damageTailManualMark damageTailKind = iota

	// damageTailPermanent is damage to a battlefield permanent,
	// applied through the CR 120.3 split in
	// applyDamageToPermanentLocked.
	damageTailPermanent

	// damageTailPlayer is damage to a player: life loss, plus the
	// CR 903.10a commander-damage tally when the source is a
	// commander dealing combat damage.
	damageTailPlayer
)

// damageTail is the post-replacement half of a damage event — the part
// that runs once the CR 614 pipeline has settled the amount. Unexported
// engine plumbing: the catalog never sets or reads it, it just sees the
// ReplacementEvent fields.
//
// Everything on it except kind and combat is a snapshot of the damage
// SOURCE taken at event-creation time. See the file comment for why.
type damageTail struct {
	kind damageTailKind

	// combat marks this as combat damage (CR 510). Sets Combat on the
	// emitted EventDealDamage so "deals combat damage" triggers see
	// it, and gates the commander-damage tally.
	combat bool

	// combatStep is the combat damage step the event was created in —
	// CombatStepFirstStrike, CombatStepRegular, or "" when no
	// first-strike pass ran (#187, ADR 0053 Decision 1). Copied onto
	// Event.CombatStep by emitDealDamageLocked. Riding the tail rather
	// than being read off the game when the damage lands is what keeps
	// it right across a pause: a CR 616 ordering prompt resumes with
	// the tag it was created with, and there is no Game field that a
	// finished pass could leave stale.
	combatStep string

	// actor is the player the emitted event is attributed to — the
	// controller of the damage source. uuid.Nil leaves Actor unset,
	// which is what the non-combat effect paths have always done.
	actor uuid.UUID

	// sourceLKI is the damage source's characteristics at
	// event-creation time, copied onto ReplacementEvent.SourceLKI by
	// damageThroughReplacementsLocked. CR 702.16e reads it; see the
	// field's doc on ReplacementEvent for why a DamageSource lookup
	// cannot answer the same question. #662.
	sourceLKI *Characteristic

	// deathtouch marks the target as destroyed-at-the-next-sweep
	// (Card.MarkedLethalByDeathtouch, read by the CR 704.5h SBA).
	// CR 702.2b is the rule: "a creature with toughness greater than
	// 0 that's been dealt damage by a source with deathtouch since
	// the last time state-based actions were checked is destroyed" —
	// no mention of combat, which is why every entry point sets it
	// from the source since #711, not just the combat ones.
	// (CR 702.2c is the separate, combat-only half about what counts
	// as lethal when ASSIGNING combat damage.)
	deathtouch bool

	// lifelinkTo is the player CR 702.15b credits with life equal to
	// the damage dealt — the source's controller. uuid.Nil means the
	// source has no lifelink, or is not a permanent at all (a spell,
	// an emblem, an absent source) and so has no keywords to read.
	// Set on every path since #711, for the same reason as
	// deathtouch above.
	lifelinkTo uuid.UUID

	// commanderSource is the instance ID the CR 903.10a 21-damage
	// tally is keyed under, set only when the source is a commander.
	// uuid.Nil means "not a commander", so no tally. Keyed by instance
	// ID rather than looked up at landing time because a partner pair
	// runs two independent clocks (#77) and because the commander may
	// have died to blocker damage before a paused event resumes.
	commanderSource uuid.UUID

	// result is what the source's infect, wither and toxic make of
	// its damage (ADR 0056 Decision 2, CR 120.3b / 120.3d / 120.3g):
	// -1/-1 counters on a creature, poison on a player, and toxic's
	// extra poison on combat damage to a player. Snapshotted with
	// deathtouch and lifelink, by the same readers, for the same
	// died-before-the-prompt-was-answered reason.
	result DamageResultSource

	// controller is the source's controller: the player CR 120.3b and
	// CR 120.3d say PUTS the -1/-1 counters and GIVES the poison. It
	// rides the counter event as CounterPlacer, which is what
	// Vorinclex, Lae'zel and Doubling Season read.
	//
	// Separate from actor on purpose (ADR 0056 Decision 2): actor is
	// what EventDealDamage is attributed to, and the non-combat paths
	// have always left it unset — a log decision this does not change.
	// The placer is a rules fact every path needs. uuid.Nil means the
	// source's controller is unknown (a source the engine cannot see),
	// and a "you put" replacement then falls back to its heuristic.
	controller uuid.UUID

	// marks are the damage instruction's own CR 615.12 riders — "the
	// damage can't be prevented" (Combust, Banefire with X of 5 or
	// more) and Lava Burst's "or dealt instead to another permanent or
	// player" — stamped by the entry point that dealt it
	// (DealMarkedDamageForEffect). Transient: the event's, and never
	// captured (ADR 0107 §5).
	marks DamageMarks

	// sourceUnpreventable is the damage source's own static "damage
	// that would be dealt by this creature can't be prevented"
	// (Excruciator), read once as the event is opened, from the
	// source's last-known information when it has left
	// (sourceDamageCantBePreventedLocked). Snapshotted with the source's
	// other traits, for their reason: a paused event resumes after the
	// source may have died.
	sourceUnpreventable bool
	sourceChecked       bool

	// endsInstance marks the event whose terminal outcome ends its
	// damage instance (ADR 0108 PR 0): a single damage instruction that
	// took an instance of its own. runDamageTailLocked ends it, before the
	// caller's continuation, so the follow-ups owed for it run first
	// (CR 615.5) and anything the continuation deals is a new instance.
	// Cleared through the pointer as it runs, like `keyed`.
	endsInstance bool

	// released marks an event rebuilt from a staged one (divide_shield.go,
	// ADR 0108 §7): it was collected once so a charged shield could be
	// divided, and is dealt now, never staged again.
	released bool

	// redirected is the damage charged redirections split off this event
	// (ADR 0108 §9, redirect_damage.go): "the next 2 damage … is dealt to
	// any target instead" meeting 5 leaves 3 here and carries 2 to be
	// dealt to the destination as their own event when this one ends,
	// with what was already applied to it (CR 614.5). Set inside the
	// CR 614 window, so an event is never staged with any; cleared
	// through the pointer as the parts are dealt, like `keyed`.
	redirected []redirectedDamage

	// keyed is the CALLER's half of the tail (#807, #4253,
	// damage_keyed.go): the rest of the effect that asked for the damage,
	// a registered tail told the target as TailOutcome.IDs and the
	// damage that ACTUALLY landed as its Amount, once the CR 614 window
	// has settled it. The exact sibling of lifeTail's, and set by the
	// same kind of entry point: the catalog never builds a damageTail,
	// it hands a tail to one of the ...KeyedForEffect forms.
	//
	// The amount is non-negative, and 0 when nothing landed: fully
	// prevented, replaced away under CR 614.10, or the target gone
	// between the prompt and the answer. The continuation is told either
	// way, because a batch adding up "the damage dealt this way" must not
	// stall on the leg that dealt nothing.
	//
	// Zero on every engine-internal path: combat damage, the manual
	// sandbox mark and every fire-and-forget catalog deal owe their
	// caller nothing. Cleared through the pointer as it runs, so a
	// continuation that re-enters the pipeline on the same event cannot
	// run itself twice. The closure form, `then`, is gone (#4361 S8).
	keyed KeyedTail

	// each is the rest of a keyed Each walk this event is one leg of
	// (#4253, damage_each_keyed.go): the recipients still to be dealt
	// damage, the running total and the walk's own tail, as data. Never
	// set together with `keyed`. Cleared through the pointer as it runs,
	// as `keyed` is; the run itself is never written after it is built,
	// so an undo copy of the tail may share it.
	each *damageEachRun
}

// combatDamageTailLocked snapshots a live battlefield source into a
// combat damage tail. Used by the two combat paths that have a real
// source card in front of them; the DamageAssignmentFrame paths build
// their tail from the frame instead, because the frame already IS this
// snapshot, taken before the prompt was queued.
//
// step is the pass's Event.CombatStep value ("" when no first-strike
// pass ran). It is an argument, not something read off the game, so no
// value can outlive the pass that set it.
//
// Caller must hold g.mu.
func (g *Game) combatDamageTailLocked(kind damageTailKind, sourceID uuid.UUID, step string) *damageTail {
	t := &damageTail{kind: kind, combat: true, combatStep: step}
	t.sourceLKI = g.damageSourceLKILocked(sourceID)
	src := findBattlefieldCard(g, sourceID)
	if src == nil {
		return t
	}
	t.actor = src.Controller
	t.adoptSourceTraits(damageSourceTraitsOfCard(src), src.Controller)
	if src.IsCommander {
		t.commanderSource = src.InstanceID
	}
	return t
}

// damageSourceTraits is every keyword of a damage source the tail
// snapshots: the two riders (CR 702.2b deathtouch, CR 702.15b
// lifelink) and the three results (ADR 0056). One struct, filled by
// one of two readers below that differ only in what they are handed —
// a card, or a departed object's last-known ability list — so the
// keywords can never be read one way for the riders and another way
// for the results (the #711 lesson: two readers drift).
type damageSourceTraits struct {
	deathtouch bool
	lifelink   bool
	result     DamageResultSource
}

// damageSourceTraitsOfCard reads the traits off a source card in
// whatever zone holds it: Effective() on the battlefield, and off it
// the printed keywords (HasKeyword's and ToxicTotal's own fallback),
// which is CR 702.80c / 702.90e's "from any zone" for a spell on the
// stack. nil card has none.
func damageSourceTraitsOfCard(c *Card) damageSourceTraits {
	if c == nil {
		return damageSourceTraits{}
	}
	return damageSourceTraits{
		deathtouch: HasKeyword(c, "deathtouch"),
		lifelink:   HasKeyword(c, "lifelink"),
		result:     SourceDamageResultTraits(c),
	}
}

// damageSourceTraitsOfAbilities reads the same traits off a departed
// object's last-known ability list (#1396, CR 608.2h).
func damageSourceTraitsOfAbilities(abilities []string) damageSourceTraits {
	return damageSourceTraits{
		deathtouch: slices.Contains(abilities, "deathtouch"),
		lifelink:   slices.Contains(abilities, "lifelink"),
		result:     DamageResultTraitsOfAbilities(abilities),
	}
}

// adoptSourceTraits copies a source's traits onto the tail, crediting
// lifelink to — and placing result counters as — `controller`.
func (t *damageTail) adoptSourceTraits(tr damageSourceTraits, controller uuid.UUID) {
	t.deathtouch = tr.deathtouch
	if tr.lifelink {
		t.lifelinkTo = controller
	}
	t.result = tr.result
	t.controller = controller
}

// effectDamageTailLocked snapshots a permanent source, live or as it
// last existed, into a NON-COMBAT damage tail: the fight primitive, a pinger's activated
// ability, a "target creature you control deals damage equal to its
// power" spell. The sibling of combatDamageTailLocked, and it reads
// the same two keywords off the same place for the same reason.
//
// #711: CR 702.15b and CR 702.2b are statements about the SOURCE, not
// about the combat damage step — "damage dealt by a source with
// lifelink causes that source's controller ... to gain that much
// life", "a creature ... that's been dealt damage by a source with
// deathtouch ... is destroyed as a state-based action". Neither says
// combat. Both entry points used to pass a bare tail, so a Wurmcoil
// Engine's fight gained its controller nothing and a Prodigal
// Pyromancer wearing a Basilisk Collar pinged for one plain damage.
// The card files had been claiming otherwise for sprints (Bite Down,
// Soul's Fire and Chandra's Ignition all say the damage carries the
// creature's deathtouch and lifelink "as printed"); now they are right.
//
// A source that is not and never was a battlefield permanent — an
// emblem, uuid.Nil — has no characteristics to read and carries no
// keyword. A SPELL is read off the stack (ADR 0056 Decision 2 step 2,
// #748): its own printed keywords, which is how Puncture Blast's
// wither works and why Lightning Bolt, which prints none, still just
// deals 3. A permanent that HAS left is the #1396 paragraph below.
//
// Unlike combatDamageTailLocked this sets no actor and no commander
// source. The non-combat paths have never attributed their
// EventDealDamage to a player, and the CR 903.10a 21-damage tally is
// combat damage only; neither is what #711 is about.
//
// Keywords come from the layer engine's resolved characteristics, as
// they do for combat. Callers that grant or pump in the same breath
// (the fight primitive, every activated ability, stack resolution)
// have already recomputed by the time they get here.
//
// #1396, CR 608.2h: a source that has LEFT the battlefield deals its
// damage with the keywords it had as it last existed there. "When this
// creature dies, it deals 2 damage to any target" from a creature
// wearing a Basilisk Collar is deathtouch damage, and a lifelinker
// killed in response to Warstorm Surge still gains its controller the
// life. Those keywords are read off Game.lastKnownPermanents, the
// per-object record #1379 keeps; see departedDamageSourceLocked for
// which object a source names. A spell on the stack, an emblem or a
// card that was never on the battlefield has no record and carries
// neither keyword, as before.
//
// obj names the source OBJECT (CR 400.7) when the caller knows it — a
// trigger about the creature that entered, via its ObjectSnapshot.
// With obj set, a live permanent of a different epoch is a new object
// and is never read: the record for obj is. Nil for every caller that
// has only an instance ID; while an ability is resolving, its own source
// is still found as the object it was (abilitySourceObjectLocked).
//
// Caller must hold g.mu.
func (g *Game) effectDamageTailLocked(kind damageTailKind, sourceID uuid.UUID, obj *ObjectRef) *damageTail {
	t := &damageTail{kind: kind}
	if sourceID == uuid.Nil {
		return t
	}
	if obj == nil && g.resolutionOpen && g.resolving != nil {
		obj = g.abilitySourceObjectLocked(g.resolving.item, sourceID)
	}
	// #662: the LKI starts from WHATEVER ZONE holds the source. A
	// Lightning Bolt is on the stack while it deals its damage and has
	// never been on the battlefield, and its colour is exactly what
	// CR 702.16e asks about. A departed permanent overrides it below
	// (#1417).
	t.sourceLKI = g.damageSourceLKILocked(sourceID)
	if src := findBattlefieldCard(g, sourceID); src != nil && (obj == nil || src.ObjectEpoch == obj.Epoch) {
		t.adoptSourceTraits(damageSourceTraitsOfCard(src), src.Controller)
		return t
	}
	rec, ok := g.departedDamageSourceLocked(sourceID, obj)
	if !ok {
		// ADR 0056 Decision 2 step 2, CR 702.80c / 702.90e: infect and
		// wither work from any zone, and a SPELL deals its damage from
		// the stack — Puncture Blast is an instant with wither. Its
		// printed keywords are read off the card as it is on the stack
		// (or as it last was there, while it resolves), and the placer
		// is the spell's controller. Deathtouch and lifelink get the
		// same read (CR 702.2d, 702.15d): one reader for every source
		// keyword. A named OBJECT is a permanent the caller means, never
		// a spell, so obj skips this.
		if obj == nil {
			card, item, ok := g.stackSpellLocked(sourceID)
			if !ok {
				if card, item, ok = g.departedSpellSourceLocked(sourceID); ok {
					if ch := SourceCharacteristicsX(&card, item.XValue); ch != nil {
						ch.SourceIsSpell = true
						t.sourceLKI = ch
					}
				}
			}
			if ok && item != nil {
				tr := damageSourceTraitsOfCard(&card)
				// CR 702.47a: a spliced card's abilities are the spell's, so a
				// spliced lifelink is the spell's lifelink (CR 702.15d).
				for _, sp := range item.Spliced {
					tr.lifelink = tr.lifelink || sp.Lifelink
				}
				t.adoptSourceTraits(tr, item.Controller)
			}
		}
		return t
	}
	// #1417, CR 608.2h: the characteristics CR 702.16e protection and
	// every "damage from a <colour> source" matcher read are the
	// departed object's too, not the card's in the zone it went to. A
	// creature painted red that dies deals red damage; a printed-red
	// creature made colourless deals colourless damage. The same
	// record the keywords come from, so the two can never disagree
	// about which object dealt the damage — and a card that has moved
	// on (bounced and then cast, so a SPELL now) has no matching
	// record and keeps the current-zone read above.
	t.sourceLKI = lastKnownSourceCharacteristics(rec)
	// The record's Characteristic is Effective() as it last stood, so
	// its ability tokens are exactly what HasKeyword read off the live
	// card — infect, wither and toxic included, which is the reader
	// ADR 0056's 2026-09-24 amendment said they would join.
	t.adoptSourceTraits(damageSourceTraitsOfAbilities(rec.Characteristic.Abilities), rec.Controller)
	return t
}

// abilitySourceObjectLocked is the permanent `item`'s ability came from
// (StackItem.SourceObject), when that is the source `sourceID` names and it
// has left the battlefield. An ability knows its own source, so the damage is
// dealt by that object as it last existed, wherever its card has gone since:
// a commander on to the command zone, or back as a new object (CR 113.7a,
// 608.2h; ADR 0056 Decision 15). Nil for a source still there, for another
// source, for a spell, and for an ability whose source was no permanent.
//
// Caller must hold g.mu.
func (g *Game) abilitySourceObjectLocked(item *StackItem, sourceID uuid.UUID) *ObjectRef {
	if item == nil || item.Kind == StackItemSpell || item.SourceCardID != sourceID || item.SourceObject.ID != sourceID {
		return nil
	}
	if _, ok := g.lastKnownPermanentLocked(item.SourceObject); !ok {
		return nil
	}
	ref := item.SourceObject
	return &ref
}

// departedDamageSourceLocked is the last-known record of the permanent
// a damage source names once that permanent has left the battlefield
// (#1396, CR 608.2h), or false when there is none to read.
//
// With obj, the answer is obj's own record and nothing else — the
// caller has said which object it means.
//
// With only an instance ID, the source is the LAST battlefield object
// the card was, and only while the card has not moved since it left:
// its current epoch is exactly one past the record's (CR 400.7 bumps
// the epoch once per zone change, in MoveCard). That is the dies
// trigger's case — the creature is in the graveyard it went to — and it
// excludes every card that has moved on: one that was bounced and then
// cast (on the stack now, a spell with no battlefield past), one that
// died and was then exiled from the graveyard, one that came back and
// left again (the newer record is the one that matches). A token that
// has ceased to exist (CR 704.5d) is in no zone at all and cannot come
// back (CR 111.8), so its last record is unambiguous.
//
// A card back on the battlefield never reaches here: the live read in
// effectDamageTailLocked answers first, with the new object.
//
// Caller must hold g.mu.
func (g *Game) departedDamageSourceLocked(sourceID uuid.UUID, obj *ObjectRef) (PermanentInfo, bool) {
	if obj != nil {
		return g.lastKnownPermanentLocked(*obj)
	}
	recs := g.lastKnownPermanents[sourceID]
	if len(recs) == 0 {
		return PermanentInfo{}, false
	}
	last := recs[len(recs)-1]
	if now := g.cardObjectEpochLocked(sourceID); now != -1 && now != last.Epoch+1 {
		return PermanentInfo{}, false
	}
	return last, true
}

// departedSpellSourceLocked is the last-known record of the SPELL a damage
// source names once that spell has left the stack (CR 608.2h): Sorcerer
// Class's "that spell deals damage to each opponent" after the spell was
// countered still gains its lifelink. Like departedDamageSourceLocked it
// answers only while the card has not moved since. An ability of that very
// card reads it only when the spell is what the ability came from, its own
// "when you do" (#9754), and then wherever the card is; any other ability of
// the card is not the spell's damage.
//
// Caller must hold g.mu.
func (g *Game) departedSpellSourceLocked(sourceID uuid.UUID) (Card, *StackItem, bool) {
	card, item, ok := g.lastKnownSpellLocked(sourceID)
	if !ok {
		return Card{}, nil, false
	}
	if r := g.resolving; r != nil && r.item != nil && r.item.SourceCardID == sourceID {
		if r.item.SourceObject != (ObjectRef{ID: sourceID, Epoch: card.ObjectEpoch}) {
			return Card{}, nil, false
		}
		return card, item, true
	}
	if now := g.cardObjectEpochLocked(sourceID); now != -1 && now != card.ObjectEpoch+1 {
		return Card{}, nil, false
	}
	return card, item, true
}

// damageSourceLKILocked snapshots the damage source's
// characteristics from WHATEVER ZONE holds it right now — CR 608.2h's
// last-known information, taken at event-creation time so a CR 616
// pause, an SBA sweep or a resolution that puts the source in a
// graveyard cannot change the answer.
//
// Deliberately not findBattlefieldCard: a SPELL deals its damage from
// the stack, and "protection from red" is mostly about spells.
//
// Returns nil for uuid.Nil and for a source in no zone at all, which
// the matcher reads as "unknown source" and lets the damage through.
//
// Caller must hold g.mu.
func (g *Game) damageSourceLKILocked(sourceID uuid.UUID) *Characteristic {
	if sourceID == uuid.Nil {
		return nil
	}
	c, ok := g.LookupCardForEffect(sourceID)
	if !ok {
		// A planar card is outside the card index (planar_counters.go): a
		// face-up plane dealing damage (CR 901.7), or one just planeswalked
		// away from whose "when you planeswalk away" ability deals it, is
		// read off the planar zones (S8-32, Mount Keralia).
		//
		// So is an emblem, which is the source of the damage its own ability
		// deals ("this emblem deals 5 damage to any target"). It has no
		// characteristics, and its owner controls it (CR 114.2).
		pc := g.planarCardLocked(sourceID)
		if pc == nil {
			pc, _ = g.emblemByIDLocked(sourceID)
		}
		if pc == nil {
			return nil
		}
		c = *pc
	}
	// CR 202.3e: a spell on the stack counts its announced X.
	ch := SourceCharacteristicsX(&c, g.announcedXOnStackLocked(c.InstanceID))
	// A source on the battlefield is a permanent even when the copy read
	// above carries no layered cache (#6149): "protection from permanents
	// with corruption counters on them" and "from noncreature permanents"
	// read it.
	if ch != nil && findCardOnBattlefield(g, sourceID) >= 0 {
		ch.SourceIsPermanent = true
	}
	if ch != nil && g.Stack != nil && g.Stack.Contains(c.InstanceID) {
		if item := g.StackMeta[c.InstanceID]; item != nil && item.Kind == StackItemSpell {
			ch.SourceIsSpell = true
		}
	}
	// A spell that is resolving has left the stack's list and its meta
	// (resolving_item.go parks it), and it is still a spell while it deals its
	// damage (CR 608.2): "if a spell would deal damage" reads it so.
	if ch != nil && g.resolving != nil && g.resolving.hasCard && g.resolving.card.InstanceID == c.InstanceID &&
		g.resolving.item != nil && g.resolving.item.Kind == StackItemSpell {
		ch.SourceIsSpell = true
	}
	return ch
}

// damageTailFromFrame builds a combat damage tail from a queued
// CR 510.1c damage-assignment prompt's frame. The frame was filled in
// when the prompt was queued, which is the whole point: by the time it
// is answered the attacker may have died to blocker damage dealt in the
// same substep, so a battlefield lookup would lose its deathtouch,
// lifelink and commander status.
//
// The combat step comes from frame.CombatStep, NOT frame.FirstStrike:
// a regular-pass prompt has FirstStrike false whether or not a
// first-strike pass ran, and a combat with no first strike anywhere
// must stay untagged (ADR 0053 Decision 1). A frame restored from a
// snapshot written before the field existed has "" and resumes
// untagged — the cue is lost, the board is right.
func damageTailFromFrame(kind damageTailKind, frame *DamageAssignmentFrame) *damageTail {
	t := &damageTail{
		kind:       kind,
		combat:     true,
		combatStep: frame.CombatStep,
		actor:      frame.SourceController,
		deathtouch: frame.HasDeathtouch,
		sourceLKI:  frame.SourceLKI,
	}
	if frame.SourceLifelink {
		t.lifelinkTo = frame.SourceController
	}
	if frame.SourceIsCommander {
		t.commanderSource = frame.AttackerID
	}
	// ADR 0056 Decision 2: the frame caches the results for the same
	// reason it caches lifelink. A frame restored from a snapshot
	// written before these fields existed has zeros and resumes as
	// ordinary damage — the fallback ADR 0053 chose for CombatStep.
	t.result = DamageResultSource{
		Infect:     frame.SourceInfect,
		Wither:     frame.SourceWither,
		ToxicTotal: frame.SourceToxic,
		// S82 GAP6.
		Proliferatelink: frame.SourceProliferatelink,
	}
	t.controller = frame.SourceController
	return t
}

// damageThroughReplacementsLocked runs the CR 614 window on a damage
// event and lands it through the one tail. The shared body behind all
// six entry points — the two effect-facing deals, the three combat
// paths and the manual sandbox mark — and the exact sibling of
// changeLifeThroughReplacementsLocked.
//
// Reports paused=true when a CR 616 ordering prompt was queued (two
// DIFFERENT damage replacements applied to one event and the affected
// player has to order them). The event is not lost: it lands from
// applyResolvedReplacementEventLocked when the prompt is answered. A
// caller that owes its own caller an amount has nothing to report
// until then.
//
// Before #807 each of the six wrote this dance out itself, which is
// how a new terminal outcome (the caller's continuation) would have
// had to be added in six places and remembered in six more.
//
// Caller must hold g.mu.
func (g *Game) damageThroughReplacementsLocked(ev *ReplacementEvent) (paused bool, err error) {
	if ev == nil {
		return false, nil
	}
	// #6219: Illusionary Mask's "would deal damage, be dealt damage —
	// instead it's turned face up and deals damage, is dealt damage"
	// (illusionary_mask.go), before anything reads the event.
	g.unmaskForDamageLocked(ev)
	g.prepareDamageEventLocked(ev)
	// CR 801.2, 801.10 (ADR 0250 §11): under a limited range of
	// influence, damage from a source to a player or permanent its
	// controller can't reach is not dealt. The continuation still runs,
	// with zero, as for damage prevented in full.
	if g.damageOutOfInfluenceLocked(ev) {
		return false, g.runDamageTailLocked(ev, 0)
	}
	// ADR 0108 §7: an event of an instance whose charged shield may have
	// to be divided waits for the rest of the instance and the division
	// (divide_shield.go). It is dealt when the group closes, as a paused
	// event is dealt when its prompt is answered.
	if g.stageDamageEventLocked(ev) {
		return true, nil
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		return true, nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return false, err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		// CR 614.10 with a null replacement — a Fog, a prevention
		// shield that ate the whole event. No mutation and no
		// EventDealDamage, because a "whenever ~ is dealt damage"
		// trigger must not see damage that was prevented.
		//
		// The continuation still runs, with zero: "you gain life equal
		// to the damage dealt this way" gains nothing when the damage
		// was prevented, and a batch adding up several opponents would
		// otherwise wait forever for this one.
		return false, g.runDamageTailLocked(ev, 0)
	}
	return false, g.applyResolvedDamageLocked(out)
}

// prepareDamageEventLocked reads what a damage event carries of its source
// as it is opened, before any replacement sees it. Idempotent.
//
// Caller must hold g.mu.
func (g *Game) prepareDamageEventLocked(ev *ReplacementEvent) {
	// #662: the ONE place the source's last-known information moves
	// from the tail (where every entry point already snapshots it,
	// alongside deathtouch and lifelink) onto the event the CR 614
	// pipeline sees. CR 702.16e's built-in reads it there.
	if ev.SourceLKI == nil && ev.damageTail != nil {
		ev.SourceLKI = ev.damageTail.sourceLKI
	}
	// #6230: a black or red permanent or spell under Ghostly Flame is a
	// colourless source of damage. Idempotent: the rewrite has no colour.
	if ev.SourceLKI != nil {
		ev.SourceLKI = g.asDamageSourceLocked(ev.SourceLKI, g.damageSourceIsPermanentOrSpellLocked(ev.DamageSource, ev.SourceLKI))
	}
	// ADR 0107 §5: the source's own "can't be prevented" static is
	// last-known information too, read as the event is opened.
	if t := ev.damageTail; t != nil && !t.sourceChecked {
		t.sourceChecked = true
		t.sourceUnpreventable = g.sourceDamageCantBePreventedLocked(ev.DamageSource)
	}
}

// applyResolvedDamageLocked performs the underlying mutation for a
// damage ReplacementEvent whose replacement pipeline has settled. This
// is the ONLY place damage lands: every entry point calls it on the
// unpaused path and the CR 616 resume calls it on the paused one, so
// the two cannot drift.
//
// The caller is responsible for state-based actions — see the file
// comment.
//
// Returns ErrCardNotFound / ErrPlayerNotFound when the target is no
// longer there to be damaged. The inline callers that have always
// surfaced that keep surfacing it; the resume treats it as "the target
// left, the damage simply does not happen" rather than failing an
// action whose prompt is already dequeued.
//
// Caller must hold g.mu.
func (g *Game) applyResolvedDamageLocked(ev *ReplacementEvent) error {
	if ev == nil {
		return nil
	}
	// A damage event with no tail can only come from outside this
	// file's six entry points. None exists today; the manual mark is
	// the conservative default because it is what the pre-#694 resume
	// did for every event that reached it.
	t := ev.damageTail
	if t == nil {
		t = &damageTail{kind: damageTailManualMark}
	}
	var dealt int
	var err error
	switch t.kind {
	case damageTailManualMark:
		dealt, err = g.applyManualDamageMarkLocked(ev)
	case damageTailPlayer:
		dealt, err = g.applyResolvedDamageToPlayerLocked(ev, t)
	case damageTailPermanent:
		dealt, err = g.applyResolvedDamageToPermanentLocked(ev, t)
	}
	if err != nil {
		// The target is no longer there. That is still a TERMINAL
		// outcome of the event, so the continuation is told — with
		// zero, because nothing landed — and the original error is
		// what the caller (or the resume, which turns it into a
		// logged drop) sees. A continuation that fails on top of a
		// vanished target has nowhere better to go than the log.
		if tailErr := g.runDamageTailLocked(ev, 0); tailErr != nil {
			g.EmitEvent(Event{
				Kind:     EventEffectError,
				ErrorMsg: "damage continuation failed: " + tailErr.Error(),
			})
		}
		return err
	}
	return g.runDamageTailLocked(ev, dealt)
}

// runDamageTailLocked runs a settled damage event's continuation
// exactly once, with the amount that actually landed. The continuation
// is cleared before it runs, so one that re-enters the pipeline on the
// same event value cannot run itself twice.
//
// Every TERMINAL outcome of a damage event goes through here — landed,
// fully prevented, replaced away, target gone — because a caller adding
// up "the damage dealt this way" has to be told even when the answer is
// zero, or it waits forever. A pause is not a terminal outcome: the
// resume reaches this function later, through applyResolvedDamageLocked.
//
// The continuation is cleared on the EVENT's own damageTail pointer, a
// copy of which every undo snapshot has of its own
// (cloneReplacementResume) — so undoing the answer to a CR 616 prompt
// and answering it again runs the continuation again, exactly once.
//
// Caller must hold g.mu.
func (g *Game) runDamageTailLocked(ev *ReplacementEvent, dealt int) error {
	if ev == nil || ev.damageTail == nil {
		return nil
	}
	// ADR 0108 §9: the damage a charged redirection split off is dealt
	// with the event it came from, as part of the same instance.
	if len(ev.damageTail.redirected) > 0 {
		g.dealRedirectedDamageLocked(ev)
	}
	// ADR 0108 PR 0: a single instruction's instance is over with its
	// one event.
	paused := false
	if ev.damageTail.endsInstance {
		ev.damageTail.endsInstance = false
		paused = g.endDamageInstanceLocked(ev.DamageInstance)
	}
	if each := ev.damageTail.each; each != nil {
		// A leg of a keyed Each walk joins the walk's instance and never
		// ends it, so it is never parked: the walk goes on.
		ev.damageTail.each = nil
		return g.damageEachLegSettledLocked(each, ev.DamageTarget, dealt)
	}
	keyed := ev.damageTail.keyed
	if keyed.IsZero() {
		return nil
	}
	ev.damageTail.keyed = KeyedTail{}
	if paused {
		// #2040: a follow-up of this instance is asking; the rest of the
		// instruction waits for the answer, as data (followUpPark).
		g.parkFollowUpKeyedLocked(ev.DamageInstance, keyed, ev.DamageTarget, dealt)
		return nil
	}
	return g.runKeyedTailLocked(keyed, []uuid.UUID{ev.DamageTarget}, dealt)
}

// applyManualDamageMarkLocked is the sandbox MarkDamage verb's tail: a
// signed delta on DamageMarked, clamped at zero, with no CR 120.3
// split and no combat riders. Deliberately unchanged from what it has
// always been — it is the "a player is fixing the board by hand" path,
// and a negative delta (undo a mark) is a legitimate use of it.
//
// Reports the damage DEALT, which is the delta only when it is
// positive: taking a mark back off a creature is not dealing it
// negative damage. The verb carries no continuation today, so this is
// the answer to a question nobody asks; giving it the honest one costs
// nothing and keeps the three tails' contract identical.
//
// Caller must hold g.mu.
func (g *Game) applyManualDamageMarkLocked(ev *ReplacementEvent) (int, error) {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID != ev.DamageTarget {
			continue
		}
		c := &g.Battlefield.Cards[i]
		c.DamageMarked += ev.DamageAmount
		// #6209: the per-source split follows the mark, in both
		// directions — the sandbox's negative delta takes a mark back.
		if ev.DamageAmount > 0 {
			c.noteMarkedDamageSource(ev.DamageSource, ev.DamageAmount)
		} else {
			c.releaseMarkedDamage(-ev.DamageAmount)
		}
		if c.DamageMarked < 0 {
			c.DamageMarked = 0
			clearMarkedDamageSources(c)
		}
		if ev.DamageAmount > 0 {
			g.EmitEvent(Event{
				Kind:   EventDealDamage,
				Source: ev.DamageSource,
				Target: ev.DamageTarget,
				Amount: ev.DamageAmount,
			})
			return ev.DamageAmount, nil
		}
		return 0, nil
	}
	return 0, ErrCardNotFound
}

// applyResolvedDamageToPlayerLocked lands settled damage on a player:
// life loss, the CR 903.10a commander tally, the EventDealDamage the
// "deals damage to a player" triggers watch, and CR 702.15 lifelink.
//
// The life loss is the one part a player whose LIFE TOTAL CAN'T CHANGE
// (CR 119.8, #1200, ADR 0085) skips — the damage is still dealt, which
// is what CR 120.3a's "causes that player to lose that much life"
// means once something says the life can't be lost.
//
// Reports the damage actually dealt, for the caller's continuation.
//
// Caller must hold g.mu.
func (g *Game) applyResolvedDamageToPlayerLocked(ev *ReplacementEvent, t *damageTail) (int, error) {
	if ev.DamageAmount <= 0 {
		// Fully prevented. Nothing landed and no EventDealDamage
		// fires, so the continuation is told zero.
		return 0, nil
	}
	p := g.playerByIDLocked(ev.DamageTarget)
	if p == nil {
		return 0, ErrPlayerNotFound
	}
	if p.Eliminated {
		// #808, CR 800.4a: an eliminated seat stays in g.Seats, so the
		// nil check alone let a player who conceded between a CR 616
		// prompt and its answer take the damage.
		return 0, ErrPlayerEliminated
	}
	// The event is emitted before the life change on the non-combat
	// path so the log reads "damage dealt → life changed"; the combat
	// path has always changed life first. #1117's layer invalidation
	// rides the WRITE on both, never the event, precisely because the
	// two orders differ — see invalidateLayersForLifeChangeLocked. Both orders are kept as they
	// were, because a listener on EventDealDamage can read life totals
	// and the two paths' existing tests pin what it sees.
	//
	// #1200, CR 119.8 + CR 120.3a (ADR 0085 Decision 5): the damage is
	// still DEALT to a player whose life total can't change — the
	// event fires, the CR 903.10a tally accrues, lifelink credits, a
	// "whenever ~ is dealt damage" trigger sees it — and only the life
	// loss CR 120.3a would have caused does not happen. Platinum
	// Emperion's printed ruling. Since ADR 0169 the life the damage
	// costs runs the CR 614 life window, where the life built-in
	// cancels it; this branch stays as the same rule's direct reader.
	//
	// ADR 0056 Decision 4, CR 120.3a / 120.3b / 120.3g: infect turns
	// the life loss into that much poison, and toxic adds its total in
	// poison on COMBAT damage, on top of the life loss. Everything else
	// about the damage is unchanged — the event, the CR 903.10a tally
	// (a commander with infect runs both clocks), lifelink crediting
	// the damage amount — because the damage is still dealt; only its
	// result differs.
	//
	// #2105, CR 119.2, CR 702.90b: whatever part of the damage cost no
	// life rides the event as DamageNotLifeLoss, so a "whenever a player
	// loses life" trigger and the turn tally's LifeLost (both read
	// Event.DamageLifeLoss) see only the life actually lost. Infect
	// damage and damage to a locked life total read as no loss at all,
	// while every "is dealt damage" reader still sees Amount.
	//
	// ADR 0108 §10: a battlefield static can make the damage dealt as
	// though its source had infect (Phyrexian Unlife), read as it lands
	// (damage_as_though.go).
	poison, lifeLoss := g.damageResultAsThoughLocked(ev, t).DamageToPlayer(ev.DamageAmount, t.combat)
	// S10-20: psychic damage costs no life and gives no poison; it is
	// tallied instead (psychic_damage.go).
	if t.marks.Psychic {
		poison, lifeLoss = 0, 0
		p.PsychicDamage += ev.DamageAmount
	}
	// ADR 0169: the life the damage costs is a life LOSS (CR 120.3a),
	// so a "would lose life" replacement (Bloodletter of Aclazotz)
	// sees it through the CR 614 life window. The damage itself is
	// settled and stays whole.
	lifeLoss, lifeInstead := g.damageLifeLossThroughReplacementsLocked(p.ID, ev.DamageSource, lifeLoss)
	// Angel's Grace (#3172): the damage stays whole and only the life it
	// costs is capped at the floor of 1, after the window (ADR 0169 §3).
	lifeLoss = g.capLifeLossByFloorLocked(p, lifeLoss)
	loseLife := lifeLoss > 0 && !g.playerLifeTotalCantChangeLocked(p) && !g.playerLifeLossLockedLocked(p) && !g.playerCantLoseLifeLocked(p)
	lost := 0
	if loseLife {
		lost = lifeLoss
	}
	// Negative when a replacement made the loss larger than the damage
	// (ADR 0169 §4): DamageLifeLoss() then reads the whole loss.
	notLost := ev.DamageAmount - lost
	if t.combat {
		if loseLife {
			p.ChangeLife(-lifeLoss)
			g.noteLifeLostLocked(p.ID, lifeLoss)
			g.invalidateLayersForLifeChangeLocked()
			// CR 810.9 (ADR 0248 §3): and onto the team's shared total.
			g.syncTeamTotalsLocked()
		}
		// CR 903.10a: combat damage from a commander accrues toward
		// the 21-damage loss SBA.
		if t.commanderSource != uuid.Nil && g.commanderDamageCountsLocked() {
			p.RecordCommanderDamage(t.commanderSource, g.commanderDamageTallyLocked(p.ID, ev.DamageAmount))
		}
		g.damageCountsAsCommanderDamageLocked(ev, t, p)
		g.emitDealDamageLocked(ev, t, notLost, 0, false)
	} else {
		g.damageCountsAsCommanderDamageLocked(ev, t, p)
		g.emitDealDamageLocked(ev, t, notLost, 0, false)
		if loseLife {
			p.ChangeLife(-lifeLoss)
			g.noteLifeLostLocked(p.ID, lifeLoss)
			g.invalidateLayersForLifeChangeLocked()
			// CR 810.9 (ADR 0248 §3): and onto the team's shared total.
			g.syncTeamTotalsLocked()
		}
	}
	// ONE placement for infect and toxic together (ADR 0056 Decision
	// 4): CR 120.4c processes a damage event into its results in one
	// step, so a halving replacement rounds the sum once.
	g.placeDamageResultCountersLocked(ev, t, CounterPoison, poison)
	g.creditLifelinkLocked(ev, t)
	g.proliferateLinkLocked(t, ev.DamageSource, ev.DamageAmount)
	// #5678: a loss the window rewrote into a gain, and a "Then ... you
	// lose the game" it carries, land once the damage has (Enduring
	// Angel, life_instead.go).
	g.finishDamageLifeInsteadLocked(lifeInstead)
	return ev.DamageAmount, nil
}

// damageLifeLossThroughReplacementsLocked runs the life `lifeLoss` of
// damage would cost `player` through the CR 614 life window and reports
// the loss that results (ADR 0169). A new RepEventLife event, not a
// nested one: the damage event's own window has settled, as it has for
// the result's counters (placeDamageResultCountersLocked).
//
// It settles inline (mustSettleNow): the damage tail has no resume
// between the damage and its result. The lock ("your life total can't
// change") cancels it here as its preemptive built-in, so a cancelled
// event costs nothing.
//
// The second result is the settled event when it owes more than a plain
// loss, for finishDamageLifeInsteadLocked to land after the damage: a
// replacement turned the loss into a gain ("your life total becomes 3"
// at 2 life, Enduring Angel), which costs nothing here, or put a "Then
// ... you lose the game" on it. Nil otherwise.
//
// Caller must hold g.mu.
func (g *Game) damageLifeLossThroughReplacementsLocked(player, source uuid.UUID, lifeLoss int) (int, *ReplacementEvent) {
	if lifeLoss <= 0 {
		return lifeLoss, nil
	}
	lev := &ReplacementEvent{
		Kind:           RepEventLife,
		Source:         source,
		LifePlayer:     player,
		LifeDelta:      -lifeLoss,
		LifeFromDamage: true,
		mustSettleNow:  true,
	}
	out, err := g.applyReplacementsLocked(lev)
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		// mustSettleNow forecloses errReplacementPending, so this is a
		// broken pipeline: the damage costs what it did before the
		// window, weaker than printed and never stronger.
		g.clearReplacementEventLocked(lev.ID)
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			ErrorMsg: "damage life loss: " + err.Error(),
		})
		return lifeLoss, nil
	}
	defer g.clearReplacementEventLocked(lev.ID)
	if out == nil {
		out = lev
	}
	var owed *ReplacementEvent
	if out.LifeThenLoses != uuid.Nil || (!out.Canceled && out.LifeDelta > 0) {
		owed = out
	}
	if out.Canceled {
		return 0, owed
	}
	return max(-out.LifeDelta, 0), owed
}

// applyResolvedDamageToPermanentLocked lands settled damage on a
// battlefield permanent through the CR 120.3 split (marked on a
// creature, loyalty off a planeswalker, defense off a battle), then
// emits the event and credits lifelink.
//
// Reports the damage actually dealt, for the caller's continuation.
//
// Caller must hold g.mu.
func (g *Game) applyResolvedDamageToPermanentLocked(ev *ReplacementEvent, t *damageTail) (int, error) {
	if ev.DamageAmount <= 0 {
		// Fully prevented. The permanent is untouched and no
		// EventDealDamage fires, which is what "prevented" means — a
		// "whenever ~ is dealt damage" trigger must not see it.
		return 0, nil
	}
	// ADR 0108 §10: a battlefield static can make the damage dealt as
	// though its source had wither (Everlasting Torment), read as it
	// lands (damage_as_though.go).
	ok, minusOne, excess, lethal := g.applyDamageToPermanentLocked(ev.DamageTarget, ev.DamageSource, ev.DamageAmount, t, g.damageResultAsThoughLocked(ev, t), ev.DamageInstance)
	if !ok {
		return 0, ErrCardNotFound
	}
	g.emitDealDamageLocked(ev, t, 0, excess, lethal)
	// ADR 0056 Decision 3, CR 120.3d: damage to a creature from a
	// source with infect or wither is -1/-1 counters rather than marked
	// damage. They are a RESULT, not a write, so they go through the
	// CR 614 counter window as a separate event (the Vizier of
	// Remedies ruling). The damage event does not wait on them: the
	// continuation below is told the DAMAGE amount, which the Solemnity
	// ruling says was dealt however many counters land.
	g.placeDamageResultCountersLocked(ev, t, CounterMinusOne, minusOne)
	g.creditLifelinkLocked(ev, t)
	g.proliferateLinkLocked(t, ev.DamageSource, ev.DamageAmount)
	return ev.DamageAmount, nil
}

// placeDamageResultCountersLocked puts the counters a settled damage
// event's RESULT calls for — -1/-1 counters on a creature (infect,
// wither; CR 120.3d) or poison on a player (infect, toxic; CR 120.3b,
// 120.3g) — through the CR 614 counter window, placed by the source's
// controller (CR 120.3b / 120.3d) and flagged as combat damage when it
// is, so Doubling Season's "an effect" leaves it alone.
//
// It is a NEW, separate replacement event, not a nested one (ADR 0056
// Decision 3): the damage event's own window has already settled, so
// nothing about the damage rides it. When two different counter
// replacements apply (a Winding Constrictor beside a Vizier of
// Remedies), it pauses on its own CR 616 prompt and lands from its own
// resume, which sweeps state-based actions at the answer — and the
// damage tail carries on without it, because nothing the tail still
// owes (the event, lifelink, the caller's continuation) depends on how
// many counters land.
//
// The target is read off the damage event: a player when the event's
// tail is a player tail, the permanent otherwise. n <= 0 places
// nothing and opens no window.
//
// Caller must hold g.mu.
func (g *Game) placeDamageResultCountersLocked(ev *ReplacementEvent, t *damageTail, name string, n int) {
	if n <= 0 || ev == nil || t == nil {
		return
	}
	cev := &ReplacementEvent{
		Kind:                    RepEventCounter,
		Source:                  ev.DamageSource,
		CounterName:             name,
		CounterDelta:            n,
		CounterPlacer:           t.controller,
		CounterFromCombatDamage: t.combat,
	}
	if t.kind == damageTailPlayer {
		cev.CounterPlayer = ev.DamageTarget
	} else {
		cev.CounterTarget = ev.DamageTarget
	}
	if g.counterPlacementRefusedLocked(cev) {
		// #4692: wither or infect damage to a creature that can't have
		// counters put on it is still dealt, and marks nothing.
		return
	}
	out, err := g.applyReplacementsLocked(cev)
	if errors.Is(err, errReplacementPending) {
		// The resume owns the placement now (ADR 0056 Decision 3).
		return
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(cev.ID)
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			ErrorMsg: "damage result counters: " + err.Error(),
		})
		return
	}
	defer g.clearReplacementEventLocked(cev.ID)
	if out == nil || out.Canceled {
		// A Solemnity-shaped replacement stopped the counters. The
		// damage was still dealt (the Solemnity ruling), so nothing
		// else changes.
		return
	}
	if err := g.applyResolvedCounterLocked(out); err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			ErrorMsg: "damage result counters: " + err.Error(),
		})
	}
}

// emitDealDamageLocked emits the one EventDealDamage a settled damage
// event produces, with the Actor, Combat and CombatStep fields the tail
// carries so "deals combat damage" triggers — and the public log's
// combat_step tag — key off the same shape whether or not the event
// paused. This is the only place Event.CombatStep is written.
//
// notLifeLoss is Event.DamageNotLifeLoss (#2105): the part of damage to
// a player that cost no life. Always 0 for damage to a permanent.
//
// excess is the excess damage (CR 120.10) the event dealt to a creature or
// planeswalker, 0 for any other.
//
// Caller must hold g.mu.
func (g *Game) emitDealDamageLocked(ev *ReplacementEvent, t *damageTail, notLifeLoss, excess int, lethal bool) {
	// #2662: the noncombat amount, recorded here rather than by the
	// tally listener because the event's source snapshot is in hand
	// here and gone from the emitted Event.
	if !t.combat {
		g.recordNoncombatDamageLocked(ev, ev.DamageAmount)
	} else {
		g.markDealtCombatDamageLocked(ev.DamageSource)
	}
	if ev.DamageAmount > 0 {
		g.markDealtDamageLocked(ev.DamageSource)
	}
	g.EmitEvent(Event{
		Kind:              EventDealDamage,
		Actor:             t.actor,
		Source:            ev.DamageSource,
		Target:            ev.DamageTarget,
		Amount:            ev.DamageAmount,
		DamageNotLifeLoss: notLifeLoss,
		ExcessDamage:      excess,
		Lethal:            lethal,
		DamageCause:       g.damageCauseLocked(ev, t),
		DamageInstance:    ev.DamageInstance,
		Combat:            t.combat,
		CombatStep:        t.combatStep,
	})
}

// markDealtCombatDamageLocked records that a permanent has dealt combat
// damage (Card.DealtCombatDamage, #3172) and, for a permanent with a gated static, schedules a layer pass,
// because the "hasn't dealt combat damage yet" gate it feeds changes
// which of the permanent's statics are in play. A source that is not on
// the battlefield (it left before the damage settled) has no object to
// mark. Idempotent: only the first marking schedules the pass.
//
// Caller must hold g.mu.
func (g *Game) markDealtCombatDamageLocked(source uuid.UUID) {
	c := g.findBattlefieldCardLocked(source)
	if c == nil || c.DealtCombatDamage {
		return
	}
	c.DealtCombatDamage = true
	// Only a permanent with a static behind this gate changes what it
	// has, so only that one schedules a pass; every other connecting
	// creature leaves the layer version where it was.
	if CatalogStaticAbilities == nil {
		return
	}
	for _, st := range CatalogStaticAbilities(catalogAbilityKeyOf(c)) {
		if st.ActiveWhen.Kind == DesignationHasntDealtCombatDamage {
			g.layerVersion.Add(1)
			return
		}
	}
}

// creditLifelinkLocked credits the tail's lifelink beneficiary with
// life equal to the damage dealt (CR 702.15a). No-op when the source
// had no lifelink, or when this entry point has never applied it.
//
// #482: this is life GAIN — CR 702.15b, "damage dealt by a source with
// lifelink causes that source's controller to gain that much life" —
// so it runs the CR 614 life window like every other life change
// instead of writing the total directly. Rhox Faithmender doubles its
// own printed lifelink because of this one line.
//
// The credit stays a SEPARATE event from the damage. The damage
// replacements settled the amount already (CR 120.3); the life gain is
// then replaced on its own terms, which is why a life doubler doubles
// the gain without touching the damage.
//
// One source's damage to several recipients at once is ONE gain: while a
// section of simultaneous damage is open, the credit is summed and paid
// as it closes (lifelink_credit.go).
//
// An error here means the beneficiary is no longer seated. There is
// nothing to gain and it is never a reason to fail the damage.
//
// Caller must hold g.mu.
func (g *Game) creditLifelinkLocked(ev *ReplacementEvent, t *damageTail) {
	if ev.DamageAmount <= 0 || t.lifelinkTo == uuid.Nil {
		return
	}
	// A lone damage event ends its own instance: nothing to sum it with.
	if !t.endsInstance && g.oweLifelinkLocked(ev.DamageInstance, ev.DamageSource, t.lifelinkTo, ev.DamageAmount) {
		return
	}
	_ = g.ChangePlayerLifeForEffect(ev.DamageSource, t.lifelinkTo, ev.DamageAmount)
}
