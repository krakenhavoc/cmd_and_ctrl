package game

import (
	"strings"

	"github.com/google/uuid"
)

// stays_on_battlefield.go — "nothing in this batch can take this permanent
// off the battlefield", for a permanent no item of the batch touches
// (#8572). Two things that only its own departure sets off are set aside by
// it: its "When this dies" row (ownDeathSetAsideLocked), and CR 122.1h's
// finality-counter replacement (finalityCountersUntouchedLocked).
//
// A step that destroys, sacrifices, exiles or returns a permanent writes it.
// That is not enough. State-based actions take permanents no step names, so
// each of them is answered here, by a refusal wherever the check can't say:
//
//   - 0 toughness, lethal damage, deathtouch (CR 704.5f to 704.5h). A
//     permanent alive now dies only once its toughness or a keyword changes.
//     A static can change them by what it counts, whoever's step changed the
//     count, or by leaving with a permanent that dies the same way. So no
//     static on the board may set power, toughness or card types, but for one
//     that reaches only its own source, some other permanent, and one that
//     adds a fixed amount to a host, some other permanent, or the host if it
//     would still be alive without that amount (boardProps, #10123). A
//     permanent that only an indestructible keeps alive is refused.
//   - An Aura attached to nothing it may enchant (CR 704.5m): anything
//     attached is refused, and so is a permanent whose toughness something
//     attached to it changes, unless that is a fixed amount it would survive
//     losing: the attachment may leave, never change what it adds.
//   - The legend and world rules (CR 704.5j, CR 704.5k): a legendary
//     permanent is refused beside another of its name, whoever controls it,
//     and while anything enters; a world permanent always.
//   - A Saga after its last chapter (CR 704.5s), a battle or a planeswalker
//     with no counters left (CR 704.5i, CR 704.5v): the Saga's chapter or the
//     battle's own ability may be in the batch.
//   - A player who loses takes what they own along, and their effects on what
//     stays (CR 800.4a): a batch that can make any player lose is refused.

// boardProps is what on the board could change the toughness of a permanent
// no item writes.
type boardProps struct {
	// open is set when something could do it to any permanent.
	open bool
	// hosts are the permanents something attached to them gives a fixed
	// power and toughness, each with the toughness those bonuses add, counting
	// only the ones that raise it (#10123). A host is vouched for, as for the
	// anthems below, when it would still be alive without every such bonus:
	// the attachment may leave or fall off partway through the batch, but the
	// amount it adds can't change (StaticAbility.FixedPT).
	hosts map[uuid.UUID]int
	// names counts the permanents on the battlefield by name.
	names map[string]int
	// anthems is set when a static open would have counted is a declared
	// anthem that gives +P/+T with a toughness of 0 or more (#10123), and
	// anthemToughness is the sum of those toughnesses: the most every such
	// anthem together could take off one permanent by ceasing to apply to
	// it. A permanent that would still be alive without all of it can't die
	// through them; one more of them only raises its toughness.
	anthems         bool
	anthemToughness int
}

// boardPropsLocked reads boardProps.
//
// Caller must hold g.mu.
func (g *Game) boardPropsLocked() *boardProps {
	b := &boardProps{hosts: map[uuid.UUID]int{}, names: map[string]int{}}
	if g.boardTypeChangesLocked().cardTypes {
		b.open = true
		return b
	}
	// A static that reaches only its own source is that permanent's own
	// question (ownStaticsMayKill). Its death can matter to another only
	// through a static read here.
	//
	// A declared anthem that only raises toughness is set aside here too
	// and bounded per permanent (staysOnBattlefieldLocked's floor), as
	// staticReachesRuleSource bounds it for a rule source.
	st := g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool {
		if reachesOnlyItsSource(s) {
			return true
		}
		if raisesToughnessOnly(s) {
			b.anthems = true
			b.anthemToughness += s.Anthem.Toughness
			return true
		}
		return false
	})
	// Effects no battlefield static gives: a plane's, a commander's or a
	// card's in another zone, an Equipment's bonus lent past its host.
	other := g.planarContinuousEffectsLocked()
	other = append(other, g.declaredZoneStaticsLocked()...)
	other = append(other, g.commanderContinuousEffectsLocked()...)
	other = append(other, g.sharedEquipmentBonusEffectsLocked()...)
	b.open = st.ptOpen
	for _, e := range other {
		layer, _ := e.Layer()
		b.open = b.open || layer == Layer1Copy || layer == Layer4Type || layer == Layer7PT || e.RemovesAbilities()
	}
	// An effect that ends when a condition does ("for as long as you're the
	// monarch") can end partway through the batch. One that gives only
	// control or keywords changes no toughness.
	for i := range g.ScopedEffects {
		se := &g.ScopedEffects[i]
		if se.Duration.Kind != ForAsLongAs {
			continue
		}
		for _, m := range se.Mods {
			b.open = b.open || m.Kind != ModSetController && m.Kind != ModAddKeywords
		}
	}
	fixed := map[uuid.UUID]bool{}
	for _, id := range st.fixedSources {
		fixed[id] = true
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if fixed[c.InstanceID] && c.AttachedTo.ID != uuid.Nil {
			b.hosts[c.AttachedTo.ID] += g.fixedToughnessRaiseLocked(c)
		}
		b.names[legendNameOf(c)]++
	}
	return b
}

