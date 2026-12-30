package game

import "github.com/google/uuid"

// cant_be_countered.go — every "can't be countered" in the engine, read
// at one gate. S23's "This spell can't be countered" rider (Supreme
// Verdict) started it; ADR 0106 §4 (#1806) gives the gate its full
// shape.
//
// NOT A KEYWORD, AND NOT A LAYER EFFECT. Every form of "can't be
// countered" is an effect that modifies the rules of the game rather
// than an object (CR 613.11), so it is applied after the layer pass
// and read at exactly one moment: when something tries to counter a
// spell. That is why none of it is stamped onto the stack item by the
// layer pass's stack step (ADR 0104), and why a static on a permanent
// reaches spells on the stack at all: it is not a characteristic of
// the spell, it is a statement the gate asks about the spell.
//
// THE FIVE SOURCES (ADR 0106 §4 decision 5), asked in this order, the
// first yes winning:
//
//  1. The spell's own printed rider — CatalogCantBeCountered.
//  2. The mana that paid for it (#1547): Cavern of Souls', Delighted
//     Halfling's and Boseiju's "that spell can't be countered" is a
//     spend rider stamped Applied on the item's payment record
//     (mana_spend_rider.go).
//  3. Marks on the spell's stack item — "target spell can't be
//     countered" (Vexing Shusher) and a spent one-use "the next spell
//     you cast" promise (Insist), StackItem.CantBeCountered
//     (counter_shield_grants.go).
//  4. The battlefield statics — "Spells you control can't be
//     countered" (Chimil, the Inner Sun) and its "you cast" and "any
//     player" forms, read off the battlefield on every ask
//     (counterShieldOnBattlefieldLocked, below).
//  5. A player's "this turn" grants on Player.Statics — Veil of
//     Summer, Bound // Determined, Domri, Anarch of Bolas's +1
//     (counterShieldGrantedLocked, counter_shield_grants.go). A
//     one-use promise on the same slice is NOT read here: it is spent
//     at the cast and becomes a source 3 mark.
//
// Every counter verb — CounterTargetForEffect, the to-zone and
// to-library counters, and the put_in_library prompt's
// counterableSpellOnStackLocked — asks spellCantBeCounteredLocked and
// nothing else, and the stack chip (#1553) is drawn from the same
// answer, so a new source added here reaches all of them at once.
//
// A spell that can't be countered is still a legal TARGET for a
// counterspell (CR 101.2: the "can't" only beats the counter itself).
// The counterspell resolves and does nothing; it does not fizzle.
//
// ABILITIES (#2014, ADR 0106's 2026-10-16 amendment). To counter an
// ability is to remove it from the stack too (CR 701.6a), and
// "Spells and abilities can't be countered" (Spider-Punk) says it
// can't happen. The ability half of the gate is
// abilityCantBeCounteredLocked, asked by the same verbs for an
// activated or triggered item. It has one source, the battlefield
// static with Abilities set: no card prints a rider, a turn grant or
// a mark for an ability. A Stifle aimed at a covered ability is
// still a legal target, resolves and does nothing, exactly as a
// Counterspell aimed at a covered spell does.
//
// Not modelled, deliberately: the manual CounterSpell and
// CounterAbility sandbox actions honour none of these sources. They
// are the table's override, not rules verbs.

// CatalogCantBeCountered is the catalog hook the effects package
// wires at init, mirroring CatalogTargetSpec / CatalogModeSpec /
// CatalogAdditionalCost. Nil means no card declares the rider.
var CatalogCantBeCountered func(oracleID string) bool

// spellCantBeCounteredLocked reports whether the spell on the stack
// can't be countered, asking the sources in the order the file comment
// lists.
//
// Caller must hold g.mu with fresh layers (a battlefield static is
// keyed by CatalogAbilityKey and judged against its source's layered
// controller), as hexproofBypassedLocked's callers do. Reads only, so
// the view may ask under the read lock.
func (g *Game) spellCantBeCounteredLocked(spellID uuid.UUID) bool {
	item := g.StackMeta[spellID]
	spell := g.spellCardOnStackLocked(spellID)

	// 1. The spell's own printed rider — unconditional, or under its
	// printed condition (Banefire's "if X is 5 or more", Demonfire's
	// hellbent), judged now.
	if spell != nil && spellPrintsCantBeCountered(*spell) {
		return true
	}
	if spell != nil && item != nil && g.spellCantBeCounteredIfLocked(*spell, item) {
		return true
	}
	// 2. The mana that paid for it (#1547).
	if item.SpellCantBeCounteredByMana() {
		return true
	}
	// 3. Marks on the item.
	if item != nil && len(item.CantBeCountered) > 0 {
		return true
	}
	// 4. The battlefield statics.
	if spell != nil && g.counterShieldOnBattlefieldLocked(item, *spell) {
		return true
	}
	// 5. The "this turn" grants on Player.Statics.
	return spell != nil && g.counterShieldGrantedLocked(item, *spell)
}

