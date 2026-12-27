package legal_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// team_attacks_test.go: CR 805.10b (ADR 0248 §7, #8618). The active team
// has one combined attack. After the active seat has declared an
// attacker and passed, its teammate holds priority in declare attackers
// and is offered its own creatures' attacks. Before the fix the active
// seat's pass ended the declaration, so in 143 of 143 arena combats
// where the active seat attacked, its teammate's creatures stayed home.
func TestTeammateIsOfferedAttacksAfterTheActiveSeatAttacks(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	mine := battlefieldCard(g, g.Seats[0], game.Card{Name: "Active Attacker", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
	battlefieldCard(g, g.Seats[1], game.Card{Name: "Teammate Attacker", TypeLine: "Creature — Test", Power: 3, Toughness: 3})
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(mine, g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if g.Turn.PriorityHolder != 1 {
		t.Fatalf("priority with seat %d after the active seat's pass, want its teammate", g.Turn.PriorityHolder)
	}
	var attacks []string
	for _, m := range legal.EnumerateFor(g, g.Seats[1].ID) {
		if m.Type == legal.TypeDeclareAttacker && strings.Contains(m.Label, "Teammate Attacker") {
			attacks = append(attacks, m.Label)
		}
	}
	// Seats 2 and 3, the defending team; never seat 0 (CR 805.10a).
	if len(attacks) != 2 {
		t.Fatalf("the teammate is offered %d attacks (%v), want one at each defending player", len(attacks), attacks)
	}
}
