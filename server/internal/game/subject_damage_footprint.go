package game

import "github.com/google/uuid"

// subject_damage_footprint.go — "that creature deals damage equal to its
// power to any target" (#8508), for the creature whose entering triggered
// the item.
//
// The source of the damage is that creature, not the item's source, and the
// amount is its power through the layers as the item resolves. So the step
// reads the creature, its characteristics and its own triggering event:
// another item that writes the creature ties with it, and so does one that
// changes anything a power-setting static on the board could read. That is
// the whole question for Pyrogoyf, whose power counts the card types in all
// graveyards: a mill, a discard, a death or a return from a graveyard beside
// it still asks (characteristicReadConflict), and a draw or a change to a
// life total does not.

// FootprintSubjectDamagesTarget: the permanent whose entering triggered the
// item (its Trigger.Object on an EventETB) deals damage equal to its power to
// the item's one target (Pyrogoyf, #8508). Described only while that
// permanent is still the same object on the battlefield, and only for a
// target that is a player still in the game, or a creature on the
// battlefield that is no planeswalker or battle: damage to those removes
// loyalty or defense counters, which the step does not declare.
const FootprintSubjectDamagesTarget FootprintKind = "subject_damages_target"

// addSubjectDamagesTargetLocked adds a FootprintSubjectDamagesTarget step.
//
// Caller must hold g.mu.
func (g *Game) addSubjectDamagesTargetLocked(a *triggerAccess, t *StackItem) bool {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil || len(t.Targets) != 1 {
		return false
	}
	subject := t.Trigger.Object
	c := findBattlefieldCard(g, subject.ID)
	if c == nil || c.ObjectEpoch != subject.Epoch || t.Trigger.Event.CardID != subject.ID {
		// The last-known power (CR 608.2h) is not described.
		return false
	}
	// A replacement that changes damage makes the amount something other
	// than the power read here, and the lethal and elimination questions
	// below are asked of that amount.
	if g.damageReplacedOnBoardLocked() {
		return false
	}
	a.reads[subject.ID] = true
	a.ownReads = true
	a.charReads = true
	n := max(c.CurrentPower(), 0)

	target := t.Targets[0]
	if target.Kind == TargetPlayer {
		victim := g.playerByIDLocked(target.ID)
		if victim == nil || victim.Eliminated || !g.footprintDamageSourceLocked(a, subject.ID) {
			return false
		}
		a.playerReads[target.ID] = true
		a.life[target.ID] |= lifeDown
		a.lifeLoss[target.ID] += n
		a.emitDamageTo(nil, EventChangeLife)
		return true
	}
	if target.Kind != TargetCard {
		return false
	}
	hit := findBattlefieldCard(g, target.ID)
	if hit == nil || !hit.IsCreature() || hit.IsPlaneswalker() || hit.IsBattle() || !g.footprintDestroyableLocked(target.ID) {
		return false
	}
	deathtouch, ok := g.footprintDamagePermanentSourceLocked(a, subject.ID)
	if !ok {
		return false
	}
	a.reads[target.ID] = true
	a.writes[target.ID] = true
	a.emitDamageTo([]uuid.UUID{target.ID})
	if g.footprintDamageMayKillLocked(target.ID, n, deathtouch) {
		if !hit.IsToken() {
			a.cards[hit.Owner] = true
		}
		a.emit(EventZoneMove, EventLTB, EventUnattach)
	}
	return true
}

// damageReplacedOnBoardLocked reports a replacement effect on the
// battlefield or an emblem that watches damage being dealt.
//
// Caller must hold g.mu.
func (g *Game) damageReplacedOnBoardLocked() bool {
	if CatalogReplacements == nil {
		return false
	}
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			for _, r := range CatalogReplacements(catalogAbilityKeyOf(&z.Cards[i])) {
				if !r.EntryOnly && (len(r.Watches) == 0 || triggerWatches(r.Watches, EventDealDamage)) {
					return true
				}
			}
		}
	}
	return false
}
