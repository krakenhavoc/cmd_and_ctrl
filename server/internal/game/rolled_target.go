package game

import (
	"slices"

	"github.com/google/uuid"
)

// rolled_target.go — S10-09 (#6479): a random target that depends on a
// type and an opponent rolled for an earlier random target.
//
//	Power Struggle: "During each player's upkeep, that player exchanges
//	control of random target artifact, creature or land he or she
//	controls, for control of random target permanent of the same type
//	that a random opponent controls."
//
// Under the owner's Q23 reading (docs/rulings/un-readings.md), "the same
// type" is the card type rolled for the first target: one of artifact,
// creature or land, drawn at random from those the first target has. "A
// random opponent" is an opponent of the first target's controller,
// drawn at random. Both are rolled in the CR 603.3d target walk, after
// the first target is drawn and before the second is, on the keyed
// "pick" stream the draws use, so an undo replays them.
//
// The rolls are DATA in two places, never a func:
//
//   - in the walk, on the frame (pickTargetFrame.rolls), bound onto the
//     dependent clause's relation copy (bindStepRolls) so the legal set
//     is the rolled type's permanents the rolled opponent controls;
//   - on the item, as CastValues (the stamp as_cast_opponent.go makes
//     too), bound again by itemAnnouncedClauses, so the CR 608.2b
//     re-check holds the second target to the same type and opponent.
//     The relation pointer the catalog shares is never written: each
//     binding makes its own copy.
//
// With no opponent left, or an anchor with none of the three types, the
// dependent clause has no legal target and the trigger is removed
// (CR 603.3d).

// TargetRolledTypeRandomOpponent is the dependent clause's relation:
// a permanent on the battlefield that has the type rolled for the anchor
// (artifact, creature or land) and is controlled by the opponent rolled
// for it. Build it with effects.OfRolledTypeARandomOpponentControls.
const TargetRolledTypeRandomOpponent TargetRelationKind = "rolled_type_random_opponent"

// rolledTargetTypes are the types the roll is made over, in roll order.
var rolledTargetTypes = []string{"Artifact", "Creature", "Land"}

// rolledTypeKey is the CastValues key of the rolled type: its index in
// rolledTargetTypes plus one. An on-disk identity: never renamed.
const rolledTypeKey = "rolled-target-type"

// rolledOpponentKeyPrefix keys the rolled opponent in CastValues, with
// the player's ID after it (asCastPoisonKey's shape). An on-disk
// identity: never renamed.
const rolledOpponentKeyPrefix = "rolled-target-opponent:"

// rolledRelation reports whether a clause's relation is rolled.
func rolledRelation(c *TargetClause) bool {
	return c != nil && c.Relation != nil && c.Relation.Kind == TargetRolledTypeRandomOpponent
}

// rollsFromValues reads the rolled type and opponent out of a CastValues
// map, or zero values when nothing was rolled.
func rollsFromValues(vals map[string]int) (string, uuid.UUID) {
	ty := ""
	if i := vals[rolledTypeKey]; i >= 1 && i <= len(rolledTargetTypes) {
		ty = rolledTargetTypes[i-1]
	}
	for k, v := range vals {
		if v == 1 && len(k) > len(rolledOpponentKeyPrefix) && k[:len(rolledOpponentKeyPrefix)] == rolledOpponentKeyPrefix {
			if id, err := uuid.Parse(k[len(rolledOpponentKeyPrefix):]); err == nil {
				return ty, id
			}
		}
	}
	return ty, uuid.Nil
}

// bindStepRolls binds the rolled type and opponent in `vals` onto every
// rolled relation among `steps`, each on its own copy of the relation.
// Nothing rolled binds nothing (the clause then admits nothing).
func bindStepRolls(steps []AnnouncedClause, vals map[string]int) {
	ty, opp := rollsFromValues(vals)
	if ty == "" || opp == uuid.Nil {
		return
	}
	for i := range steps {
		if !rolledRelation(&steps[i].Clause) {
			continue
		}
		r := *steps[i].Clause.Relation
		r.RolledType, r.RolledOpponent = ty, opp
		steps[i].Clause.Relation = &r
	}
}

