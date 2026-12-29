package heuristic

// mv_animate_equipment.go extends data78's Config.ManaValueAnimateTappedOwn
// (#8037, mv_animate_tapped.go) to an attached Equipment (#10153, data169).
//
// At an Emperor table (seed 16920604, round 7) the emperor aimed Karn, the
// Great Creator's +1 at its general's Swiftfoot Boots (+1.10, over the +1
// with no pick at +0.70) while the Boots equipped that general's creature.
// An Equipment that is also a creature can't equip a creature (CR 301.5c),
// so the state-based action unattached the Boots (CR 704.5n): the creature
// lost hexproof and haste, and the 2/2 the Boots became was only a body in
// reach of removal and wipes. A pick of the bot's own, or (with #10039's
// switch) its teammate's, untapped artifact keeps the ordinary price
// because the animated artifact can attack or block. An attached Equipment
// or Fortification is the exception: the change takes it off what it is
// attached to. With the switch such a pick is priced as a tapped one is,
// the body it exposes, below no pick. An opponent's attached Equipment is
// left to mv_animate.go's ordinary path.

// animatesOwnAttached reports whether a pick is the bot's own (or its
// teammate's) noncreature Equipment or Fortification attached to a
// permanent, which the change unattaches.
func (st *state) animatesOwnAttached(t targetRef) bool {
	if t.Kind == "player" {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && st.animateOwnSide(c) && !isCreature(c) && isEquipment(c) &&
		c.AttachedTo != nil && c.AttachedTo.Kind == "card"
}
