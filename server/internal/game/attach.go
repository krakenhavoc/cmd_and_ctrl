package game

import (
	"github.com/google/uuid"
)

// attach.go is the S24 attachment relation (ADR 0036): the link an
// Equipment or an Aura holds to the permanent or player it is
// attached to, plus the two primitives that make and break it and
// the CR 704.5m/n state-based action that enforces it.
//
// The relation itself is one field — `Card.AttachedTo TargetRef` —
// stored on the ATTACHED object and pointing at the host. Everything
// in this file is a read or a write of that one field:
//
//	Attach   — AttachForEffect       (aura ETB, "attach it to …")
//	  …its source — AttachSourceForEffect  (equip / fortify / reconfigure)
//	Detach   — UnattachForEffect     (an effect that says "unattach")
//	Enforce  — attachmentSBALocked   (CR 704.5m/n, from the SBA loop)
//	Query    — AttachmentsOf / IsAttachedTo / AttachedHostOf
//
// Three rules make the shape work and all three are worth stating up
// front:
//
//  1. Nothing sweeps the REVERSE direction. When a host leaves the
//     battlefield, the attachments pointing at it are left dangling
//     until the next state-based-action pass notices. That window is
//     load-bearing, not sloppy: Skullclamp's "whenever equipped
//     creature dies" trigger is harvested synchronously inside the
//     LTB emit, and it needs to still see itself attached.
//  2. Legality is checked against EFFECTIVE characteristics, never
//     printed ones — an Equipment attached to a creature that a
//     layer-4 effect stopped animating must fall off.
//  3. An attach that cannot happen DOES NOTHING (CR 701.3b) rather
//     than failing. An ability resolves whether or not its source is
//     still around (CR 608.2), and the equip whose Equipment was
//     sacrificed in response is the case that makes the difference
//     visible: it resolves, it attaches nothing, and it is not an
//     error. #812.

// IsAura reports whether the card is an Aura right now: an
// enchantment whose effective subtypes include "Aura". Post-layer on
// both halves, so an enchantment that became an Aura (or a
// permanent that became an enchantment) answers correctly.
//
// The distinction is not cosmetic. CR 704.5m puts an illegally
// attached Aura into its owner's graveyard; CR 704.5n merely
// unattaches an illegally attached Equipment and leaves it on the
// battlefield. Same trigger condition, opposite outcome — which is
// why the state-based action branches on exactly this predicate.
func (c Card) IsAura() bool {
	return c.IsEnchantment() && c.HasSubtype("Aura")
}

// IsRole reports whether the card is a Role: an Aura with the Role
// subtype (CR 303.7). Effective characteristics, like IsAura.
func (c Card) IsRole() bool {
	return c.IsAura() && c.HasSubtype("Role")
}

// IsAttached reports whether this card is currently attached to
// anything. The zero TargetRef (Kind == "") is the unattached
// sentinel, and TargetNone / TargetSelf are treated as unattached
// too — neither names a host.
func (c Card) IsAttached() bool { return IsAttachedPtr(&c) }

// IsAttachedTo reports whether this card is attached to the named
// card. The common shape in a catalog AppliesTo predicate —
// "equipped creature", "enchanted creature".
func (c Card) IsAttachedTo(hostID uuid.UUID) bool {
	return c.AttachedTo.Kind == TargetCard && hostID != uuid.Nil && c.AttachedTo.ID == hostID
}