// rollForStepLocked makes the walk's rolls for step `idx`, a rolled
// relation, once: the anchor's type among those it has, and an opponent
// of the anchor's controller still in the game. An anchor that is gone,
// has none of the types, or has no opponent rolls nothing. Caller must
// hold g.mu.
func (g *Game) rollForStepLocked(f *pickTargetFrame, idx int) {
	if f == nil || idx < 0 || idx >= len(f.steps) || !rolledRelation(&f.steps[idx].Clause) {
		return
	}
	if ty, opp := rollsFromValues(f.rolls); ty != "" && opp != uuid.Nil {
		return
	}
	slot := f.steps[idx].Clause.Relation.Slot
	var anchor *Card
	for _, t := range f.picked {
		if t.Mode == f.steps[idx].Mode && t.Slot == slot && t.Kind == TargetCard {
			anchor = findBattlefieldCard(g, t.ID)
		}
	}
	if anchor == nil {
		return
	}
	var types []int
	for i, ty := range rolledTargetTypes {
		if anchor.HasCardType(ty) {
			types = append(types, i)
		}
	}
	var opps []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && g.IsOpponent(anchor.Controller, p.ID) && !p.Eliminated && g.playerStillInLocked(p.ID) {
			opps = append(opps, p.ID)
		}
	}
	if len(types) == 0 || len(opps) == 0 {
		return
	}
	d := RandomDraw{Player: f.source.Controller, Source: f.source.InstanceID}
	ty := types[g.ChooseIndexAtRandomForEffect(d, len(types))]
	opp := opps[g.ChooseIndexAtRandomForEffect(d, len(opps))]
	f.rolls = map[string]int{rolledTypeKey: ty + 1, rolledOpponentKeyPrefix + opp.String(): 1}
	g.EmitEvent(Event{
		Kind:   EventOptionChosen,
		Actor:  f.source.Controller,
		CardID: f.source.InstanceID,
		Target: opp,
		Label:  "the same type: " + rolledTargetTypes[ty] + "; a random opponent: " + g.seatLabelLocked(opp) + " (at random)",
	})
}

// rolledRelationAdmitsLocked is TargetRolledTypeRandomOpponent's
// candidate test. Rolled, it is exact: a permanent on the battlefield of
// the rolled type that the rolled opponent controls. Not yet rolled (the
// CR 603.3d check before the walk, and the walk's offer of the first
// target), it is whether SOME roll could admit the candidate: it shares
// artifact, creature or land with the anchor and an opponent of the
// anchor's controller controls it. So the trigger is not removed before
// the rolls are made, and a roll that finds nothing removes it then.
// Caller must hold g.mu.
func (g *Game) rolledRelationAdmitsLocked(r *TargetRelation, anchor TargetRef, z *Zone, c *Card) bool {
	if r == nil || z == nil || z.Kind != ZoneBattlefield || c == nil {
		return false
	}
	if r.RolledType != "" && r.RolledOpponent != uuid.Nil {
		return slices.Contains(rolledTargetTypes, r.RolledType) && c.HasCardType(r.RolledType) && c.Controller == r.RolledOpponent
	}
	a := findBattlefieldCard(g, anchor.ID)
	if anchor.Kind != TargetCard || a == nil || c.Controller == a.Controller {
		return false
	}
	for _, ty := range rolledTargetTypes {
		if a.HasCardType(ty) && c.HasCardType(ty) {
			return true
		}
	}
	return false
}

// stampRolls copies the walk's rolls onto the item it built.
func stampRolls(item *StackItem, rolls map[string]int) {
	if item == nil || len(rolls) == 0 {
		return
	}
	if item.CastValues == nil {
		item.CastValues = make(map[string]int, len(rolls))
	}
	for k, v := range rolls {
		item.CastValues[k] = v
	}
}
