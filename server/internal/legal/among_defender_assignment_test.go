package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// among_defender_assignment_test.go — S82 seam S10-19 (#6479), Butcher
// Orgg: "You may assign this creature's combat damage divided as you choose
// among defending player and/or any number of creatures they control." The
// move list offers the damage it would assign anyway first, then all of it
// to the defending player, then lethal on one creature with the rest to the
// player, and every move is one the engine accepts.
func TestAmongDefenderAssignmentMoves(t *testing.T) {
	prev := game.CatalogDividesAmongDefender
	game.CatalogDividesAmongDefender = func(key string) bool { return key == "test-butcher-orgg" }
	t.Cleanup(func() { game.CatalogDividesAmongDefender = prev })

	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(def)
	orgg := battlefieldCard(g, me, game.Card{Name: "Butcher Orgg", TypeLine: "Creature — Orgg", Power: 6, Toughness: 6, OracleID: "test-butcher-orgg"})
	bear := battlefieldCard(g, def, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	wall := battlefieldCard(g, def, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 5})
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(orgg, def.ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepCombatDamage)

	moves := assignmentMoves(t, g, me.ID)
	if len(moves) != 3 {
		t.Fatalf("%d moves, want all to the player and lethal on each of 2 creatures: %v", len(moves), labels(moves))
	}
	first, toPlayer := splitOf(t, moves[0])
	if toPlayer != 6 || first[bear]+first[wall] != 0 {
		t.Errorf("canonical = %v + %d to the player, want all 6 to the player", first, toPlayer)
	}
	for _, m := range moves[1:] {
		sp, tr := splitOf(t, m)
		if !((sp[bear] == 2 && sp[wall] == 0 && tr == 4) || (sp[wall] == 5 && sp[bear] == 0 && tr == 1)) {
			t.Errorf("move %q = %v + %d, want lethal on one creature and the rest to the player", m.Label, sp, tr)
		}
	}
	dispatchAll(t, g, me.ID, moves)
}