// AttachForEffect attaches `attachmentID` to `host`, which may name
// a card (Equipment, most Auras) or a player (Curses). Both objects
// are looked up by ID rather than captured as pointers, per the
// standing rule for anything that runs off the stack.
//
// Re-attaching an already-attached permanent is legal and is what a
// second equip activation does (CR 701.3a): the old link is simply
// overwritten, and the CR 613.7e timestamp is refreshed. Onto the host it
// is already on it does nothing (CR 701.3b): the timestamp stays.
//
// # An attach that cannot happen does nothing (CR 701.3b)
//
// Three ways it cannot happen, and all three are a quiet no-op rather
// than an error: the ATTACHMENT is not on the battlefield (only a
// permanent can be attached to anything, CR 301.5c), the HOST is not
// there, or the two are the same permanent. Each returns nil after
// emitting EventAttachSkipped with the reason on Label.
//
// It used to return ErrCardNotFound for the first two, on the grounds
// that the state-based action would tear the link down anyway and
// failing loudly is easier to debug. That was wrong about the rule and
// it was reachable in play (#812): an equip whose Equipment is
// sacrificed in response still RESOLVES — its target may well still be
// legal — and CR 701.3b says the attachment simply doesn't happen.
// Reporting that as an error put an EventEffectError in the log, which
// the catalog soak treats as a bug and fails on. The breadcrumb is the
// event; nothing is silent.
//
// A TargetRef that names neither a card nor a player is still
// ErrInvalidParam. That is a malformed call, not a game situation.
//
// A fourth: an attachment that is already attached would be MOVED onto
// something it can't legally be attached to (an Aura's enchant clause,
// protection, an Equipment's creature-only rule, CR 301.5c). It stays
// where it is (CR 701.3b, #3160). An Aura that is not attached yet
// (entering or resolving, CR 303.4f) is not moved and is not checked
// here: it attaches and the state-based action decides. An Equipment's
// own "can be attached only to …" clause is checked attached or not
// (CR 301.5b, #5846): an Equipment that clause refuses stays where it is.
//
// Caller must hold g.mu (this is a *ForEffect surface — it runs
// inside a resolution that already owns the write lock).
func (g *Game) AttachForEffect(attachmentID uuid.UUID, host TargetRef) error {
	if g.Battlefield == nil {
		return ErrCardNotFound
	}
	// hostEpoch is the card host's CR 400.7 epoch, the object the link
	// is pinned to (ADR 0154 decision 3; every card host since #3159).
	// Zero for a player host.
	hostEpoch := 0
	offBattlefield := false
	switch host.Kind {
	case TargetCard:
		if hi := findCardOnBattlefield(g, host.ID); hi >= 0 {
			hostEpoch = g.Battlefield.Cards[hi].ObjectEpoch
		} else {
			epoch, ok := g.offBattlefieldHostLocked(attachmentID, host)
			if !ok {
				g.emitAttachSkippedLocked(attachmentID, host, "host is not on the battlefield")
				return nil
			}
			hostEpoch, offBattlefield = epoch, true
		}
	case TargetPlayer:
		if g.playerByIDLocked(host.ID) == nil {
			return ErrPlayerNotFound
		}
	default:
		return ErrInvalidParam
	}
	idx := findCardOnBattlefield(g, attachmentID)
	if idx < 0 {
		g.emitAttachSkippedLocked(attachmentID, host, "attachment is not on the battlefield")
		return nil
	}
	c := &g.Battlefield.Cards[idx]
	if c.InstanceID == host.ID {
		// A permanent cannot be attached to itself (CR 301.5c).
		g.emitAttachSkippedLocked(attachmentID, host, "a permanent cannot be attached to itself")
		return nil
	}
	// ADR 0154 decision 4, CR 701.3b: an Aura whose enchant clause is
	// "enchant creature put onto the battlefield with this Aura" can't be
	// attached to anything else, and an attempt to move it leaves it where
	// it is (Animate Dead's 2016-06-08 ruling). The general check for
	// every attachment is below (#3160).
	if c.EnchantSwapped && !g.swappedEnchantAdmitsLocked(c, host) {
		g.emitAttachSkippedLocked(attachmentID, host, "this Aura can enchant only the creature put onto the battlefield with it")
		return nil
	}
	// CR 400.7, CR 701.3c: the same instance ID as a NEW OBJECT is a
	// different object, so re-attaching to it is a move (a new timestamp,
	// and the "As this becomes attached" clause runs). That covers an
	// Aura that leaves a graveyard card for the permanent that card
	// became (ADR 0154), and an Equipment re-equipped onto a creature
	// that left and came back with its ID (#3159). The epoch is compared
	// only when the existing link recorded one: an unpinned link (set by
	// hand, or restored from an older file) to the same ID is not a move.
	moved := c.AttachedTo != host ||
		((c.AttachedPinned || offBattlefield) && c.AttachedEpoch != hostEpoch)
	// CR 701.3b (#3160): an Aura, Equipment or Fortification that is
	// already attached and would be moved onto an object or player it
	// can't legally be attached to does not move. Only a MOVE: an Aura
	// that is not attached yet is entering the battlefield (CR 303.4f) or
	// has just resolved (CR 608.3c), which is not attaching an Aura "already
	// on the battlefield", and it keeps the attach-then-state-based-action
	// path. The test is the one CR 704.5m/n asks of the finished
	// attachment, run against the host it would have.
	// CR 701.3b: "This creature can't be equipped" (Goblin Brawler). An
	// Equipment can't become attached to such a permanent, moving or
	// entering; it stays where it is, or stays unattached.
	if moved && host.Kind == TargetCard && isEquipmentAttachment(c) && g.hostCantBeEquippedLocked(findBattlefieldCard(g, host.ID)) {
		g.emitAttachSkippedLocked(attachmentID, host, "that permanent can't be equipped")
		return nil
	}
	// #6203, CR 303.4j: an Aura can't become attached to a permanent that
	// can't be enchanted (by it), whether it is moving or just entering;
	// one entering stays unattached and the state-based check buries it.
	if moved && host.Kind == TargetCard && g.auraBarredFromHostLocked(c, findBattlefieldCard(g, host.ID), true) {
		g.emitAttachSkippedLocked(attachmentID, host, "that permanent can't be enchanted by this Aura")
		return nil
	}
	if moved && c.IsAttached() && !g.attachmentLegalOnLocked(c, host, hostEpoch) {
		g.emitAttachSkippedLocked(attachmentID, host, "this permanent can't be attached to that host")
		return nil
	}
	// #5846, CR 301.5b: an Equipment's own "can be attached only to …"
	// clause (Konda's Banner) is asked of every attach, attached or not:
	// an effect that tries to attach it to an object it can't equip
	// doesn't move it, so the Banner equipped to a nonlegendary creature
	// never becomes attached, rather than attaching and falling off at the
	// next state-based check (an attach and an unattach that never
	// happened). An Equipment entering attached is the same (CR 301.5e: it
	// enters unattached). Only the clause, not the whole CR 704.5n test:
	// "Equip planeswalker" attaches to a noncreature "as though that
	// planeswalker were a creature" (CR 702.6e), which Luxior then makes
	// one, so the creature half stays with the state-based action for an
	// Equipment that is not attached yet.
	if moved && isEquipmentAttachment(c) && host.Kind == TargetCard && !g.equipmentAttachOnlyAdmitsLocked(c, host) {
		g.emitAttachSkippedLocked(attachmentID, host, "this Equipment can't be attached to that creature")
		return nil
	}
	// CR 301.5b-c, CR 702.16d: two more things that stop an Equipment that
	// is not attached yet from moving at all. An animated Skullclamp never
	// gives the creature -1 toughness, and an animated Grafted Wargear never
	// becomes unattached from it.
	// CR 301.6 asks the same of a Fortification.
	if moved && (isEquipmentAttachment(c) || isFortificationAttachment(c)) && host.Kind == TargetCard && !g.unattachedEquipmentMayEquipLocked(c, host.ID) {
		g.emitAttachSkippedLocked(attachmentID, host, "this permanent can't be attached to that host")
		return nil
	}
	// CR 701.3d: moving an attachment off one permanent or player onto
	// another makes it "become unattached" from the first, so a "whenever
	// this Equipment becomes unattached from a permanent" ability
	// (Grafted Exoskeleton) sees an Equipment re-equipped elsewhere. Only
	// a move to a different object: onto the host it is on, nothing
	// happened (CR 701.3b).
	oldHost, leftOld := c.AttachedTo, moved && c.IsAttached() && c.AttachedTo != host
	// Read before the first event: a listener may reshape the battlefield
	// slice c points into.
	actor, kind := c.Controller, attachmentKindOf(c)
	c.AttachedTo = host
	c.AttachedEpoch = hostEpoch
	c.AttachedPinned = host.Kind == TargetCard
	// CR 701.3b-c: onto the host it is already on, the effect does nothing,
	// so the attachment keeps its timestamp. A new one would bring back what
	// a later "loses all abilities" took from the host.
	if moved {
		c.AttachedAt = timeNowUnixNano()
	}
	if leftOld {
		g.EmitEvent(Event{
			Kind:   EventUnattach,
			Actor:  actor,
			Source: attachmentID,
			CardID: attachmentID,
			Target: oldHost.ID,
		})
	}
	g.EmitEvent(Event{
		Kind:   EventAttach,
		Actor:  actor,
		Source: attachmentID,
		CardID: attachmentID,
		Target: host.ID,
		// #4444: what it is, for the log's line and the client's cue, and
		// whether it moved at all (CR 701.3b: onto the host it is already
		// on, the effect does nothing).
		Label:           kind,
		AlreadyAttached: !moved,
	})
	// #2709: the attachment's "As this Equipment becomes attached to a
	// creature, …" clause (Dinosaur Headdress). Not for a re-attach to
	// the host it is already on: CR 701.3b, that attach does nothing,
	// so nothing became attached.
	//
	// Not for an off-battlefield host either (ADR 0154 decision 2): "As
	// this becomes attached to a creature" reads a permanent.
	if moved && host.Kind == TargetCard && !offBattlefield {
		g.runAsAttachedLocked(attachmentID)
	}
	return nil
}

