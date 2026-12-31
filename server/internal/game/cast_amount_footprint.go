package game

import "github.com/google/uuid"

// cast_amount_footprint.go — amounts a cast trigger reads off the spell
// that triggered it, or off the turn's casts, for the trigger-order
// check (#8833).

// CastAmount names a number a "whenever you cast a spell" trigger reads
// as it resolves (CR 608.2h). Each is the same in every order of a batch:
// no described step casts a spell, or changes one on the stack, and a
// spell that has left the stack is read as it last existed there.
type CastAmount string

const (
	// CastAmountManaValue is the triggering spell's mana value (Shark
	// Typhoon, Teval).
	CastAmountManaValue CastAmount = "mana_value"
	// CastAmountColors is the number of the triggering spell's colors
	// (Ramos, Dragon Engine).
	CastAmountColors CastAmount = "colors"
	// CastAmountSpellsYouCast is the number of spells the item's
	// controller has cast this turn (Aetherflux Reservoir).
	CastAmountSpellsYouCast CastAmount = "spells_you_cast"
	// CastAmountSpellsTheyCast and CastAmountNoncreatureTheyCast are the
	// spells the player who cast the triggering one has cast this turn
	// (Rug of Smothering), or their noncreature spells (Magebane Lizard).
	CastAmountSpellsTheyCast      CastAmount = "spells_they_cast"
	CastAmountNoncreatureTheyCast CastAmount = "noncreature_they_cast"
)

// CastAmountForEffect is the number a names for a resolving item, or
// false when the item has no triggering spell to read it off.
//
// Caller must hold g.mu.
func (g *Game) CastAmountForEffect(item *StackItem, a CastAmount) (int, bool) {
	if item == nil {
		return 0, false
	}
	if a == CastAmountSpellsYouCast {
		return g.CastTallyFor(item.Controller).Total, true
	}
	if item.Trigger == nil || (item.Trigger.Event.Kind != EventCast && item.Trigger.Event.Kind != EventSpellCopied) {
		return 0, false
	}
	ev := item.Trigger.Event
	switch a {
	case CastAmountManaValue:
		return g.LastKnownSpellManaValueForEffect(ev.CardID)
	case CastAmountColors:
		c, _, ok := g.stackSpellLocked(ev.CardID)
		if !ok {
			c, _, ok = g.lastKnownSpellLocked(ev.CardID)
		}
		if !ok {
			return 0, false
		}
		seen := map[string]bool{}
		for _, col := range c.EffectiveColors() {
			if col != "" && col != "C" {
				seen[col] = true
			}
		}
		return len(seen), true
	case CastAmountSpellsTheyCast:
		return g.CastTallyFor(ev.Actor).Total, true
	case CastAmountNoncreatureTheyCast:
		return g.CastTallyFor(ev.Actor).Noncreature, true
	}
	return 0, false
}

// castAmountSteps are the kinds whose N an amount off the cast can
// scale: each does its one thing N times over, and nothing at N of 0.
var castAmountSteps = map[FootprintKind]bool{
	FootprintGainLife: true, FootprintLoseLife: true, FootprintLoseLifeEachOpponent: true,
	FootprintDamageEachOpponent: true, FootprintDamageController: true, FootprintTargetPlayerLosesLife: true,
	FootprintCasterLosesLife: true, FootprintDamageCaster: true, FootprintDamageTargetPlayer: true,
	FootprintCounterOnSource: true, FootprintCounterOnTargets: true,
	FootprintPumpSource: true, FootprintPumpTargets: true,
	FootprintCreateToken: true, FootprintDraw: true, FootprintMill: true, FootprintScry: true,
}

