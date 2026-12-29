package heuristic_test

import (
	"sort"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rockCard is a mana rock in hand: a colourless artifact whose one row
// makes produced.
func rampRock(id, name, cost, produced string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	return c
}

// typed is spell with its type line.
func withType(c protocol.CardView, typeLine string) protocol.CardView {
	c.TypeLine = typeLine
	return c
}

// lockedFor is the enumerator's use of the prices for a cast costing n
// generic mana (legal.Options.KeepManaSources): equal prices are one
// group, the highest first, and a group is locked only while the sources
// left unlocked still number n. It returns the sources left to pay.
func lockedFor(price func(string) float64, sources []protocol.CardView, n int) map[string]bool {
	groups := map[float64][]string{}
	var keys []float64
	for _, s := range sources {
		v := price(s.InstanceID)
		if v <= 0 {
			continue
		}
		if _, ok := groups[v]; !ok {
			keys = append(keys, v)
		}
		groups[v] = append(groups[v], s.InstanceID)
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(keys)))
	locked := map[string]bool{}
	for _, v := range keys {
		if len(sources)-len(locked)-len(groups[v]) < n {
			continue
		}
		for _, id := range groups[v] {
			locked[id] = true
		}
	}
	payers := map[string]bool{}
	for _, s := range sources {
		if !locked[s.InstanceID] {
			payers[s.InstanceID] = true
		}
	}
	return payers
}

func cardNames(cards []protocol.CardView, ids map[string]bool) []string {
	var out []string
	for _, c := range cards {
		if ids[c.InstanceID] {
			out = append(out, c.Name)
		}
	}
	return out
}

func offRampTarget() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.RockKeepsRampTarget = false
	// #9978's reserve keeps a held card payable too, and on these boards
	// spares the ramp target's colour by itself.
	cfg.ReserveKeepsHeldCard = false
	return heuristic.NewWithConfig(cfg)
}

// #8120, seed 10010000 (blc-animated-army, own turn 3): Mind Stone {2}
// planned before Bello, Bard of the Brambles {1}{R}{G} in the command
// zone, from two Forests, a Mountain and Trailtracker Scout. The rock was
// paid with the Mountain and the Scout, so no red was left for Bello.
// The Mountain is kept: Mind Stone's {C} pays Bello's {1}.
func TestARockKeepsTheCommandersColoursItRampsInto(t *testing.T) {
	forestA := manaLand(cardID(1), 0, "Forest", "Basic Land — Forest", "{G}")
	forestB := manaLand(cardID(2), 0, "Forest", "Basic Land — Forest", "{G}")
	mountain := manaLand(cardID(3), 0, "Mountain", "Basic Land — Mountain", "{R}")
	scout := creature(cardID(4), 0, "Trailtracker Scout", 1, 1, func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B|R|G}", ColorOptions: [][]string{{"W", "U", "B", "R", "G"}}}}
	})
	stone := rampRock(cardID(10), "Mind Stone", "{2}", "{C}")
	hydra := withType(spell(cardID(11), 0, "Steelbane Hydra", "{X}{G}{G}"), "Creature — Turtle Hydra")
	calamity := withType(spell(cardID(12), 0, "Calamity of Cinders", "{5}{R}{R}"), "Sorcery")
	greaves := withType(spell(cardID(13), 0, "Lightning Greaves", "{2}"), "Artifact — Equipment")
	bello := withType(spell(cardID(20), 0, "Bello, Bard of the Brambles", "{1}{R}{G}"), "Legendary Creature — Raccoon Bard")
	bello.IsCommander = true
	seat := newSeat(0, withHand(stone, hydra, calamity, greaves))
	seat.Command.Cards = []protocol.CardView{bello}
	sources := []protocol.CardView{forestA, forestB, mountain, scout}
	v := newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(sources...), withTurn(3, 0, "precombat_main"))

	payers := lockedFor(keepPrice(t, heuristic.New(), v, stone), sources, 2)
	if payers[mountain.InstanceID] {
		t.Errorf("Mind Stone is paid from %v: the Mountain is Bello's only red", cardNames(sources, payers))
	}
	if off := lockedFor(keepPrice(t, offRampTarget(), v, stone), sources, 2); !off[mountain.InstanceID] {
		t.Errorf("off pays from %v; the board no longer shows #8120 (the Mountain paid)", cardNames(sources, off))
	}
}