// attachmentKindOf names what an attaching permanent is, on
// EventAttach's Label (#4444): "Aura" (CR 303.4), "Equipment" (CR 301.5)
// or "Fortification" (CR 301.6), from its effective subtypes, and empty
// for anything else. An Aura is named first: a bestowed Aura or a Licid
// is an Aura however else it is typed.
func attachmentKindOf(c *Card) string {
	switch {
	case c.IsAura():
		return "Aura"
	case c.HasSubtype("Equipment"):
		return "Equipment"
	case c.HasSubtype("Fortification"):
		return "Fortification"
	}
	return ""
}

// attachmentLegalOnLocked asks CR 704.5m/n's question of the attachment
// as if it were attached to `host` (with the host's epoch, which only an
// off-battlefield host is judged by here), without attaching it. The
// probe is unpinned: it asks about the host as it is now, so the #3159
// pin, which asks whether the host is still the object a link was made
// to, has nothing to say.
//
// Caller must hold g.mu.
func (g *Game) attachmentLegalOnLocked(c *Card, host TargetRef, epoch int) bool {
	probe := *c
	probe.AttachedTo = host
	probe.AttachedEpoch = epoch
	probe.AttachedPinned = false
	return g.attachmentLegalLocked(&probe)
}

// AttachLegalForEffect reports whether the attachment on the battlefield
// could legally be attached to the permanent `host` (CR 701.3b): an
// Aura's enchant clause and protection, an Equipment's creature-only
// rule. A card offering the choice of where to move an attachment
// (Autumn-Tail, Kitsune Sage) lists only the hosts this admits. False
// when either is not on the battlefield.
//
// Caller must hold g.mu.
func (g *Game) AttachLegalForEffect(attachmentID, host uuid.UUID) bool {
	c := findBattlefieldCard(g, attachmentID)
	if c == nil || c.InstanceID == host || findCardOnBattlefield(g, host) < 0 {
		return false
	}
	return g.attachmentLegalOnLocked(c, TargetRef{Kind: TargetCard, ID: host}, 0)
}

// runAsAttachedLocked runs the attachment's "As this <permanent>
// becomes attached to …" clause (#2709, Dinosaur Headdress): a static
// ability that applies as the attach happens, off the stack, the way
// AsTransformsInto runs as a permanent turns over (runAsTransformsIntoLocked
// is the model, error handling included). The clause reads the host off
// the attachment's AttachedTo.
//
// Caller must hold g.mu.
func (g *Game) runAsAttachedLocked(attachmentID uuid.UUID) {
	card := findBattlefieldCard(g, attachmentID)
	if card == nil {
		return
	}
	d := catalogDef(catalogAbilityKeyOf(card))
	if d == nil || d.AsAttached == nil {
		return
	}
	if err := d.AsAttached(g, attachmentID); err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Source:   attachmentID,
			ErrorMsg: err.Error(),
		})
	}
}

// AttachSourceForEffect is "attach this permanent to <host>" as one of
// its OWN abilities resolves: equip (CR 702.6a) is the printed case,
// and fortify (CR 702.67a) and reconfigure (CR 702.151a) are the same
// sentence for a Fortification and an Equipment creature. Reconfigure
// resolves here since #2639; fortify lands on this when it arrives.
//
// It is AttachForEffect plus the one question the primitive cannot ask
// for itself: is `item`'s source still the permanent whose ability
// this is? CR 702.6a can only attach the Equipment, so an Equipment
// that has left the battlefield attaches nothing — and neither does a
// card with the same ID that has come back as a new object (CR 400.7).
// Both read as gone through AbilitySourceGoneForEffect, both are a
// quiet EventAttachSkipped, and in both the ability still resolved and
// the target is simply untouched.
//
// The TARGET's own CR 608.2b re-check is the caller's, not this
// function's: effects.AttachSourceToTarget iterates the targets that
// are still legal, and an equip whose only target is gone has already
// been countered by game rules before this is reached.
//
// Caller must hold g.mu.
func (g *Game) AttachSourceForEffect(item *StackItem, host TargetRef) error {
	if item == nil {
		return ErrInvalidParam
	}
	if g.AbilitySourceGoneForEffect(item) {
		g.emitAttachSkippedLocked(item.SourceCardID, host,
			"the ability's source is no longer the permanent it was activated from")
		return nil
	}
	if host.Kind == TargetCard && g.TriggerSubjectIsNewObjectForEffect(item, host.ID) {
		g.emitAttachSkippedLocked(item.SourceCardID, host,
			"the permanent the ability triggered for is a new object")
		return nil
	}
	return g.AttachForEffect(item.SourceCardID, host)
}

