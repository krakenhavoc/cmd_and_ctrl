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
// Two narrowings (#8852). With Subtype ("Human creatures you control get
// +1/+0", Riot Ringleader), every creature the controller controls is
// still declared read and pumped, which can only ask more, but the set
// that can grow is the creatures of that subtype: another item that puts
// a creature onto the battlefield joins it only if it may have the
// subtype (subtypeReads, as for FootprintCounterOnEachSubtype). With
// Attacking ("attacking creatures get +1/+1", Iroh, Firebending
// Instructor), the set is every attacking creature, whoever controls it
// (a teammate's too in Two-Headed Giant), the item's source included: the
// read is addAttackerSetReadLocked's, and a permanent put onto the
// battlefield isn't attacking (CR 506.3), so only a token created
// attacking joins it. With LandCreatures (Jyoti, Moag Ancient, #9903)
// the set is the land creatures: every land and creature of the
// controller's is read, and a land entering joins it (landSetReads).
// AmountFromSourcePower sizes the pump by the source's power, read as
// footprintSourcePowerLocked reads it.
//
// Caller must hold g.mu.
func (g *Game) addPumpEachCreatureLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if g.Battlefield == nil {
		return false
	}
	if s.AmountFromSourcePower {
		// "+X/+X, where X is this creature's power" (Jyoti, Moag
		// Ancient, #9903): the source's power through the layers as the
		// item resolves, so a pump or counter on it in the batch asks. A
		// power that isn't above zero would lower nothing or something,
		// and is refused.
		if _, ok := g.footprintSourcePowerLocked(a, t); !ok {
			return false
		}
	}
	if s.Attacking {
		if s.Subtype != "" || s.LandCreatures {
			return false
		}
		return g.addAttackerSetPumpLocked(a, t, false)
	}
	if s.Subtype != "" && s.LandCreatures {
		return false
	}
	you := t.Controller
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != you {
			continue
		}
		if s.LandCreatures && c.IsLand() {
			a.reads[c.InstanceID] = true
		}
		if !c.IsCreature() {
			continue
		}
		a.reads[c.InstanceID] = true
		a.pumped[c.InstanceID] = true
	}
	// Whether each is a creature, and who controls it, is read through
	// the layers; so is the set.
	a.traitReads = true
	a.boardReads = a.boardReads || g.boardChangesCreatureOrControlLocked()
	if s.Subtype != "" {
		a.subtypeReads = append(a.subtypeReads, g.TextReaderForEffect(t).TextSubtype(s.Subtype))
		return true
	}
	if s.LandCreatures {
		a.landSetReads = true
		return true
	}
	a.creatureSetReads = true
	return true
}
