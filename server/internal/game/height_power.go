package game

// height_power.go — The Judge of Height (S9-21, #6479):
//
//	"The Judge of Height gets +1/+0 for each creature on the battlefield
//	 that it's taller than. (A creature's height is equal to its toughness
//	 plus its mana value.)"
//
// A layer-7c effect (CR 613.4c) whose amount reads every other creature's
// toughness. Any effect that changes a creature's toughness changes what this
// one does, so this one depends on each of them (CR 613.8a) and is applied
// after them; the toughness it reads is the one every other 7a-7c effect and
// the P/T counters left. It changes only the Judge's power, which no height
// reads, so nothing depends back on it. It is therefore applied as a fold
// once the pass has run (as foldPTLockLocked is), in the 7c position:
//
//   - a creature whose P/T a 7d switch swapped is measured by its toughness
//     before the switch (its finished power), since 7c precedes 7d;
//   - on a switched Judge the bonus lands in toughness, where 7d moved the
//     power it was added to;
//   - a Judge held at fixed P/T ("can't be anything other than N/M",
//     PTLocked) gets nothing.
//
// Heights are all read before any Judge's bonus is added, so two Judges (two
// players' legendary creatures) measure the same board. A Judge is not
// taller than itself. Read from a permanent with its abilities
// (CardDef.PowerPerShorterCreature).

// foldHeightPowerLocked adds each Judge's bonus. Caller holds g.mu in write
// mode (the layer pass).
func (g *Game) foldHeightPowerLocked() {
	if g.Battlefield == nil || CatalogLookup == nil {
		return
	}
	type judge struct {
		i, per int
	}
	var judges []judge
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective == nil || !typeListHas(c.effective.Types, "Creature") {
			continue
		}
		if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && d.PowerPerShorterCreature > 0 {
			judges = append(judges, judge{i: i, per: d.PowerPerShorterCreature})
		}
	}
	if len(judges) == 0 {
		return
	}
	heights := make([]int, len(g.Battlefield.Cards))
	creature := make([]bool, len(g.Battlefield.Cards))
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective == nil || !typeListHas(c.effective.Types, "Creature") {
			continue
		}
		creature[i] = true
		heights[i] = creatureHeight(c)
	}
	for _, j := range judges {
		ch := g.Battlefield.Cards[j.i].effective
		if ch.PTLocked {
			continue
		}
		n := 0
		for i := range heights {
			if i != j.i && creature[i] && heights[i] < heights[j.i] {
				n++
			}
		}
		if n == 0 {
			continue
		}
		bonus := SaturatingMul(n, j.per)
		if ch.PTSwitched {
			ch.Toughness = SaturatingAdd(ch.Toughness, bonus)
		} else {
			ch.Power = SaturatingAdd(ch.Power, bonus)
		}
	}
}

// creatureHeight is the card's "height", toughness plus mana value, with
// the toughness as layer 7c left it (before a 7d switch).
func creatureHeight(c *Card) int {
	power, toughness := ptWithCounters(*c.effective, c.Counters)
	if c.effective.PTSwitched && !c.effective.PTLocked {
		toughness = power
	}
	return SaturatingAdd(toughness, c.ManaValue())
}