// emitAttachSkippedLocked is the one breadcrumb for CR 701.3b's "the
// attachment doesn't happen". `why` is the reason, on Label, so a
// stall dump or a soak trace can tell the three cases apart without
// re-deriving them from the board.
//
// Actor is left unset: the would-be attachment may not be on the
// battlefield at all, and Card.Controller is only meaningful there.
//
// Caller must hold g.mu.
func (g *Game) emitAttachSkippedLocked(attachmentID uuid.UUID, host TargetRef, why string) {
	g.EmitEvent(Event{
		Kind:   EventAttachSkipped,
		Source: attachmentID,
		CardID: attachmentID,
		Target: host.ID,
		Label:  why,
	})
}

// UnattachForEffect breaks the link, leaving the permanent on the
// battlefield. Unattaching something that is not attached is a no-op
// rather than an error, so a catalog effect can call it
// unconditionally.
//
// This is the Equipment half of CR 704.5n by hand. It is NOT how an
// Aura leaves play — an Aura with no legal host goes to its owner's
// graveyard (CR 704.5m), which the state-based action handles.
//
// Caller must hold g.mu.
func (g *Game) UnattachForEffect(attachmentID uuid.UUID) error {
	idx := findCardOnBattlefield(g, attachmentID)
	if idx < 0 {
		return ErrCardNotFound
	}
	c := &g.Battlefield.Cards[idx]
	if !c.IsAttached() {
		return nil
	}
	host := c.AttachedTo
	// ADR 0141, CR 702.103f: a bestowed Aura that becomes unattached
	// ceases to be bestowed, and is an enchantment creature again.
	g.unbestowLocked(c)
	c.AttachedTo = TargetRef{}
	c.AttachedAt = 0
	c.AttachedEpoch = 0
	c.AttachedPinned = false
	g.EmitEvent(Event{
		Kind:   EventUnattach,
		Actor:  c.Controller,
		Source: c.InstanceID,
		CardID: c.InstanceID,
		Target: host.ID,
	})
	return nil
}

// AttachedHostOf returns the host card of an attachment, or nil when
// it is unattached, attached to a player, or attached to something
// that is no longer on the battlefield. The pointer aliases into
// g.Battlefield.Cards and is only valid until the next mutation.
//
// Caller must hold g.mu (read or write).
func (g *Game) AttachedHostOf(c *Card) *Card {
	if c == nil || c.AttachedTo.Kind != TargetCard {
		return nil
	}
	idx := findCardOnBattlefield(g, c.AttachedTo.ID)
	if idx < 0 {
		return nil
	}
	return &g.Battlefield.Cards[idx]
}

// AttachmentsOf is the reverse lookup: every battlefield permanent
// currently attached to `hostID`. A linear scan of the battlefield
// rather than a second index, because the battlefield is tens of
// cards and a second data structure is a second thing that can
// disagree with the first.
//
// Caller must hold g.mu (read or write).
func (g *Game) AttachmentsOf(hostID uuid.UUID) []uuid.UUID {
	if g.Battlefield == nil || hostID == uuid.Nil {
		return nil
	}
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].IsAttachedTo(hostID) {
			out = append(out, g.Battlefield.Cards[i].InstanceID)
		}
	}
	return out
}

