package game

import (
	"github.com/google/uuid"
)

// spell_becomes.go — S82 GAP11 seam S11-02 (#6479), ADR 0238: spells that
// become other cards.
//
//	Transcantation        "Target instant or sorcery spell becomes a copy
//	                       of Lightning Bolt. Its controller may choose new
//	                       targets for it."
//	Kallist Rhoka         "When you cast Kallist Rhoka, you may choose a
//	                       creature or planeswalker on the battlefield.
//	                       Kallist Rhoka becomes a copy of that creature or
//	                       planeswalker, and that creature or planeswalker
//	                       becomes a copy of Kallist Rhoka."
//	Banned Eldraine Card  "As an additional cost to play Banned Eldraine
//	                       Card, pay {B}, {3}{R}{G}, ... It becomes a copy
//	                       respectively of Cauldron Familiar, ... for the
//	                       rest of the game in all zones."
//
// All three are the S8-25 cast-as object (cast_as.go) made at a new moment.
// A card cast as another card keeps its own printed values on Card.CastAs
// and carries the other card's on its flat printed fields, so every reader
// (the catalog key, the target clause, the resolution, the layer pass, the
// wire) sees the other card without knowing about it. That record already
// survives the one move CR 400.7a keeps (a permanent spell resolving onto
// the battlefield) and ends with every other move (castAsAfterMove). Here:
//
//   - A spell already on the stack becomes a copy (SpellBecomesCopyForEffect):
//     the record is written onto the spell card as it is on the stack, not
//     before a cast. An instant or sorcery that becomes Lightning Bolt goes
//     to its owner's graveyard as itself; a creature spell that becomes a
//     copy of a permanent enters as that copy and stays it while it is on
//     the battlefield (CR 400.7a).
//   - A spell that becomes a catalog card takes that card's target clause
//     and resolution (SpellBecomesCatalogCardForEffect): the item's modes,
//     X and division belong to the text it no longer has and are dropped,
//     its targets are kept slot for slot under the new clause where there
//     is room (CR 707.10c's "leave any number of the targets unchanged"),
//     and its controller is offered CR 115.7d's new-targets prompt.
//   - A cast-as record marked RestOfGame never ends (Banned Eldraine Card):
//     no move restores the card, so it is the other card in every zone for
//     the rest of the game. It is written as the spell becomes cast, by the
//     branch of an either/or additional cost the caster paid
//     (AdditionalCost.BecomesForRestOfGame), before EventCast.
//
// Data only: a bool on CastAsRecord and a string on AdditionalCost, both
// additive on disk. No func is stored on the Game, so the closure census
// does not move.

// stackSpellCardLocked finds a spell card on the stack, in place, with its
// item. Nil when `spellID` names no spell there.
func (g *Game) stackSpellCardLocked(spellID uuid.UUID) (*Card, *StackItem) {
	if g.Stack == nil {
		return nil, nil
	}
	item := g.StackMeta[spellID]
	if item == nil || item.Kind != StackItemSpell {
		return nil, nil
	}
	for i := range g.Stack.Cards {
		if g.Stack.Cards[i].InstanceID == spellID {
			return &g.Stack.Cards[i], item
		}
	}
	return nil, nil
}

// becomeLocked writes `v` onto `c` as a cast-as object: its own values are
// kept on the record (once: a card already cast as another keeps its own),
// and the card-carried ability slices are `carried`'s, as a copy of a token
// needs (applyCopy). A record only declared, or lasting until end of turn,
// becomes the new effect's, which has no end of its own.
func (g *Game) becomeLocked(c *Card, v PrintedValues, carried Card, restOfGame bool) {
	if c.CastAs == nil {
		c.CastAs = &CastAsRecord{
			Own:    printedValuesOf(*c),
			Source: ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch},
			By:     c.Controller,
		}
	}
	c.CastAs.Declared = false
	c.CastAs.UntilEndOfTurn = false
	c.CastAs.RestOfGame = c.CastAs.RestOfGame || restOfGame
	// A spell is never a token; a token's values copied onto a card
	// spell lose the token status (#4296).
	c.setPrintedValues(v.withTokenStatus(IsTokenPtr(c)))
	c.ManaAbilities = append([]ManaAbilityShape(nil), carried.ManaAbilities...)
	c.ActivatedAbilities = append([]ActivatedAbilityShape(nil), carried.ActivatedAbilities...)
	g.layerVersion.Add(1)
}

// SpellBecomesCopyForEffect makes the spell `spellID` on the stack a copy
// of the values `v` (CR 707.2), indefinitely: "Kallist Rhoka becomes a copy
// of that creature". `carried` is the object the values came from, read for
// a token's card-carried abilities only. A permanent spell stays the copy as
// the permanent it becomes (CR 400.7a); any other move ends it (CR 400.7).
//
// False, with nothing changed, when no such spell is on the stack.
//
// Caller must hold g.mu (write).
func (g *Game) SpellBecomesCopyForEffect(spellID uuid.UUID, v PrintedValues, carried Card) bool {
	c, item := g.stackSpellCardLocked(spellID)
	if c == nil {
		return false
	}
	g.becomeLocked(c, v, carried, false)
	item.targetSpec = castTargetSpecForItem(catalogKeyOf(c), item)
	item.modeSpec = ModeSpecFor(catalogKeyOf(c))
	g.EmitEvent(Event{Kind: EventCopyApplied, CardID: spellID, Source: carried.InstanceID})
	return true
}

