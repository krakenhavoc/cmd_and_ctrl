package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_tap_budget_test.go — #7734: how many permanents a convoke or
// improvise cast may tap is measured on the spell's TOTAL cost, after the
// board's cost modifiers (CR 601.2f; CR 702.51a and 702.126a: "for each
// generic mana in this spell's total cost"), not on the cost before them.
// A tax can be convoked, and a reduction leaves fewer symbols to tap for.

const goblinElectromancerOracle = "81f06f84-1580-43c0-89d5-08d34541a519" // instants and sorceries cost {1} less

func castStokeTapping(t *testing.T, g *game.Game, seat *game.Player, spell uuid.UUID, taps []uuid.UUID) error {
	t.Helper()
	return g.Clone().CastSpell(seat.ID, spell, game.CastSpellParams{
		Strict: true, AutoTap: true, TapIDs: taps,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID}},
	})
}

// Under Thalia, Guardian of Thraben, Stoke the Flames costs {3}{R}{R}:
// five red creatures pay all of it, the {1} tax included.
func TestConvokePaysACostIncrease(t *testing.T) {
	g, seat := castTapsTable(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	battlefieldCard(g, opp, game.Card{Name: "Thalia, Guardian of Thraben", TypeLine: "Legendary Creature — Human Soldier", ManaCost: "{1}{W}", OracleID: thaliaOracle, Power: 2, Toughness: 1})
	var taps []uuid.UUID
	for i := 0; i < 5; i++ {
		taps = append(taps, battlefieldCard(g, seat, redBear(i)))
	}
	spell := handCard(seat, stokeTheFlames())
	if err := castStokeTapping(t, g, seat, spell, taps); err != nil {
		t.Fatalf("five red creatures convoking a {3}{R}{R} Stoke the Flames: %v", err)
	}
}

// With Goblin Electromancer, Stoke the Flames costs {1}{R}{R}: three
// creatures pay it, and a fourth would be tapped for nothing.
func TestConvokeCantTapPastAReducedCost(t *testing.T) {
	g, seat := castTapsTable(t)
	battlefieldCard(g, seat, game.Card{Name: "Goblin Electromancer", TypeLine: "Creature — Goblin Wizard", ManaCost: "{U}{R}", OracleID: goblinElectromancerOracle, Colors: []string{"U", "R"}, Power: 2, Toughness: 2, Tapped: true})
	var taps []uuid.UUID
	for i := 0; i < 4; i++ {
		taps = append(taps, battlefieldCard(g, seat, redBear(i)))
	}
	spell := handCard(seat, stokeTheFlames())
	if err := castStokeTapping(t, g, seat, spell, taps[:3]); err != nil {
		t.Fatalf("three creatures convoking a {1}{R}{R} Stoke the Flames: %v", err)
	}
	if err := castStokeTapping(t, g, seat, spell, taps); err == nil {
		t.Fatal("four creatures accepted at a three-mana Stoke the Flames: one is tapped for nothing")
	}
}
