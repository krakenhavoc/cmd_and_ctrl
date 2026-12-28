package game

import (
	"reflect"
	"strings"

	"github.com/google/uuid"
)

// combat_hit_footprints.go — steps of "whenever this creature deals combat
// damage to a player" abilities that act on the board or on life totals
// (#8742): the creature that dealt the damage, the player it hit, or the
// opponents it did not hit. Who and how much is read off the item's
// triggering damage event, a fact of the item before the batch exists, so
// each step sets ownReads: two items of one ability can name different
// creatures and players.

const (
	// FootprintCounterOnDamager: N counters of kind Counter on the creature
	// that dealt the triggering damage, while it is on the battlefield
	// (Cazur, Ruthless Stalker). It reads and writes that creature, so
	// every item that reads or changes it ties with this one.
	FootprintCounterOnDamager FootprintKind = "counter_on_damager"

	// FootprintDamageOtherOpponents: the source deals damage equal to the
	// triggering damage to each opponent of the item's controller but the
	// one it hit (Hydra Omnivore). The amount is the event's, not the
	// source's power. FootprintDamageEachOpponent without the player hit.
	FootprintDamageOtherOpponents FootprintKind = "damage_other_opponents"

	// FootprintDamagedPlayerLosesHalfLife: the player the triggering damage
	// was dealt to loses half their life, rounded up (Shredder, Shadow
	// Master). It reads that life total as it resolves, so any other item
	// that changes it, up or down, makes the batch ask
	// (combatHitConflictLocked). Refused where players share a life total.
	FootprintDamagedPlayerLosesHalfLife FootprintKind = "damaged_player_loses_half_life"

	// FootprintGainControlOfDamagedPlayersArtifacts: the item's controller
	// gains control of every artifact the player the triggering damage was
	// dealt to controls (Hellkite Tyrant), the set read as it resolves.
	// addGainControlOfArtifactsLocked says what is refused.
	FootprintGainControlOfDamagedPlayersArtifacts FootprintKind = "gain_control_of_damaged_players_artifacts"

	// FootprintRemoveCounterFromDamagedPlayersExile: one counter of kind
	// Counter comes off the first card in exile, in exile order, that the
	// player the triggering damage was dealt to owns and that has one
	// (Mari, the Killing Quill). Described only while there is such a card,
	// so the "if you do" after it is certain.
	FootprintRemoveCounterFromDamagedPlayersExile FootprintKind = "remove_counter_from_damaged_players_exile"
)

// damagedPlayerLocked is the player the item's triggering damage was dealt
// to, or nil when the item has no such event, the damage hit something
// else, or that player has left the game.
//
// Caller must hold g.mu.
func (g *Game) damagedPlayerLocked(t *StackItem) *Player {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventDealDamage {
		return nil
	}
	p := g.playerByIDLocked(t.Trigger.Event.Target)
	if p == nil || p.Eliminated {
		return nil
	}
	return p
}

// addCombatHitStepLocked adds one of this file's steps.
//
// Caller must hold g.mu.
func (g *Game) addCombatHitStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	victim := g.damagedPlayerLocked(t)
	if victim == nil {
		return false
	}
	a.ownReads = true
	ev := t.Trigger.Event
	switch s.Kind {
	case FootprintCounterOnDamager:
		if s.N <= 0 || s.Counter == "" || s.Counter == CounterMinusOne || ev.Source == uuid.Nil {
			return false
		}
		a.reads[ev.Source] = true
		a.countersOn[ev.Source] = true
		if findBattlefieldCard(g, ev.Source) != nil {
			a.writes[ev.Source] = true
		}
		a.emit(EventCounterPlaced)
	case FootprintDamageOtherOpponents:
		if ev.Amount <= 0 || !g.footprintDamageSourceLocked(a, t.SourceCardID) {
			return false
		}
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || p.ID == victim.ID || p.ID == t.Controller || !g.IsOpponent(t.Controller, p.ID) {
				continue
			}
			a.life[p.ID] |= lifeDown
			a.lifeLoss[p.ID] += ev.Amount
		}
		a.emit(EventDealDamage, EventChangeLife)
	case FootprintDamagedPlayerLosesHalfLife:
		// The team's total is halved for a hit on any of its members.
		if len(g.TeammatesLocked(victim)) > 0 {
			return false
		}
		a.halvesLifeOf = victim.ID
		a.life[victim.ID] |= lifeDown
		a.lifeLoss[victim.ID] += max((victim.Life+1)/2, 0)
		a.emit(EventChangeLife)
	case FootprintGainControlOfDamagedPlayersArtifacts:
		return g.addGainControlOfArtifactsLocked(a, t.Controller, victim)
	case FootprintRemoveCounterFromDamagedPlayersExile:
		if s.Counter == "" || g.Exile == nil {
			return false
		}
		first := true
		for i := range g.Exile.Cards {
			c := &g.Exile.Cards[i]
			if c.Owner != victim.ID || c.Counters[s.Counter] <= 0 {
				continue
			}
			a.reads[c.InstanceID] = true
			if first {
				a.writes[c.InstanceID] = true
				a.countersOn[c.InstanceID] = true
				first = false
			}
		}
		if first {
			return false
		}
		a.emit(EventCounterPlaced)
	default:
		return false
	}
	return true
}