// SpellBecomesCatalogCardForEffect makes the spell `spellID` on the stack a
// copy of the catalog card `oracleID` (CR 707.13's Oracle reference):
// Transcantation's "becomes a copy of Lightning Bolt". The spell takes the
// card's characteristics, its target clause and its resolution. Its modes,
// X and division were choices for the text it had and are dropped (the
// copied card has none to keep: CR 707.2 copies a spell's choices only from
// a spell). Its targets are kept, in order, in the new clause's slots while
// there is room for them; one the new clause would not allow stays, and the
// spell does not resolve if every target it has is illegal (CR 608.2b).
//
// With `newTargets` the spell's controller may then choose new targets for
// it (CR 115.7d): any number left unchanged, every changed one legal. A
// spell left with no target has nothing to change.
//
// False, with nothing changed, when no such spell is on the stack or the
// catalog has no such card.
//
// Caller must hold g.mu (write).
func (g *Game) SpellBecomesCatalogCardForEffect(spellID uuid.UUID, oracleID string, newTargets bool, source uuid.UUID, reason string) bool {
	if CatalogCardPool == nil {
		return false
	}
	t, ok := CatalogCardPool.CatalogCardTemplate(oracleID)
	if !ok {
		return false
	}
	c, item := g.stackSpellCardLocked(spellID)
	if c == nil {
		return false
	}
	old := item.Targets
	g.becomeLocked(c, CopiableValuesOf(t), t, false)
	item.Modes = nil
	item.XValue = 0
	item.Distribution = nil
	item.TargetChoosers = nil
	key := catalogKeyOf(c)
	item.targetSpec = castTargetSpecForItem(key, item)
	item.modeSpec = ModeSpecFor(key)
	item.Targets = keptTargetsUnder(AnnouncedClauses(item.targetSpec, item.modeSpec, nil), old)
	g.EmitEvent(Event{Kind: EventCopyApplied, CardID: spellID, Source: source})
	if newTargets && countRealTargets(item.Targets) > 0 {
		_ = g.OfferRetargetForEffect(RetargetOffer{
			ItemID:   spellID,
			Chooser:  item.Controller,
			Policy:   RetargetChooseNew,
			Optional: true,
			Source:   source,
			Reason:   reason,
		})
	}
	return true
}

// keptTargetsUnder lays a spell's old targets into the slots of its new
// clause list, in order: each step takes as many of them as it may hold
// (at least one), renumbered to its (Mode, Slot). Old targets left over have
// no slot and are dropped; a spliced text's targets stay its own and are not
// laid out again.
func keptTargetsUnder(steps []AnnouncedClause, old []TargetRef) []TargetRef {
	var pool []TargetRef
	var spliced []TargetRef
	for _, r := range old {
		switch {
		case r.Splice != 0:
			spliced = append(spliced, r)
		case r.Kind == TargetCard || r.Kind == TargetPlayer:
			pool = append(pool, r)
		}
	}
	var out []TargetRef
	for _, s := range steps {
		n := s.Clause.Max
		if n < 1 {
			n = 1
		}
		for k := 0; k < n && len(pool) > 0; k++ {
			r := pool[0]
			pool = pool[1:]
			r.Mode, r.Slot = s.Mode, s.Slot
			out = append(out, r)
		}
	}
	return append(out, spliced...)
}

// becomeForRestOfGameLocked is Banned Eldraine Card's "It becomes a copy
// respectively of <card> for the rest of the game in all zones", as the
// spell `cardID` becomes cast with the branch `addCost` paid: the spell, and
// the caller's value copy of it, become the catalog card the branch names,
// and stay it wherever the card goes for the rest of the game. Nothing when
// the branch names no card.
//
// Caller must hold g.mu (write).
func (g *Game) becomeForRestOfGameLocked(cardID uuid.UUID, addCost *AdditionalCost, local *Card) {
	if addCost == nil || addCost.BecomesForRestOfGame == "" || CatalogCardPool == nil {
		return
	}
	t, ok := CatalogCardPool.CatalogCardTemplate(addCost.BecomesForRestOfGame)
	if !ok {
		return
	}
	c, item := g.stackSpellCardLocked(cardID)
	if c == nil {
		return
	}
	g.becomeLocked(c, CopiableValuesOf(t), t, true)
	key := catalogKeyOf(c)
	item.targetSpec = castTargetSpecForItem(key, item)
	item.modeSpec = ModeSpecFor(key)
	if local != nil {
		local.setPrintedValues(CopiableValuesOf(t))
	}
	g.EmitEvent(Event{Kind: EventCopyApplied, CardID: cardID, Source: cardID})
}
