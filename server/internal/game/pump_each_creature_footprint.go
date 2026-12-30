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
// footprintSourcePowerLocked reads it. With Attacking, WithKeyword narrows
// the set to the attackers that have a keyword as the item resolves
// (Kangee, Sky Warden's flying attackers; Telim'Tor's flanking ones,
// #8852): the read is the same, every attacker declared pumped, and the
// step reads that keyword, so it is no keyword tie (keywordTieSteps) and
// is refused while a static on the board could change a keyword.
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
		if s.WithKeyword != "" && g.keywordStaticOnBoardLocked() {
			// Which attackers have the keyword could change partway
			// through the batch with what a static grants or takes
			// away, which no step declares (#8852).
			return false
		}
		return g.addAttackerSetPumpLocked(a, t, false)
	}
	if s.Subtype != "" && s.LandCreatures || s.WithKeyword != "" {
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

// keywordStaticOnBoardLocked reports a continuous effect that could change
// which permanents have a keyword while a batch resolves (#8852): a static
// of a permanent, an emblem, a plane or a card in another zone in layers 1
// to 6 (a copy, a control change, a text or type change that takes an
// ability away, or a grant or removal of abilities), whoever it applies
// to, since its condition or its affected set can change with what
// another item does. A scoped record from a resolved spell or ability
// applies to the objects it locked in (CR 611.2c) and stays as it is
// until its duration ends, so it is read past unless it lasts for some
// other span than the turn, the combat or the next turn, or for good.
// Printed keywords, and counters that grant one, are on the permanent
// itself: another item changes them only by writing it, which the step's
// read of each attacker sees. An effect type this does not list counts.
//
// Caller must hold g.mu.
func (g *Game) keywordStaticOnBoardLocked() bool {
	for i := range g.ScopedEffects {
		switch g.ScopedEffects[i].Duration.Kind {
		case UntilEndOfTurn, UntilYourNextTurn, UntilEndOfCombat, Indefinite:
		default:
			return true
		}
	}
	scoped := len(g.scopedContinuousEffectsLocked())
	for _, eff := range g.activeStaticAbilitiesLocked()[scoped:] {
		switch e := eff.(type) {
		case keywordCounterEffect, suspectedEffect, honeCounterEffect, basePTCounterEffect:
			// Each a fixed change to the one permanent it names.
		case staticContinuousEffect:
			if e.ability.Layer <= Layer6Ability {
				return true
			}
		default:
			return true
		}
	}
	return false
}
