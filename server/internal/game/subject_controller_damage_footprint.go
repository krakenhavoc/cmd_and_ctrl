package game

// subject_controller_damage_footprint.go reads
// FootprintDamageSubjectController (#9992 section 2): Rampaging
// Ferocidon's "whenever another creature enters, this creature deals 1
// damage to that creature's controller". The player is fixed by the
// triggering entry before the batch exists: the entering object's
// controller as the ability triggered, read off the trigger's snapshot
// (TriggerContext.Object), so a creature that changes hands or leaves in
// response still costs the player who controlled it as it entered. It is
// then FootprintDamageDrawer's damage, for that one player.

// FootprintDamageSubjectController: the item's source deals N damage to
// the controller, as it entered, of the permanent whose entering
// triggered the item (its Trigger.Object on an EventETB). One player
// fixed by the triggering event, read only while that player is in the
// game, with FootprintDamageDrawer's damage-source questions.
const FootprintDamageSubjectController FootprintKind = "damage_subject_controller"

// addSubjectControllerDamageLocked adds the step's damage to a. No entry,
// no snapshot of the entering object, or a controller who has left the
// game: refused.
//
// Caller must hold g.mu.
func (g *Game) addSubjectControllerDamageLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Object == nil {
		return false
	}
	victim := g.playerByIDLocked(t.Trigger.Object.Controller)
	if victim == nil || victim.Eliminated {
		return false
	}
	if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
		return false
	}
	a.life[victim.ID] |= lifeDown
	a.lifeLoss[victim.ID] += s.N
	a.emit(EventDealDamage, EventChangeLife)
	return true
}