// CatalogCantBeCopied is the catalog hook for "This spell can't be
// copied" (See Double), wired at init beside CatalogCantBeCountered.
// Nil means no card declares the rider.
var CatalogCantBeCopied func(oracleID string) bool

// spellPrintsCantBeCopied reports whether the spell's own text says
// "This spell can't be copied". Keyed by CatalogKey, as
// spellPrintsCantBeCountered is: the rider is a statement on the spell.
func spellPrintsCantBeCopied(spell Card) bool {
	if CatalogCantBeCopied == nil {
		return false
	}
	oracle := CatalogKey(spell)
	return oracle != "" && CatalogCantBeCopied(oracle)
}

// CatalogCantBeCounteredIf returns the condition under which a spell
// with the given catalog key says "this spell can't be countered" of
// itself — "If X is 5 or more, this spell can't be countered" (Banefire),
// "Hellbent — If you have no cards in hand, this spell can't be
// countered" (Demonfire) — or nil. carddef.go sets it from
// CardDef.CantBeCounteredIf. The unconditional rider is
// CatalogCantBeCountered.
var CatalogCantBeCounteredIf func(key string) SpellCondition

// spellCantBeCounteredIfLocked is source 1's conditional half: the
// spell's own rider, its condition judged at the moment something tries
// to counter it (a static ability of the spell, CR 611.3a). Caller must
// hold g.mu.
func (g *Game) spellCantBeCounteredIfLocked(spell Card, item *StackItem) bool {
	if CatalogCantBeCounteredIf == nil {
		return false
	}
	oracle := CatalogKey(spell)
	if oracle == "" {
		return false
	}
	cond := CatalogCantBeCounteredIf(oracle)
	return cond != nil && cond(g, item)
}

// spellCardOnStackLocked is the card a spell on the stack is, or nil.
//
// Caller must hold g.mu.
func (g *Game) spellCardOnStackLocked(spellID uuid.UUID) *Card {
	if g.Stack == nil {
		return nil
	}
	for i := range g.Stack.Cards {
		if g.Stack.Cards[i].InstanceID == spellID {
			return &g.Stack.Cards[i]
		}
	}
	return nil
}

// spellPrintsCantBeCountered reports whether the spell's own text says
// "This spell can't be countered". Keyed by CatalogKey, not
// CatalogAbilityKey: the rider is a statement on the spell, not an
// ability of a permanent (see CatalogAbilityKey's doc).
func spellPrintsCantBeCountered(spell Card) bool {
	if CatalogCantBeCountered == nil {
		return false
	}
	oracle := CatalogKey(spell)
	return oracle != "" && CatalogCantBeCountered(oracle)
}

// SpellCantBeCounteredForEffect is spellCantBeCounteredLocked for a caller
// that already holds the lock — the view projection (#1553), which shows
// the table why a Counterspell will do nothing. A stack item that is not
// a spell answers false; AbilityCantBeCounteredForEffect is the ability
// half.
func (g *Game) SpellCantBeCounteredForEffect(id uuid.UUID) bool {
	item := g.StackMeta[id]
	if item == nil || item.Kind != StackItemSpell {
		return false
	}
	return g.spellCantBeCounteredLocked(id)
}

// CastCantBeCounteredLocked reports whether `card`, cast by `caster` as the
// board stands, would be a spell that can't be countered (#9047): sources
// 1, 4 and 5 of spellCantBeCounteredLocked asked before there is a stack
// item, and the "next spell you cast" promise the cast would spend. The
// conditional printed rider and the mana's are read off the item, so they
// answer false here. Caller must hold g.mu with fresh layers.
func (g *Game) CastCantBeCounteredLocked(caster uuid.UUID, card Card) bool {
	if spellPrintsCantBeCountered(card) {
		return true
	}
	item := &StackItem{Kind: StackItemSpell, Controller: caster}
	return g.counterShieldOnBattlefieldLocked(item, card) || g.counterShieldGrantedLocked(item, card) ||
		g.counterShieldPromisedLocked(item, card)
}

