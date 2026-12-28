package game

// pump_each_creature_footprint.go — what the trigger-order check makes of
// "creatures you control get +N/+M until end of turn" in a triggered
// ability (#8757): Canyon Jerboa's landfall, Wildfire Elemental, Kangee,
// Zhao, Ruthless Admiral (FootprintPumpEachCreature).
//
// The set of creatures is locked in as the item resolves (CR 611.2c): each
// creature its controller controls then gets a layer-7c record (CR
// 613.4c). Each of them is read and pumped, and the set itself is read:
// another item that puts a creature onto the battlefield under that player
// adds one only if it resolves first. It is FootprintCounterOnEachCreature's
// set with FootprintPumpOtherAttackers' pump: a positive pump emits no
// event and kills nothing, so two items that only pump a creature commute
// on it (pumpsCommuteOn).

// FootprintPumpEachCreature: each creature the item's controller controls
// as it resolves gets a positive pump until end of turn (#8757). N is the
// power; a step is declared only when neither value is negative. See
// pump_each_creature_footprint.go.
const FootprintPumpEachCreature FootprintKind = "pump_each_creature"

// addPumpEachCreatureLocked adds a FootprintPumpEachCreature step.
//
// Caller must hold g.mu.
func (g *Game) addPumpEachCreatureLocked(a *triggerAccess, t *StackItem) bool {
	if g.Battlefield == nil {
		return false
	}
	you := t.Controller
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != you || !c.IsCreature() {
			continue
		}
		a.reads[c.InstanceID] = true
		a.pumped[c.InstanceID] = true
	}
	// Whether each is a creature, and who controls it, is read through
	// the layers; so is the set.
	a.traitReads = true
	a.boardReads = a.boardReads || g.boardChangesCreatureOrControlLocked()
	a.creatureSetReads = true
	return true
}