// #8120, seed 10010300 (otc-most-wanted, own turn 4): Sol Ring planned
// before Atsushi, the Blazing Sky {2}{R}{R}, with Terminate {B}{R} held.
// Terminate's reserve took the Mountain, so the rock was paid with
// Spectator Seating, the other red source. Both red sources are kept.
func TestARockKeepsItsRampTargetOverAHeldInstant(t *testing.T) {
	swampA := manaLand(cardID(1), 0, "Swamp", "Basic Land — Swamp", "{B}")
	seating := dualLand(cardID(2), 0, "Spectator Seating", "R", "W")
	mountain := manaLand(cardID(3), 0, "Mountain", "Basic Land — Mountain", "{R}")
	swampB := manaLand(cardID(4), 0, "Swamp", "Basic Land — Swamp", "{B}")
	dunes := manaLand(cardID(5), 0, "Dunes of the Dead", "Land — Desert", "{C}")
	ring := rampRock(cardID(10), "Sol Ring", "{1}", "{C}{C}")
	kamber := withType(spell(cardID(11), 0, "Kamber, the Plunderer", "{3}{B}"), "Legendary Creature — Human Rogue")
	bandana := withType(spell(cardID(12), 0, "Dream-Thief's Bandana", "{2}"), "Artifact — Equipment")
	terminate := spell(cardID(13), 0, "Terminate", "{B}{R}")
	graverobber := withType(spell(cardID(14), 0, "Charred Graverobber", "{2}{B}"), "Creature — Zombie")
	atsushi := withType(spell(cardID(15), 0, "Atsushi, the Blazing Sky", "{2}{R}{R}"), "Legendary Creature — Dragon Spirit")
	sources := []protocol.CardView{swampA, seating, mountain, swampB, dunes}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(kamber, bandana, terminate, graverobber, atsushi, ring)), newSeat(1)},
		withBattlefield(sources...), withTurn(4, 0, "precombat_main"))

	payers := lockedFor(keepPrice(t, heuristic.New(), v, ring), sources, 1)
	if payers[seating.InstanceID] || payers[mountain.InstanceID] {
		t.Errorf("Sol Ring is paid from %v: Atsushi needs both red sources", cardNames(sources, payers))
	}
	if off := lockedFor(keepPrice(t, offRampTarget(), v, ring), sources, 1); !off[seating.InstanceID] {
		t.Errorf("off pays from %v; the board no longer shows #8120 (Spectator Seating paid)", cardNames(sources, off))
	}
}

// #8120, seed 10010305 (otc-grand-larceny, own turn 3): Thought Vessel
// planned before Tower Winder {1}{G}, with Brainstorm {U} held. The
// Island was reserved for Brainstorm, so Woodland Cemetery, the only
// green, paid for the rock.
func TestARockKeepsTheOnlyGreenForItsRampTarget(t *testing.T) {
	cemetery := dualLand(cardID(1), 0, "Woodland Cemetery", "B", "G")
	island := manaLand(cardID(2), 0, "Island", "Basic Land — Island", "{U}")
	swamp := manaLand(cardID(3), 0, "Swamp", "Basic Land — Swamp", "{B}")
	vessel := rampRock(cardID(10), "Thought Vessel", "{2}", "{C}")
	oni := withType(spell(cardID(11), 0, "Silent-Blade Oni", "{3}{U}{U}{B}{B}"), "Creature — Demon Ninja")
	talrand := withType(spell(cardID(12), 0, "Talrand, Sky Summoner", "{2}{U}{U}"), "Legendary Creature — Merfolk Wizard")
	winder := withType(spell(cardID(13), 0, "Tower Winder", "{1}{G}"), "Creature — Snake")
	brainstorm := spell(cardID(14), 0, "Brainstorm", "{U}")
	sources := []protocol.CardView{cemetery, island, swamp}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(vessel, oni, talrand, winder, brainstorm)), newSeat(1)},
		withBattlefield(sources...), withTurn(3, 0, "precombat_main"))

	payers := lockedFor(keepPrice(t, heuristic.New(), v, vessel), sources, 2)
	if payers[cemetery.InstanceID] {
		t.Errorf("Thought Vessel is paid from %v: Woodland Cemetery is Tower Winder's only green", cardNames(sources, payers))
	}
	if off := lockedFor(keepPrice(t, offRampTarget(), v, vessel), sources, 2); !off[cemetery.InstanceID] {
		t.Errorf("off pays from %v; the board no longer shows #8120 (Woodland Cemetery paid)", cardNames(sources, off))
	}
}