// addGainControlOfArtifactsLocked adds the control change of every artifact
// victim controls to you.
//
// Each artifact is written, so an item that reads or changes one ties, one
// with a static or a replacement, or with something attached, makes the
// item change the rules (markRulesLocked), and one that a record names is
// a ripple. What the new controller has is described as an entry under
// them: a count of their creatures, lands or creature types, or the mana
// they can pay with, sees an artifact that arrives. An artifact another
// item adds to victim's side is combatHitConflictLocked's. While a static
// on the board sets power or toughness, a creature that changes sides, or
// one that counts artifacts, can end with 0 toughness or less than its
// damage and die (CR 704.5f, CR 704.5g), so the item then counts as taking
// permanents off the battlefield.
//
// It refuses an artifact whose change of controller does more than that:
//   - one with a triggered ability, which would watch for its new
//     controller, while the reactor rule reads the controller it has now;
//   - one whose definition has any slot not in controlInertDefFields: "play
//     with the top card of your library revealed" shows another library;
//   - a legendary one, which the legend rule could take at once (CR
//     704.5j), and whose controller chooses;
//   - one that is face down, the Ring-bearer, or a planeswalker or battle,
//     whose attackers a control change takes out of combat (CR 506.4).
//
// It also refuses a board with a static that sets card types, copiable
// values or control: any change could then add to or take from the set.
//
// Caller must hold g.mu.
func (g *Game) addGainControlOfArtifactsLocked(a *triggerAccess, you uuid.UUID, victim *Player) bool {
	if victim.ID == you || g.boardChangesCreatureOrControlLocked() {
		return false
	}
	a.takesArtifactsOf = victim.ID
	a.playerReads[victim.ID] = true
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != victim.ID || !c.IsArtifact() {
			continue
		}
		if c.FaceDown || c.RingBearer || c.IsLegendary() || c.IsPlaneswalker() || c.IsBattle() ||
			len(triggersOf(c)) > 0 || !defControlInert(catalogDef(catalogAbilityKeyOf(c))) {
			return false
		}
		a.reads[c.InstanceID] = true
		a.writes[c.InstanceID] = true
		// A creature's current types can be more than its printed ones, so
		// it is left untyped, which any count of creatures sees.
		entry := footprintEntry{controller: you, nonland: !c.IsLand()}
		if !c.IsCreature() {
			entry.typeLine = c.TypeLine
		}
		a.entries = append(a.entries, entry)
		a.emit(EventControlChanged)
	}
	if a.emits[EventControlChanged] && g.layerStaticsLocked().pt {
		a.graveyardFeed = true
		a.emit(EventLTB, EventZoneMove)
	}
	return true
}