// fixedToughnessRaise is the toughness the FixedPT statics of source add to
// its host, counting only the ones that raise it: the most the host loses
// when every one of them stops applying. A FixedPT static adds the same
// amount whatever it applies to and reads nothing else (#8540), so its
// Apply on an empty characteristic is that amount, as
// TestFixedPTStaticsAddAFixedAmountToTheirHost (cards/effects) reads it. One
// with no Apply, which no catalog row has, counts as unbounded.
//
// Caller must hold g.mu.
func (g *Game) fixedToughnessRaiseLocked(source *Card) int {
	d := catalogDef(catalogAbilityKeyOf(source))
	if d == nil {
		return 0
	}
	host, ok := g.battlefieldCardLocked(source.AttachedTo.ID)
	if !ok {
		return unboundedFixedRaise
	}
	raise := 0
	for i := range d.Static {
		s := &d.Static[i]
		if !s.FixedPT || s.Layer != Layer7PT || s.RemovesAbilities {
			continue
		}
		if s.Apply == nil {
			return unboundedFixedRaise
		}
		var ch Characteristic
		s.Apply(&ch, host, g, source)
		if ch.Toughness > 0 {
			raise += ch.Toughness
		}
	}
	return raise
}

// unboundedFixedRaise stands for a fixed bonus whose amount isn't known, or
// one attached to something not on the battlefield:
// no toughness survives it.
const unboundedFixedRaise = 1 << 30

// raisesToughnessOnly reports a declared layer-7 anthem that gives each
// creature it applies to a fixed +P/+T with a toughness of 0 or more
// (StaticAbility.Anthem, CR 613.4c) and does nothing else.
func raisesToughnessOnly(s *StaticAbility) bool {
	return s.Anthem != nil && s.Anthem.Toughness >= 0 && s.Layer == Layer7PT && !s.RemovesAbilities
}

// reachesOnlyItsSource reports a static declared to apply to no object but
// its own source.
func reachesOnlyItsSource(s *StaticAbility) bool {
	return s.SelfOnly || s.GraveyardCDA || s.GrowsWithGraveyards || s.WhileOwnCounter != ""
}

// legendNameOf is the name the legend rule reads (CR 201.2).
func legendNameOf(c *Card) string {
	if n := c.Effective().Name; n != "" {
		return strings.ToLower(n)
	}
	return strings.ToLower(c.Name)
}

// ownStaticsMayKill reports a permanent with a static of its own, or a
// counter that carries one, that could change its toughness or card types.
func ownStaticsMayKill(c *Card) bool {
	for kind, n := range c.Counters {
		if n > 0 && HasCounterStatics(kind) {
			return true
		}
	}
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return false
	}
	for i := range d.Static {
		switch s := &d.Static[i]; {
		case s.RemovesAbilities, s.Layer == Layer1Copy, s.Layer == Layer4Type && !s.SubtypesOnly, s.Layer == Layer7PT && !s.FixedPT:
			return true
		}
	}
	return false
}

// lethalAlready reports a creature that only an effect keeps alive:
// indestructible, or one that waives CR 704.5f. A toughness the engine
// doesn't know kills nothing.
func lethalAlready(c *Card) bool {
	if !c.IsCreature() || !c.ToughnessIsKnown() {
		return false
	}
	t := c.CurrentToughness()
	return t <= 0 || c.MarkedLethalByDeathtouch || c.DamageMarked > 0 && (c.DamageMarked >= t || c.DamageMarked >= c.LethalDamageThreshold())
}