// #8120, seed 10010500 (m3c-eldrazi-incursion, own turn 4): Talisman of
// Progress planned before Chittering Dispatcher {2}{G}. Talisman of
// Impulse {2}, cheaper, was reserved first, and the Forest paid for the
// rock. The Forest is kept.
func TestARockKeepsTheCostlierRampTargetOverACheaperCard(t *testing.T) {
	shrine := manaLand(cardID(1), 0, "Shrine of the Forsaken Gods", "Land", "{C}")
	forest := manaLand(cardID(2), 0, "Forest", "Basic Land — Forest", "{G}")
	stone := rampRock(cardID(3), "Mind Stone", "{2}", "{C}")
	stone.Controller = seatID(0).String()
	stone.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{1}, {T}, Sacrifice Mind Stone: Draw a card."}}
	apparatus := rampRock(cardID(4), "Conversion Apparatus", "{3}", "{C}")
	apparatus.Controller = seatID(0).String()
	progress := rampRock(cardID(10), "Talisman of Progress", "{2}", "{C}")
	impulse := rampRock(cardID(11), "Talisman of Impulse", "{2}", "{C}")
	dispatcher := withType(spell(cardID(12), 0, "Chittering Dispatcher", "{2}{G}"), "Creature — Eldrazi Insect")
	taskmaster := withType(spell(cardID(13), 0, "Hideous Taskmaster", "{6}{R}"), "Creature — Eldrazi Horror")
	brainstorm := spell(cardID(14), 0, "Brainstorm", "{U}")
	sources := []protocol.CardView{shrine, forest, stone, apparatus}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(brainstorm, taskmaster, dispatcher, progress, impulse)), newSeat(1)},
		withBattlefield(sources...), withTurn(4, 0, "precombat_main"))

	payers := lockedFor(keepPrice(t, heuristic.New(), v, progress), sources, 2)
	if payers[forest.InstanceID] {
		t.Errorf("Talisman of Progress is paid from %v: the Forest is Chittering Dispatcher's only green", cardNames(sources, payers))
	}
	if off := lockedFor(keepPrice(t, offRampTarget(), v, progress), sources, 2); !off[forest.InstanceID] {
		t.Errorf("off pays from %v; the board no longer shows #8120 (the Forest paid)", cardNames(sources, off))
	}
}

// Outside its own main phase a rock is paid as before: the targets are
// sorcery-speed casts, and an opponent's turn has none.
func TestARockKeepsNoRampTargetOnAnOpponentsTurn(t *testing.T) {
	mountain := manaLand(cardID(3), 0, "Mountain", "Basic Land — Mountain", "{R}")
	forest := manaLand(cardID(1), 0, "Forest", "Basic Land — Forest", "{G}")
	stone := rampRock(cardID(10), "Mind Stone", "{2}", "{C}")
	stone.TypeLine = "Artifact"
	bello := withType(spell(cardID(20), 0, "Bello, Bard of the Brambles", "{1}{R}{G}"), "Legendary Creature — Raccoon Bard")
	bello.IsCommander = true
	seat := newSeat(0, withHand(stone))
	seat.Command.Cards = []protocol.CardView{bello}
	v := newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(mountain, forest), withTurn(3, 1, "end"))
	price := keepPrice(t, heuristic.New(), v, stone)
	if price(mountain.InstanceID) != 0 || price(forest.InstanceID) != 0 {
		t.Errorf("Mountain %.2f, Forest %.2f on an opponent's turn, want 0 and 0", price(mountain.InstanceID), price(forest.InstanceID))
	}
}