// attachmentLegalLocked answers CR 704.5m/n's question for one card:
// may this attachment stay where it is?
//
// The two card kinds ask different questions, and flattening them
// would be a rules bug:
//
//   - An AURA's "enchant" clause is an ongoing legality condition
//     (CR 303.4c), so the answer is the card's own TargetSpec — the
//     literal same predicate the cast used at announce and again at
//     the CR 608.2b re-check. Evaluated WITHOUT the protection-style
//     keyword gate: CR 704.5m asks about the enchant restriction,
//     not about targeting, so a creature that gains hexproof does
//     not shrug off the Pacifism already on it.
//   - EQUIPMENT gets the flat CR 301.5c rule instead, and
//     deliberately not its equip clause: equip says "creature you
//     control", but that restriction applies only while activating.
//     Control of the creature may change afterwards and the
//     Equipment stays put; only "is it still a creature" matters —
//     and, for an Equipment that prints "can be attached only to …"
//     (Konda's Banner, CardDef.AttachOnlyTo, #5846), whether the host
//     still meets that clause, which is a condition on what it equips
//     and not on the activation.
//
// A card with no catalog TargetSpec (a sandbox Aura, a fixture)
// falls back to the same structural check as Equipment, which keeps
// the uncatalogued case sane rather than dropping it in a graveyard.
//
// Caller must hold g.mu. Must run AFTER the layer recompute — every
// type test here reads effective characteristics.
func (g *Game) attachmentLegalLocked(c *Card) bool {
	if c == nil {
		return true
	}
	if !c.IsAttached() {
		// CR 704.5m's OTHER half: "or is not attached to an object or
		// player". An Aura on the battlefield attached to NOTHING is
		// as illegal as one attached to something it may not enchant,
		// and the rule says so in the same sentence. Missing it left
		// a permanently-illegal board state reachable — an Aura put
		// onto the battlefield by an effect that does not say
		// "attached to" (Brilliant Restoration, Carmen) sat there
		// forever doing nothing, which no sequence of legal plays can
		// produce in paper.
		//
		// Scoped to Auras the catalog knows an enchant clause for,
		// for the same reason the attached branch below is: an
		// UNCATALOGUED Aura is a manual object in this sandbox. It is
		// cast with no target through the free-form picker
		// (attachResolvedAuraLocked documents that path), it attaches
		// to nothing, and a player is tracking it by hand. Sweeping
		// it into a graveyard would delete a card the table is using.
		// A catalogued Aura always acquires its host at resolution,
		// so reaching here means an effect put it onto the
		// battlefield without one.
		// A Role token has no enchant clause in the catalog (a token
		// has no TargetSpec) but is created attached and is as
		// illegal unattached as any other Aura (CR 704.5m, CR 303.7).
		//
		// One exception: an Aura whose controller is being asked where
		// it goes. "As this permanent transforms into Curse of Leeches,
		// attach it to a player" leaves the Aura unattached for as
		// long as the question is open, and nothing is illegal about
		// that yet (attach_transform.go).
		if g.attachPromptOpenForLocked(c.InstanceID) {
			return true
		}
		// ADR 0141, CR 702.103f: a bestowed Aura attached to nothing is
		// not legal either. attachmentSBALocked keeps it on the
		// battlefield as a creature rather than burying it.
		if c.Bestowed {
			return false
		}
		// #3156: an Aura with the swapped clause has an enchant ability
		// the catalog's Targets don't carry. Necromancy becomes an Aura
		// through its own trigger and prints no enchant clause, so one
		// whose creature never came back is attached to nothing and is
		// as illegal as any other.
		if c.EnchantSwapped && c.IsAura() {
			return false
		}
		// ADR 0154's 2026-10-23 amendment: a card that returned as an Aura
		// prints no clause on its Targets, so the exemption below would keep
		// one that is attached to nothing. It is as illegal as any Aura.
		if c.ReturnedAura && c.IsAura() {
			return false
		}
		return !c.IsAura() || (TargetSpecFor(catalogKeyOf(c)) == nil && !c.IsRole())
	}
	// CR 303.4d: an Aura that's also a creature can't enchant anything
	// (a Rancor that Mycosynth Lattice made an artifact, under March of
	// the Machines). attachmentSBALocked unattaches it and puts it into its
	// owner's graveyard; a bestowed Aura ceases to be bestowed as it becomes
	// unattached, so it is no Aura by then and stays (CR 702.103f, 704.5p).
	// Equipment has a rule of its own (CR 301.5c), and isn't asked here.
	if c.IsAura() && c.IsCreature() {
		return false
	}
	// CR 801.8, 801.9 (an Emperor table, ADR 0250 §11): an Aura can't
	// enchant, and an Equipment or Fortification can't equip or fortify,
	// an object or player outside its controller's range of influence.
	// attachmentSBALocked gives each its own outcome (CR 704.5m, 704.5n).
	if !g.attachmentWithinInfluenceLocked(c) {
		return false
	}
	// CR 702.16c-d: a permanent with protection from a quality can't
	// be enchanted, equipped or fortified by anything WITH that
	// quality. Checked here, ahead of the catalogued-Aura branch
	// below, because that branch answers with the Aura's own enchant
	// clause and returns — a Pacifism's "target creature" is happily
	// satisfied by a creature that has just gained protection from
	// white, and the rule would never be asked.
	//
	// The test is against the ATTACHMENT, not against its controller:
	// a red Aura falls off a pro-red creature whoever controls it.
	//
	// The two outcomes are already right and are not this function's
	// business: attachmentSBALocked sends an illegal Aura to the
	// graveyard (CR 704.5m) and merely unattaches an illegal
	// Equipment or Fortification (CR 704.5n). #662.
	if c.AttachedTo.Kind == TargetCard {
		if idx := findCardOnBattlefield(g, c.AttachedTo.ID); idx >= 0 {
			host := &g.Battlefield.Cards[idx]
			// CR 702.16n: an instance that "doesn't remove this Aura"
			// (or "doesn't remove Auras") is skipped for this Aura; any
			// other instance of the same quality still counts (#4843).
			if HasProtection(host) && ProtectedFromAttachment(g, host, c) {
				return false
			}
			// CR 704.5n: an Equipment attached to a permanent that
			// can't be equipped is illegal and becomes unattached.
			if isEquipmentAttachment(c) && g.hostCantBeEquippedLocked(host) {
				return false
			}
			// #6203, CR 303.4c: "can't be enchanted" (by other Auras).
			if g.auraBarredFromHostLocked(c, host, false) {
				return false
			}
		}
	}
	// CR 702.16i's attachment half: the host may be a PLAYER, and a
	// player with protection from everything can't be enchanted by an
	// Aura (#1197, ADR 0072's 2026-09-22 amendment). "Enchant player"
	// is Curse of Opulence's clause and the reason Card.AttachedTo is
	// a TargetRef rather than a card ID at all.
	//
	// Equipment and Fortifications never reach this: CR 301.5 and
	// CR 301.6 both attach only to a permanent (a creature or a land,
	// respectively — never a player), so a player host is always an
	// Aura's.
	//
	// The test is against the ATTACHMENT, not against its controller,
	// for the same reason the permanent branch above is.
	if c.AttachedTo.Kind == TargetPlayer {
		if host := g.playerByIDLocked(c.AttachedTo.ID); host != nil {
			if _, refused := g.PlayerProtectedFromLocked(host, SourceCharacteristics(c)); refused {
				return false
			}
		}
	}
	// ADR 0154 decision 4: an Aura that lost its printed clause and
	// gained "enchant creature put onto the battlefield with this Aura"
	// is judged by that clause alone. Read first, as bestow's is.
	if c.EnchantSwapped {
		return g.swappedEnchantAdmitsLocked(c, c.AttachedTo)
	}
	// S9-04: a Commander enchantment follows its commander across the
	// face-up zones, so it is judged before the CR 400.7 epoch pin.
	if ok, judged := g.commanderEnchantmentLegalLocked(c); judged {
		return ok
	}
	// ADR 0154 decision 3, CR 400.7 / CR 303.4c: a host OFF the
	// battlefield (Animate Dead's graveyard card) is the object it was at
	// the attach only while its epoch is unchanged. A card that left the
	// graveyard and came back is a new object the Aura never enchanted.
	//
	// #3159 (ADR 0154's 2026-10-14 amendment): the same for a battlefield
	// host whose link is pinned. A host that left and came back with the
	// same instance ID inside one resolution (Chaos Warp revealing the
	// card it tucked) is a new object, and no state-based check ran while
	// it was gone. Its Auras go to the graveyard (CR 303.4c) and its
	// Equipment becomes unattached (CR 301.5c), through the ordinary
	// CR 704.5m/n branches of attachmentSBALocked; a bestowed Aura
	// unbestows there (CR 702.103f).
	if c.AttachedTo.Kind == TargetCard {
		if hi := findCardOnBattlefield(g, c.AttachedTo.ID); hi < 0 {
			if epoch := g.cardObjectEpochLocked(c.AttachedTo.ID); epoch < 0 || epoch != c.AttachedEpoch {
				return false
			}
		} else if c.AttachedPinned && g.Battlefield.Cards[hi].ObjectEpoch != c.AttachedEpoch {
			return false
		}
	}
	// ADR 0141, CR 702.103b: a bestowed Aura's enchant clause is the
	// enchant creature it gained, not its card's own (it prints none).
	if c.Bestowed {
		return g.bestowedAttachmentLegalLocked(c)
	}
	if c.IsAura() {
		if spec := auraEnchantSpecOf(c); spec != nil {
			// The enchant clause is the Aura's own text, so its words read
			// as that text now says them (CR 612.2, #3872): Utopia
			// Sprawl's "Enchant Forest" under a Magical Hack is "Enchant
			// Island", and on a Forest it is put into its owner's
			// graveyard (CR 704.5m).
			src := SourceChooser(c.Controller)
			src.text = c.TextWords
			return g.specMatchLocked(src, spec, c.AttachedTo, false)
		}
	} else if !c.HasSubtype("Equipment") && !c.HasSubtype("Fortification") {
		// CR 704.5p: a battle or creature that is attached to an
		// object or player becomes unattached and stays on the
		// battlefield, and so does any other permanent that is neither
		// an Aura, an Equipment nor a Fortification. (Paraphrased, and
		// the sentence split is from memory: no copy of the pinned
		// edition was available when #2586 added the creature half.
		// Check it against the TXT.) The creature half is Leeching
		// Lurker: Curse of Leeches turns over into a creature at night
		// while attached to a player, and the creature must let go. A
		// creature that is an Aura is the Aura branch above, an
		// Equipment creature the reconfigure branch below. The
		// general rule exists for the permanent that STOPS being one
		// of those three while
		// attached, which in this catalog means a Song of the
		// Dryads: "enchanted permanent is a colorless Forest land"
		// turns an opposing Control Magic or Bonesplitter into a
		// land, and Song's 2014-11-07 ruling says it "becomes
		// unattached from whatever it was attached to".
		//
		// Effective types, not printed: a Forest that used to be an
		// Equipment is not one. Returning false here routes it to
		// the unattach branch of attachmentSBALocked rather than to
		// a graveyard — c.IsAura() is false, so CR 704.5m does not
		// claim it, which is exactly the difference between 704.5p
		// and 704.5m.
		//
		// This is #669's other half. Ability removal used to hand
		// the stolen creature back by silencing the Control Magic in
		// every layer, which is not a rule (CR 613.6 says layer 2
		// has already happened by the time layer 4 or 6 removes
		// anything). The creature comes back because "enchanted
		// creature" stops existing, and that needs this.
		return false
	}
	switch c.AttachedTo.Kind {
	case TargetPlayer:
		p := g.playerByIDLocked(c.AttachedTo.ID)
		return p != nil && !p.Eliminated
	case TargetCard:
		idx := findCardOnBattlefield(g, c.AttachedTo.ID)
		if idx < 0 {
			return false
		}
		// CR 301.5c — an Equipment can only be attached to a
		// creature. Effective, not printed: a creature that stopped
		// being a creature drops its sword.
		// CR 301.6: a Fortification attaches to a land instead, and
		// falls off a permanent that stops being one (CR 704.5n). One that
		// is also a creature can't fortify a land, and reconfigure is no
		// exception here: that is an Equipment's (CR 301.5c).
		if isFortificationAttachment(c) {
			return g.Battlefield.Cards[idx].IsLand() && !c.IsCreature()
		}
		if !g.Battlefield.Cards[idx].IsCreature() {
			return false
		}
		// CR 301.5c again: an Equipment that is also a creature can't
		// equip a creature unless it has reconfigure (#2639). An
		// animated Equipment falls off; an attached reconfigure
		// Equipment is not a creature at all (CR 702.151b), and one
		// that a later effect animates stays. See reconfigure.go.
		if isEquipmentAttachment(c) {
			// #5846: the Equipment's own "can be attached only to"
			// clause (Konda's Banner), judged against the host as it is
			// now, so a creature that stops being legendary drops the
			// Banner (CR 301.5c, CR 704.5n).
			if !g.equipmentAttachOnlyAdmitsLocked(c, c.AttachedTo) {
				return false
			}
			return equipmentCreatureMayEquipLocked(c)
		}
		return true
	}
	return false
}