// batchSparesUntouched reports a batch that changes no object but the
// ones it writes, in no way a player can lose by: every item was read step
// by step, and none changes the rules, removes what a static counts, spends
// mana (a payer's own abilities are used mid-batch) or could make a player
// lose the game.
func batchSparesUntouched(accs []triggerAccess, eliminable map[uuid.UUID]bool) bool {
	for i := range accs {
		if a := &accs[i]; a.rules || a.pumpRules || a.shrinks || len(a.manaOf) > 0 || a.mayPay != uuid.Nil {
			return false
		}
	}
	return len(eliminable) == 0
}

// staysOnBattlefieldLocked reports whether the permanent c is certain to be
// on the battlefield until the batch whose entries are given has resolved,
// as the file comment argues.
//
// Caller must hold g.mu.
func (g *Game) staysOnBattlefieldLocked(c *Card, entries batchEntries) bool {
	if !entries.sparesUntouched || entries.written[c.InstanceID] || g.Battlefield == nil {
		return false
	}
	if c.IsAttached() || c.IsAura() || c.IsBattle() || IsSaga(*c) || c.HasSupertype("world") ||
		c.IsPlaneswalker() && c.Counters[CounterLoyalty] <= 0 || lethalAlready(c) || ownStaticsMayKill(c) {
		return false
	}
	b := entries.props
	if b == nil {
		b = g.boardPropsLocked()
	} else if b.names == nil {
		*b = *g.boardPropsLocked()
	}
	if b.open {
		return false
	}
	if raise, hosted := b.hosts[c.InstanceID]; (b.anthems || hosted) &&
		!(c.ToughnessIsKnown() && raise < unboundedFixedRaise && c.CurrentToughness()-b.anthemToughness-raise > c.DamageMarked) {
		// It would not survive every declared anthem, and every fixed bonus
		// attached to it, ceasing to apply.
		return false
	}
	return !c.IsLegendary() || !entries.unknown && len(entries.entries) == 0 && b.names[legendNameOf(c)] == 1 &&
		!c.Combined && !HasAllNonlegendaryCreatureNames(*c) && !HasAllCardNames(*c) && !g.anyAllNamesLocked()
}

// anyAllNamesLocked reports a permanent that shares a name with many others
// (Spy Kit), or a combined one that has several.
//
// Caller must hold g.mu.
func (g *Game) anyAllNamesLocked() bool {
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Combined || HasAllNonlegendaryCreatureNames(*c) || HasAllCardNames(*c) {
			return true
		}
	}
	return false
}

// ownDeathSetAsideLocked reports whether the "When this dies" row t of the
// permanent c in play (TriggeredAbility.Dies: effects.WhenThisDies, and
// effects.WhenThisEntersOrDies with its own entry) can be set aside for a
// batch that makes some other permanent leave the battlefield (#8572:
// Wurmcoil Engine beside Uro's sacrifice). It fires only on c's own death
// (CR 700.4), and c stays (staysOnBattlefieldLocked).
// TestOwnDeathRowsWatchOnlyTheirOwnObject holds every Dies row to it.
//
// Caller must hold g.mu.
func (g *Game) ownDeathSetAsideLocked(t TriggeredAbility, c *Card, emits map[EventKind]bool, entries batchEntries) bool {
	if !t.Dies {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventLTB && !(k == EventETB && (t.Enters || t.OwnEntry) && !entries.unknown) {
			return false
		}
	}
	return g.staysOnBattlefieldLocked(c, entries)
}

// finalityCountersUntouchedLocked reports whether the batch whose entries
// are given can put no permanent with a finality counter into a graveyard
// (#8508), so that CR 122.1h's replacement applies to nothing it does.
//
// Caller must hold g.mu.
func (g *Game) finalityCountersUntouchedLocked(entries batchEntries) bool {
	return g.Battlefield != nil && g.finalityCounterAtRiskLocked(entries) == nil
}

// finalityCounterAtRiskLocked is the first permanent, in battlefield
// order, with a finality counter that the batch whose entries are given
// may put into a graveyard: one staysOnBattlefieldLocked can't vouch
// for. Nil when there is none. The trigger-order sentence names it
// (#10120).
//
// Caller must hold g.mu.
func (g *Game) finalityCounterAtRiskLocked(entries batchEntries) *Card {
	if g.Battlefield == nil {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Counters[CounterFinality] > 0 && !entries.finalityExiled[c.InstanceID] && !g.staysOnBattlefieldLocked(c, entries) {
			return c
		}
	}
	return nil
}
