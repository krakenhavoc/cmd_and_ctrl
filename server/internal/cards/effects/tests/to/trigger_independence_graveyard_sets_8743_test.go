package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_graveyard_sets_8743_test.go — #8743: the dies
// triggers that read a graveyard or return other cards from one
// (Reveillark, World Shaper, Skyfisher Spider, Luminous Broodmoth). The
// boards are trigger_independence_dies_moves_8743_test.go's.

func init() {
	d8743Cards["Forsaken Drifters"] = d8743Card{"Creature — Zombie Lizard", effectstest.OracleByName("Forsaken Drifters"), 4, 2, nil}
}

func d8743Yard(cards ...string) func(*testing.T, *game.Game, *game.Player) {
	return func(_ *testing.T, _ *game.Game, me *game.Player) {
		for _, name := range cards {
			switch name {
			case "Old Elf":
				d8743Graveyard(me, name, "Creature — Elf", "", 1, 1)
			case "Golgari Guildgate":
				d8743Graveyard(me, name, "Land — Gate", effectstest.OracleByName(name), 0, 0)
			case "Watery Grave":
				d8743Graveyard(me, name, "Land — Island Swamp", effectstest.OracleByName(name), 0, 0)
			default:
				d8743Graveyard(me, name, "Basic Land — "+name, "", 0, 0)
			}
		}
	}
}

// d8743Milled puts a land and a creature on top of the library, for
// Forsaken Drifters to mill.
func d8743Milled(_ *testing.T, _ *game.Game, me *game.Player) {
	for name, line := range map[string]string{"Milled Forest": "Basic Land — Forest", "Milled Elf": "Creature — Elf"} {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: name, TypeLine: line, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	}
}

func TestGraveyardReadersAskForNoOrder(t *testing.T) {
	parallelUnlessRace(t)
	lands := d8743Yard("Forest", "Swamp", "Golgari Guildgate")
	d8743Quiet(t, map[string]d8743Board{
		"Reveillark":       {cards: []string{"Reveillark", "Blood Artist"}, aims: []string{"Bear A", "Old Elf"}, setup: d8743Yard("Old Elf")},
		"World Shaper":     {cards: []string{"World Shaper", "Blood Artist"}, setup: lands},
		"Skyfisher Spider": {cards: []string{"Skyfisher Spider", "Blood Artist"}},
		// Broodmoth itself flies; Bear A and Blood Artist come back.
		"Luminous Broodmoth":            {cards: []string{"Luminous Broodmoth", "Blood Artist"}},
		"lands and a creature":          {cards: []string{"World Shaper", "Murderous Rider", "Enduring Curiosity"}, setup: lands},
		"lands beside a creature count": {cards: []string{"World Shaper", "Skyfisher Spider"}, setup: lands},
		"lands beside Reveillark":       {cards: []string{"World Shaper", "Reveillark"}, aims: []string{"Bear A"}, setup: lands},
	})
}

// Forsaken Drifters mills a land World Shaper would return and a creature
// Skyfisher Spider would count; Skyfisher Spider counts the creature
// Reveillark takes away; Luminous Broodmoth wants the Rider that Murderous
// Rider puts on the bottom.
func TestGraveyardReadersAskBesideAnother(t *testing.T) {
	d8743Asks(t, map[string]d8743Board{
		"World Shaper":       {cards: []string{"World Shaper", "Forsaken Drifters"}, setup: d8743Milled},
		"Skyfisher Spider":   {cards: []string{"Skyfisher Spider", "Forsaken Drifters"}, setup: d8743Milled},
		"Reveillark":         {cards: []string{"Reveillark", "Skyfisher Spider"}, aims: []string{"Bear A"}},
		"Luminous Broodmoth": {cards: []string{"Luminous Broodmoth", "Murderous Rider"}},
		"Broodmoth and Lark": {cards: []string{"Luminous Broodmoth", "Reveillark"}, aims: []string{"Bear A"}},
	})
}

// A land that brings a choice onto the battlefield is not described, so
// World Shaper asks beside anything.
func TestWorldShaperAsksWithAShockLand(t *testing.T) {
	b := d8743Board{cards: []string{"World Shaper", "Enduring Curiosity"}, setup: d8743Yard("Watery Grave")}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, name := range b.cards {
		d8743Push(t, g, me.ID, name)
	}
	b.setup(t, g, me)
	effectstest.ToMain(t, g)
	if ch := wrath(t, g); ch == nil {
		t.Error("no prompt beside a land that asks a question as it enters")
	}
}