// settleCastAmountLocked turns a step whose N scales with an amount off
// the cast (FootprintStep.AmountFromCast) into the plain step it is on
// this item: N times the amount. nothing reports an amount of 0, which
// does nothing. False when the amount can't be read.
//
// Caller must hold g.mu.
func (g *Game) settleCastAmountLocked(t *StackItem, s FootprintStep) (step FootprintStep, nothing, ok bool) {
	if s.TokenSizeFromCast != "" {
		// An X/X token at X of 0 dies as it enters (CR 704.5f), which the
		// token step doesn't describe.
		x, ok := g.CastAmountForEffect(t, s.TokenSizeFromCast)
		if !ok || x <= 0 || s.Kind != FootprintCreateToken {
			return s, false, false
		}
		s.TokenSizeFromCast, s.TokenPower = "", x
	}
	if s.AmountFromCast == "" {
		return s, false, true
	}
	if !castAmountSteps[s.Kind] || s.N <= 0 {
		return s, false, false
	}
	n, ok := g.CastAmountForEffect(t, s.AmountFromCast)
	if !ok {
		return s, false, false
	}
	s.AmountFromCast, s.N = "", s.N*n
	return s, n <= 0, true
}

// settledCastStepsLocked is a described footprint as triggerAccess.steps
// keeps it: each cast amount settled to its number on this item, and a
// step that does nothing left out. A fresh slice, for the caller to
// append to.
//
// Caller must hold g.mu.
func (g *Game) settledCastStepsLocked(t *StackItem, steps []FootprintStep) []FootprintStep {
	out := make([]FootprintStep, 0, len(steps))
	for _, s := range steps {
		if s, nothing, ok := g.settleCastAmountLocked(t, s); ok && !nothing {
			out = append(out, s)
		}
	}
	return out
}

// addTargetDamageLocked reads n damage from the item's source to each of
// its targets (FootprintDamageTargetPlayer): a player loses that much
// life, and a permanent is damaged as FootprintDamageSubject damages the
// one that entered, and may die of it (#8833, #8838). A target that has
// left takes nothing (CR 608.2b).
//
// Caller must hold g.mu.
func (g *Game) addTargetDamageLocked(a *triggerAccess, t *StackItem, n int, targets []uuid.UUID) bool {
	if n <= 0 {
		return false
	}
	any := len(targets) > 0
	for _, ref := range t.Targets {
		if ref.Kind != TargetPlayer {
			continue
		}
		victim := g.playerByIDLocked(ref.ID)
		if victim == nil || victim.Eliminated || !g.footprintDamageSourceLocked(a, t.SourceCardID) {
			return false
		}
		any = true
		a.playerReads[ref.ID] = true
		a.life[ref.ID] |= lifeDown
		a.lifeLoss[ref.ID] += n
		a.emit(EventDealDamage, EventChangeLife)
	}
	for _, id := range targets {
		a.reads[id] = true
		if a.damageTargets == nil {
			a.damageTargets = map[uuid.UUID]bool{}
		}
		a.damageTargets[id] = true
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		a.charReads = true
		deathtouch, ok := g.footprintDamagePermanentSourceLocked(a, t.SourceCardID)
		if !ok || !g.footprintDestroyableLocked(id) {
			return false
		}
		a.writes[id] = true
		a.emitDamageTo([]uuid.UUID{id})
		// Damage takes loyalty or defense counters off a planeswalker or a
		// battle (CR 120.3c, 120.3h), and may take the last (CR 704.5i,
		// 704.5v): read as able to.
		counters := !c.IsCreature() || c.IsPlaneswalker() || c.IsBattle()
		if counters {
			a.countersOn[id] = true
			a.emit(EventCounterPlaced)
		}
		if counters || g.footprintDamageMayKillLocked(id, n, deathtouch) {
			if !c.IsToken() {
				a.cards[c.Owner] = true
			}
			a.emit(EventZoneMove, EventLTB, EventUnattach)
		}
	}
	return any
}