// hostTakesAnyNumberOfRolesLocked reports whether the permanent `host` has "any
// number of Role enchantments can be attached to" it (Characteristic.
// AnyNumberOfRoles, Maeve, Wearer of Many Hats), so CR 704.5z's one Role per
// controller does not apply to it. Caller must hold g.mu.
func (g *Game) hostTakesAnyNumberOfRolesLocked(host uuid.UUID) bool {
	i := findCardOnBattlefield(g, host)
	if i < 0 {
		return false
	}
	c := &g.Battlefield.Cards[i]
	return c.effective != nil && c.effective.AnyNumberOfRoles
}

// attachmentSBALocked is the CR 704.5m / 704.5n state-based action.
// Returns true if it changed anything, which keeps the SBA loop
// spinning for another pass.
//
// Three outcomes, from two rules:
//
//	704.5n  Equipment attached to an illegal permanent  → unattach
//	704.5m  Aura attached to an illegal object/player   → graveyard
//	704.5m  Aura attached to NOTHING                    → graveyard
//
// Runs from stateBasedActionsLocked immediately after the layer
// recompute and before the destruction pre-pass, so that a creature
// which becomes lethally damaged BECAUSE its +2/+2 Aura fell off
// dies in the same settling rather than surviving a round.
//
// Illegal attachments are collected before any of them is acted on:
// routing an Aura to a graveyard mutates g.Battlefield.Cards
// underneath the iteration, and CR 704.3 wants the whole set
// evaluated against one snapshot of the game state anyway.
//
// Caller must hold g.mu.
func (g *Game) attachmentSBALocked() bool {
	if g.Battlefield == nil {
		return false
	}
	type doomedAttachment struct {
		id   uuid.UUID
		aura bool
		// bestowed is CR 702.103f's exception to 704.5m: a bestowed
		// Aura becomes unattached and stays (ADR 0141).
		bestowed bool
		// creature is CR 303.4d's Aura that's also a creature, which
		// becomes unattached before it is put into the graveyard.
		creature bool
	}
	var doomed []doomedAttachment
	// S9-04: a Commander enchantment's link follows its commander to the
	// object it is now (attach_commander.go).
	g.followCommandersLocked()
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		// NOT gated on IsAttached: CR 704.5m's condition is "attached
		// to an illegal object or player, OR not attached to an
		// object or player", and the second disjunct is the one an
		// unattached Aura fails. attachmentLegalLocked owns both.
		if g.attachmentLegalLocked(c) {
			continue
		}
		// An Aura whose move to the graveyard is waiting on an answer
		// (its owner ordering Rest in Peace and Dauthi Voidwalker) is
		// still here and still illegal. The move is already asked, as for
		// a doomed creature (#605): asking again would put the same
		// question once per pass of the loop.
		if g.zoneChangePausedLocked(c.InstanceID) {
			continue
		}
		doomed = append(doomed, doomedAttachment{id: c.InstanceID, aura: c.IsAura(), bestowed: c.Bestowed, creature: c.IsCreature()})
	}
	// CR 704.5z: a permanent with two or more Roles controlled by the
	// same player keeps only the newest of that player's Roles on it;
	// the rest go to their owners' graveyards. Newest is the latest
	// attach timestamp (CR 303.7a, 613.7e), board order breaking a tie.
	doomedSet := make(map[uuid.UUID]bool, len(doomed))
	for _, d := range doomed {
		doomedSet[d.id] = true
	}
	type roleKey struct{ host, controller uuid.UUID }
	newest := map[roleKey]int{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if doomedSet[c.InstanceID] || !c.IsRole() || c.AttachedTo.Kind != TargetCard || g.hostTakesAnyNumberOfRolesLocked(c.AttachedTo.ID) {
			continue
		}
		k := roleKey{c.AttachedTo.ID, c.Controller}
		if j, ok := newest[k]; !ok || c.AttachedAt >= g.Battlefield.Cards[j].AttachedAt {
			newest[k] = i
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if doomedSet[c.InstanceID] || !c.IsRole() || c.AttachedTo.Kind != TargetCard || g.hostTakesAnyNumberOfRolesLocked(c.AttachedTo.ID) {
			continue
		}
		if newest[roleKey{c.AttachedTo.ID, c.Controller}] != i && !g.zoneChangePausedLocked(c.InstanceID) {
			doomed = append(doomed, doomedAttachment{id: c.InstanceID, aura: true})
		}
	}
	if len(doomed) == 0 {
		return false
	}
	for _, d := range doomed {
		// Re-find every pass: a previous iteration may have moved
		// cards out from under the index.
		idx := findCardOnBattlefield(g, d.id)
		if idx < 0 {
			continue
		}
		c := &g.Battlefield.Cards[idx]
		// ADR 0141, CR 702.103f: a bestowed Aura attached to an illegal
		// object, or to nothing, becomes unattached and ceases to be
		// bestowed, which is an exception to CR 704.5m. Cleared before
		// the unattach is announced, so a listener sees the enchantment
		// creature it now is. A 0/0 then dies to CR 704.5f on the next
		// pass of the loop.
		if d.bestowed {
			g.unbestowLocked(c)
		}
		// An Aura that was never attached has no link to break and no
		// unattach to announce — emitting one would put a "became
		// unattached from nobody" line in the game log and bump the
		// layer version for a change that did not happen.
		if c.IsAttached() {
			host := c.AttachedTo
			controller := c.Controller
			// CR 704.8: an Aura this check puts into a graveyard is last
			// known as it was before the check, still attached, so "when
			// this Aura leaves the battlefield, enchanted permanent's
			// controller sacrifices it" (Reality Acid) finds its host. The
			// move clears the link, as it does for a destroyed Aura.
			if !d.aura || d.bestowed || d.creature {
				c.AttachedTo = TargetRef{}
				c.AttachedAt = 0
				c.AttachedEpoch = 0
				c.AttachedPinned = false
			}
			g.EmitEvent(Event{
				Kind:   EventUnattach,
				Actor:  controller,
				Source: d.id,
				CardID: d.id,
				Target: host.ID,
			})
		}
		if d.aura && !d.bestowed {
			// CR 704.5m. Routed through the normal battlefield-leave
			// path, so the CR 614 replacement pipeline and the
			// commander-zone built-in both apply — an enchantment
			// commander that is an Aura comes out right for free.
			_ = g.routeBattlefieldCardToOwnerGraveyardLocked(d.id)
		}
		// CR 704.5n is the else branch and it is already done: the
		// link is cleared and the Equipment stays put.
	}
	return true
}