// AbilityCantBeCounteredForEffect is abilityCantBeCounteredLocked for a
// caller that already holds the lock — the view's chip on an activated
// or triggered item (#2014). A spell, or an id not on the stack,
// answers false.
func (g *Game) AbilityCantBeCounteredForEffect(id uuid.UUID) bool {
	return g.abilityCantBeCounteredLocked(g.StackMeta[id])
}

// abilityCantBeCounteredLocked reports whether the activated or
// triggered ability on the stack can't be countered (CR 701.6a,
// CR 101.2): some permanent's static covers abilities, and this one's
// controller (#2014). nil, or a spell item, answers false: a spell is
// spellCantBeCounteredLocked's.
//
// A mana ability never gets here: it does not use the stack
// (CR 605.3b), so there is nothing to counter.
//
// Caller must hold g.mu with fresh layers, as for the spell half.
func (g *Game) abilityCantBeCounteredLocked(item *StackItem) bool {
	if item == nil || (item.Kind != StackItemActivated && item.Kind != StackItemTriggered) {
		return false
	}
	return g.abilityCounterShieldsLocked().covers(item)
}

// abilityCounterShields is what the battlefield's statics say about
// abilities on the stack: whether one covers every player's, and whose
// a "you control" one covers.
type abilityCounterShields struct {
	anyPlayer   bool
	controllers map[uuid.UUID]bool
}

// covers reports an activated or triggered item the shields cover.
func (s abilityCounterShields) covers(item *StackItem) bool {
	if item == nil || (item.Kind != StackItemActivated && item.Kind != StackItemTriggered) {
		return false
	}
	return s.anyPlayer || item.Controller != uuid.Nil && s.controllers[item.Controller]
}

// abilityCounterShieldsLocked reads the battlefield's ability shields
// in one pass.
func (g *Game) abilityCounterShieldsLocked() abilityCounterShields {
	var out abilityCounterShields
	if CatalogCounterShields == nil || g.Battlefield == nil {
		return out
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		for _, s := range counterShieldsOf(src) {
			if !s.Abilities {
				continue
			}
			switch s.Whose {
			case CounterShieldYouControl:
				if out.controllers == nil {
					out.controllers = map[uuid.UUID]bool{}
				}
				out.controllers[src.Controller] = true
			case CounterShieldAnyPlayer:
				out.anyPlayer = true
			default:
				// "You cast": an ability is activated or
				// triggered, never cast, so no "spells you
				// cast" wording reaches one.
			}
		}
	}
	return out
}

// AbilityCantBeCounteredReaderForEffect is AbilityCantBeCounteredForEffect
// for many items of one board: it reads the battlefield once, and the
// func it returns answers for each item ID the same as
// AbilityCantBeCounteredForEffect would while the board is unchanged. The
// view stamps every item on the stack, and a batch of 400 triggers beside
// 90 permanents read the battlefield 400 times a view (trig119).
//
// Caller must hold g.mu, and must not use the func after the board changes.
func (g *Game) AbilityCantBeCounteredReaderForEffect() func(id uuid.UUID) bool {
	shields := g.abilityCounterShieldsLocked()
	return func(id uuid.UUID) bool { return shields.covers(g.StackMeta[id]) }
}

// --- source 4: the battlefield statics (ADR 0106 §4 decision 1) ----

// CounterShieldWhose is whose spells a "can't be countered" statement
// covers. The turn grants on Player.Statics take the same vocabulary,
// judged against the player the grant is on.
type CounterShieldWhose uint8