// addTargetsLocked reads a step that pumps, untaps, or gives something
// until end of turn to each of the item's targets still on the
// battlefield (FootprintPumpTargets, FootprintUntapTargets,
// FootprintAlterTargets, #8833).
//
// Caller must hold g.mu.
func (g *Game) addTargetsLocked(a *triggerAccess, s FootprintStep, targets []uuid.UUID) bool {
	for _, id := range targets {
		a.reads[id] = true
		z := g.findCardZoneLocked(id)
		if z == nil || z.Kind != ZoneBattlefield {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		switch s.Kind {
		case FootprintPumpTargets:
			a.pumped[id] = true
		case FootprintUntapTargets:
			if c.FaceDown {
				return false
			}
			if c.Tapped {
				a.writes[id] = true
				a.emit(EventUntapCard)
			}
		case FootprintTapOrUntapTargets:
			if c.FaceDown {
				return false
			}
			a.optional = true
			a.writes[id] = true
			if c.Tapped {
				a.emit(EventUntapCard)
			} else {
				a.emit(EventTapCard)
			}
		case FootprintAlterTargets:
			a.writes[id] = true
		default:
			return false
		}
	}
	return true
}

// addLootLocked reads "draw N cards, then discard a card" or "discard a
// card, then draw" (FootprintLoot, #8833): the controller's hand,
// library and graveyard. What is discarded is their choice, so every card
// they could discard must be one a discard only moves
// (discardPoolInertLocked).
//
// Caller must hold g.mu.
func (g *Game) addLootLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	if s.N <= 0 || p == nil || p.Eliminated || !g.discardPoolInertLocked(p) {
		return false
	}
	a.cards[you] = true
	a.draws[you] += s.N
	a.beyondDraw[you] = true
	a.handMoves[you] |= lifeDown
	a.handPick = true
	a.graveyardFeed = true
	a.emit(EventDrawCard, EventDiscardCard, EventZoneMove)
	return true
}

// damageBlindKeywords are keywords that change nothing about the damage
// their permanent deals as an ability's source: not lifelink, deathtouch,
// infect, wither or toxic (CR 120.3).
var damageBlindKeywords = map[string]bool{
	"menace": true, "trample": true, "haste": true, "vigilance": true, "flying": true, "reach": true,
	"first strike": true, "double strike": true, "fear": true, "intimidate": true, "shadow": true, "skulk": true,
}

// PlainDamageKeywords reports keywords that are all damageBlindKeywords
// (FootprintStep.PlainKeywords).
func PlainDamageKeywords(keywords []string) bool {
	for _, k := range keywords {
		if !damageBlindKeywords[k] {
			return false
		}
	}
	return len(keywords) > 0
}

// fixedDamageSteps are the steps that deal a fixed amount of damage from
// the item's source, and read nothing of the source but its damage traits
// (footprintDamageSourceLocked).
var fixedDamageSteps = map[FootprintKind]bool{
	FootprintDamageTargetPlayer: true, FootprintDamageEachOpponent: true, FootprintDamageController: true,
	FootprintDamageDrawer: true, FootprintDamageCaster: true, FootprintDamageSubjectController: true,
}

// damageSourceSpared reports that a changes id in a way b can't see:
// b does nothing but deal fixed damage from id, its own source, and a only
// gives id +N/+N, +1/+1 counters, or keywords damage doesn't read (#8838:
// Frontier Warmonger's menace on Skysovereign beside Skysovereign's 3
// damage). An id b also targets, or an "if" or a "may", is a further read
// and keeps the tie.
func damageSourceSpared(a, b *triggerAccess, id uuid.UUID) bool {
	if b.source != id || b.writes[id] || b.optional || a.optional || len(b.steps) == 0 || len(a.steps) == 0 {
		return false
	}
	for _, s := range b.steps {
		if !fixedDamageSteps[s.Kind] || s.AmountFromItem || s.AmountFromSubject || s.AmountFromTarget {
			return false
		}
	}
	if b.damageTargets[id] {
		return false
	}
	for _, s := range a.steps {
		switch {
		case pumpOnlySteps[s.Kind]:
		case plusCounterSteps[s.Kind] && s.Counter == CounterPlusOne && s.N > 0:
		case s.PlainKeywords && (s.Kind == FootprintKeywordOnSubject || s.Kind == FootprintAlterTargets):
		default:
			return false
		}
	}
	return true
}