// attachResolvedAuraLocked is the Aura half of "how attachment
// happens" (ADR 0036 decision 3a): an Aura is cast targeting
// (CR 303.4a) and enters the battlefield already attached to what it
// targeted. Called from resolveTopOfStackLocked once the permanent
// has landed, with the StackItem that carried the target.
//
// Keyed on the CARD TYPE, not on a catalog opt-in. Attachment is a
// rule of the type "Enchantment — Aura", not a property of an
// individual card, so an uncatalogued Aura played in the sandbox
// also attaches to whatever its controller picked. A `Spec.Enchant`
// opt-in would buy nothing the card's existing Spec.Targets clause
// does not already say.
//
// Silent on every path that does not apply — a non-Aura permanent,
// an Aura cast with no target (the free-form sandbox picker), an
// Aura with more than one target slot. The CR 608.2b re-check has
// already countered an Aura whose only target went away, so a
// surviving item's slot is known good.
//
// Caller must hold g.mu.
func (g *Game) attachResolvedAuraLocked(cardID uuid.UUID, item *StackItem) {
	if item == nil {
		return
	}
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 || !g.Battlefield.Cards[idx].IsAura() {
		return
	}
	host, ok := singleAuraHost(item.Targets)
	if !ok {
		return
	}
	_ = g.AttachForEffect(cardID, host)
}