const (
	// CounterShieldYouControl is "Spells you CONTROL can't be
	// countered" (Chimil, the Inner Sun): a spell whose current
	// controller (StackItem.Controller, CR 112.2) is the controller of
	// the permanent with the static. A stolen spell (ADR 0104) is
	// covered by the thief's Chimil, not the caster's, and a copy you
	// control is a spell you control. The zero value, because it is
	// the narrower of the two "you" readings.
	CounterShieldYouControl CounterShieldWhose = iota

	// CounterShieldYouCast is "Spells you CAST … can't be countered"
	// (Thryx, the Sudden Storm; Cunning Nightbonder): a spell the
	// static's controller cast. The caster is StackItem.BaseController
	// (zero meaning Controller), which a change of control does not
	// move. A copy of a spell is not cast (CR 707.10), so it is never
	// covered.
	CounterShieldYouCast

	// CounterShieldAnyPlayer is the form with no "you" at all:
	// "Creature spells can't be countered" (Gaea's Herald), "Spells
	// can't be countered" (Lier, Disciple of the Drowned). Every
	// player's matching spell is covered, opponents' included.
	CounterShieldAnyPlayer
)

// CounterShieldStatic is one printed "<these> spells can't be countered"
// static on a permanent. Build it with the constructors in
// cards/effects/counter_shields.go rather than by hand.
//
// It is catalog data and is never stored: the gate reads it off the
// battlefield every time it asks (CR 611.3a, a static's effect "isn't
// locked in"), so it covers a spell cast before the permanent arrived,
// stops covering anything the moment the permanent leaves, and two
// of them compose for free.
type CounterShieldStatic struct {
	// Label is the clause as printed, for the log.
	Label string

	// Whose is whose spells the static covers.
	Whose CounterShieldWhose

	// Spell narrows which spells — "creature", "green", "with power 5
	// or greater", "Sliver", "with mana value 5 or greater". `spell` is
	// the card on the stack as it stands; `source` is the permanent
	// with the static, live off the battlefield. Nil covers every
	// spell. Treat the game as read-only.
	Spell func(g *Game, spell Card, source *Card) bool

	// Abilities extends the static to activated and triggered
	// abilities on the stack: "Spells and abilities can't be
	// countered" (Spider-Punk, #2014). abilityCantBeCounteredLocked
	// reads it, judging Whose against the ability's controller;
	// CounterShieldYouCast never covers an ability, which is not
	// cast. Spell narrows the spell half only. False for every
	// spells-only static.
	Abilities bool
}

// CatalogCounterShields returns the "spells can't be countered"
// statics a battlefield permanent with the given catalog key has.
// carddef.go sets it from CardDef.SpellsCantBeCountered; a
// game-package test may stub it directly.
var CatalogCounterShields func(key string) []CounterShieldStatic

// CounterShieldsForCard is the shields a permanent has right now: its
// catalog entry's, keyed by CatalogAbilityKey so a Chimil that has
// lost all its abilities (CR 613.1f) shields nothing. A phased-out
// permanent is not in the battlefield slice (phasing.go), so the gate
// never reaches one (CR 702.26b).
func CounterShieldsForCard(c Card) []CounterShieldStatic { return counterShieldsOf(&c) }

// counterShieldsOf is CounterShieldsForCard without the copy (#10299):
// both battlefield walks below ask it once per permanent per cast the
// view stamps, and copying each permanent was half their time.
func counterShieldsOf(c *Card) []CounterShieldStatic {
	if CatalogCounterShields == nil {
		return nil
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return nil
	}
	return CatalogCounterShields(key)
}

// counterShieldOnBattlefieldLocked reports whether some permanent's
// static says this spell can't be countered (CR 604.2: active while
// the permanent is on the battlefield and has the ability).
//
// `item` is the spell's stack item; nil (a spell with no item, which
// only a hand-built test makes) is judged as having no controller, so
// only an any-player shield can cover it.
//
// Caller must hold g.mu.
func (g *Game) counterShieldOnBattlefieldLocked(item *StackItem, spell Card) bool {
	if CatalogCounterShields == nil || g.Battlefield == nil {
		return false
	}
	var controller, caster uuid.UUID
	copied := false
	if item != nil {
		controller, caster = item.Controller, item.BaseController
		if caster == uuid.Nil {
			caster = controller
		}
		copied = item.IsCopy && !item.WasCast()
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		for _, s := range counterShieldsOf(src) {
			switch s.Whose {
			case CounterShieldYouControl:
				if controller == uuid.Nil || controller != src.Controller {
					continue
				}
			case CounterShieldYouCast:
				if copied || caster == uuid.Nil || caster != src.Controller {
					continue
				}
			case CounterShieldAnyPlayer:
			default:
				continue
			}
			if s.Spell == nil || s.Spell(g, spell, src) {
				return true
			}
		}
	}
	return false
}