// addGainControlTargetsLocked adds the control change of each of the
// item's targets still on the battlefield to you (FootprintGainControlTargets,
// #9958), read as addGainControlOfArtifactsLocked reads an artifact: each
// is read and written, it enters the count of what you control as an
// untyped entry, and a static that sets power or toughness makes the item
// one that may take a permanent off the battlefield.
//
// It refuses what addGainControlOfArtifactsLocked refuses: a board with a
// static that sets card types, copiable values or control, and a target
// that is face down, the Ring-bearer, legendary, a planeswalker or a
// battle, or that has a triggered ability or a definition slot outside
// controlInertDefFields. It also refuses a target in combat, which a
// control change takes out of it (CR 506.4).
//
// Caller must hold g.mu.
func (g *Game) addGainControlTargetsLocked(a *triggerAccess, you uuid.UUID, targets []uuid.UUID) bool {
	if g.boardChangesCreatureOrControlLocked() {
		return false
	}
	for _, id := range targets {
		a.reads[id] = true
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneBattlefield {
			continue
		}
		card, ok := g.LookupCardForEffect(id)
		if !ok {
			return false
		}
		c := &card
		if c.Controller == you {
			continue
		}
		if c.FaceDown || c.RingBearer || c.IsLegendary() || c.IsPlaneswalker() || c.IsBattle() ||
			c.AttackingTarget != uuid.Nil || c.BlockingTarget != uuid.Nil || len(c.AlsoBlocking) > 0 ||
			len(triggersOf(c)) > 0 || !defControlInert(catalogDef(catalogAbilityKeyOf(c))) {
			return false
		}
		a.playerReads[c.Controller] = true
		a.writes[id] = true
		entry := footprintEntry{controller: you, nonland: !c.IsLand()}
		if !c.IsCreature() {
			entry.typeLine = c.TypeLine
		}
		a.entries = append(a.entries, entry)
		a.emit(EventControlChanged)
	}
	if a.emits[EventControlChanged] && g.layerStaticsLocked().pt {
		a.graveyardFeed = true
		a.emit(EventLTB, EventZoneMove)
	}
	return true
}

// controlInertDefFields are the slots of a definition that an artifact
// addGainControlOfArtifactsLocked describes may have. Its mana and
// activated abilities are used only by a player with priority, or to pay
// mana as an item resolves, which its entry under the new controller
// answers. A static or a replacement makes the item change the rules.
var controlInertDefFields = map[string]bool{
	"ManaAbilities": true, "Activated": true, "PrintedKeywords": true, "Purpose": true,
	"Static": true, "Replacements": true, "TokenText": true, "PrintedAbilityRows": true,
	"AsEnters": true, "EntersWithCountersFromCast": true,
}

// defControlInert reports a definition with only controlInertDefFields
// slots, or none.
func defControlInert(d *CardDef) bool {
	if d == nil {
		return true
	}
	v := reflect.ValueOf(d).Elem()
	for i := 0; i < v.NumField(); i++ {
		if f := v.Type().Field(i); f.IsExported() && !v.Field(i).IsZero() && !controlInertDefFields[f.Name] {
			return false
		}
	}
	return true
}

// combatHitConflictLocked is accessesConflictLocked's question for what
// this file's steps read: whether a, resolving first, can change what b
// does.
//
//   - b halves a player's life, and a changes that player's life total. Two
//     halvings of one player are included.
//   - b takes the artifacts a player controls, and a can add one to that
//     set: a permanent entering under that player that is an artifact or
//     isn't typed, another control change, or a type given to a permanent.
//     One a takes out of the set, or changes, is an object tie.
//   - a takes artifacts, and b reads a damage source's abilities or a
//     target's legality while a static on the board could change them by
//     what a player controls ("as long as you control an artifact").
//
// Caller must hold g.mu.
func (g *Game) combatHitConflictLocked(a, b *triggerAccess) triggerOrderWhy {
	if p := b.halvesLifeOf; p != uuid.Nil && a.life[p] != 0 {
		return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: "a life total"}
	}
	if p := b.takesArtifactsOf; p != uuid.Nil {
		joins := a.emits[EventETB] && len(a.entries) == 0 || a.emits[EventControlChanged] || a.grantsTypes
		for _, e := range a.entries {
			joins = joins || e.controller == p && (e.typeLine == "" || strings.Contains(strings.ToLower(e.typeLine), "artifact"))
		}
		if joins {
			return triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: "a player's artifacts"}
		}
	}
	if a.takesArtifactsOf != uuid.Nil && a.emits[EventControlChanged] && b.traitReads {
		if card, may := g.traitStaticInPlayLocked(); may {
			return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: card}
		}
	}
	return triggerOrderWhy{}
}