// AttachedToSourceOKForEffect answers TargetSpec.AttachedToSource and
// TargetSpec.SourceAttachedTo for one candidate of a sacrifice clause: true
// when the clause carries neither flag, otherwise true only when `candidate`
// is attached to the permanent paying the cost (`sourceID`), or, for
// SourceAttachedTo, when the permanent paying the cost is attached to
// `candidate` ("Sacrifice enchanted creature"). One answer for the payment
// validator, the legal enumerator and the protocol view.
// Caller must hold g.mu.
func (g *Game) AttachedToSourceOKForEffect(spec *TargetSpec, sourceID, candidate uuid.UUID) bool {
	if spec == nil || (!spec.AttachedToSource && !spec.SourceAttachedTo) {
		return true
	}
	c := findBattlefieldCard(g, candidate)
	if c == nil {
		return false
	}
	if spec.AttachedToSource && !c.IsAttachedTo(sourceID) {
		return false
	}
	if spec.SourceAttachedTo {
		src := findBattlefieldCard(g, sourceID)
		if src == nil || !src.IsAttachedTo(candidate) {
			return false
		}
	}
	return true
}

// isFortificationAttachment reports whether the permanent attaches as a
// Fortification (CR 301.6): a Fortification by its effective subtypes, not
// an Aura and not also an Equipment.
func isFortificationAttachment(c *Card) bool {
	return c.HasSubtype("Fortification") && !c.IsAura() && !c.HasSubtype("Equipment")
}

// isEquipmentAttachment reports whether the permanent attaches as an
// Equipment (CR 301.5): an Equipment by its effective subtypes and not an
// Aura, which its enchant clause judges instead.
func isEquipmentAttachment(c *Card) bool {
	return c.HasSubtype("Equipment") && !c.IsAura()
}

// equipmentAttachOnlyAdmitsLocked asks an Equipment's own "<this> can be
// attached only to <a quality>" (CardDef.AttachOnlyTo, Konda's Banner's
// "a legendary creature", #5846) of `host`. True when the Equipment has
// no such clause.
//
// The clause is a static ability of the Equipment, read off its rules
// text (catalogKeyOf, as an Aura's enchant clause is), so a copy of the
// Banner has it and an Equipment that has lost all its abilities
// (CR 613.1f) does not. It is a predicate over the host, not a target:
// hexproof and the like are not asked, and protection is
// attachmentLegalLocked's own check.
//
// Caller must hold g.mu. Reads effective characteristics, so it runs
// after the layer recompute like the rest of attachmentLegalLocked.
func (g *Game) equipmentAttachOnlyAdmitsLocked(c *Card, host TargetRef) bool {
	if c.HasLostAllAbilities() {
		return true
	}
	d := catalogDef(catalogKeyOf(c))
	if d == nil || d.AttachOnlyTo == nil {
		return true
	}
	src := SourceChooser(c.Controller)
	src.text = c.TextWords
	return g.specMatchLocked(src, d.AttachOnlyTo, host, false)
}

// unattachedEquipmentMayEquipLocked asks the two halves of CR 704.5n's test
// that hold for every way of attaching an Equipment: one that is also a
// creature can't equip unless it has reconfigure (CR 301.5c), and a permanent
// with protection from the Equipment can't be equipped by it (CR 702.16d).
// The rest of the test ("is the host a creature?") is not asked, because
// "equip planeswalker" attaches to a noncreature (CR 702.6e). A
// Fortification answers the same two: one that is also a creature can't
// fortify (CR 301.6), and protection stops it (CR 702.16d).
//
// Caller must hold g.mu with fresh layers.
func (g *Game) unattachedEquipmentMayEquipLocked(c *Card, host uuid.UUID) bool {
	if isFortificationAttachment(c) {
		if c.IsCreature() {
			return false
		}
	} else if !equipmentCreatureMayEquipLocked(c) {
		return false
	}
	h := findBattlefieldCard(g, host)
	return h == nil || !HasProtection(h) || !ProtectedFromAttachment(g, h, c)
}

// hostCantBeEquippedLocked reports whether `host` carries "can't be
// equipped" (Goblin Brawler). False for no host.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) hostCantBeEquippedLocked(host *Card) bool {
	return host != nil && ThirdRestrictionsOn(host).Has(CantBeEquipped)
}

// attachmentWithinInfluenceLocked reports whether c's host is within the
// range of influence of c's controller (CR 801.8, 801.9): a permanent by
// its controller (CR 801.2d), a player by their seat. Always true at a
// table without limited ranges.
//
// Caller must hold g.mu.
func (g *Game) attachmentWithinInfluenceLocked(c *Card) bool {
	if !g.emperorInPlayLocked() {
		return true
	}
	switch c.AttachedTo.Kind {
	case TargetCard:
		if host := findBattlefieldCard(g, c.AttachedTo.ID); host != nil {
			return g.objectWithinInfluenceLocked(c.Controller, host, ZoneBattlefield)
		}
	case TargetPlayer:
		return g.WithinInfluenceLocked(c.Controller, c.AttachedTo.ID)
	}
	return true
}
