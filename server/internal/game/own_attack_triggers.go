package game

import "github.com/google/uuid"

// own_attack_triggers.go — S9-14 (#6479): "If it has any 'Whenever this
// creature attacks' triggers, those trigger" (The Vast Scrier).
//
// A creature put onto the battlefield attacking was never declared as an
// attacker, so it has no EventAttack and its "whenever this creature
// attacks" abilities do not trigger (CR 508.3a, 508.4). The Vast Scrier
// says they do. Emitting an EventAttack would be wrong: every other
// permanent's "whenever a creature attacks" would see it too. So the
// creature's own abilities are asked directly, with the attack event they
// would have seen, and only those that are about THIS creature attacking:
// a row that would also trigger for another creature's attack (a "whenever
// a creature you control attacks" printed on the same creature) is not a
// "whenever this creature attacks" trigger and is skipped. Keyword
// triggers (annihilator, battle cry, myriad, …) are rows of the creature
// like any other (ownTriggersOf), so they are included.
//
// No route from Game to a func is added: the rows are the catalog's, read
// through triggersOf as every harvest reads them.

// TriggerOwnAttackTriggersForEffect makes the "whenever this creature
// attacks" triggered abilities of the permanent `creatureID` trigger as
// though it had been declared attacking `defender`, and returns how many
// did. Nothing happens for a creature that is not on the battlefield.
//
// Caller must hold g.mu in write mode.
func (g *Game) TriggerOwnAttackTriggersForEffect(creatureID, defender uuid.UUID) int {
	if CatalogTriggers == nil {
		return 0
	}
	g.RecomputeLayersIfStaleLocked()
	c := findBattlefieldCard(g, creatureID)
	if c == nil {
		return 0
	}
	source := *c
	ev := Event{Kind: EventAttack, Seq: g.eventSeq, Batch: g.eventBatch, Actor: source.Controller, CardID: creatureID, Target: defender}
	probe := ev
	probe.CardID = uuid.New()
	lki := source.Effective()
	pass := g.newHarvestPassLocked(ev)
	n := 0
	for _, t := range triggersOf(&source) {
		if !TriggerWatchesFromZone(t, ZoneBattlefield) || !triggerWatches(t.Watches, EventAttack) {
			continue
		}
		if t.AppliesTo == nil || !t.AppliesTo(ev, &source, lki, g) || t.AppliesTo(probe, &source, lki, g) {
			continue
		}
		g.harvestMatchLocked(&pass, source, lki, t, triggerOfPermanent)
		n++
	}
	return n
}
