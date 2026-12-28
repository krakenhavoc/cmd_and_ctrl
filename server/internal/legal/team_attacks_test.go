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
	g := teamAttackGame(t)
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

// teamAttackGame is a started Two-Headed Giant game with seat 0 active.
func teamAttackGame(t *testing.T) *game.Game {
	t.Helper()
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
	return g
}

func attackLabels(g *game.Game, seat int) (attacks []string, pass bool) {
	for _, m := range legal.EnumerateFor(g, g.Seats[seat].ID) {
		switch m.Type {
		case legal.TypeDeclareAttacker:
			attacks = append(attacks, m.Label)
		case legal.TypePassPriority:
			pass = true
		}
	}
	return attacks, pass
}

// #9339: the page sends the whole attack as one declare_attackers. The
// teammate is still offered theirs after the first player's pass, and the
// same with the turn order reversed.
func TestTeammateIsOfferedAttacksAfterABulkDeclaration(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		g := teamAttackGame(t)
		if reversed {
			g.WithWriteLock(g.ReverseTurnOrderForEffect)
		}
		mine := battlefieldCard(g, g.Seats[0], game.Card{Name: "Mine", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
		battlefieldCard(g, g.Seats[0], game.Card{Name: "Mine too", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
		mate := battlefieldCard(g, g.Seats[1], game.Card{Name: "Mate's", TypeLine: "Creature — Test", Power: 3, Toughness: 3})
		advanceTo(t, g, game.StepDeclareAttackers)
		if _, err := g.DeclareAttackers([]game.AttackDeclaration{{Attacker: mine, Target: g.Seats[2].ID}}); err != nil {
			t.Fatal(err)
		}
		if got, pass := attackLabels(g, 0); len(got) != 2 || !pass {
			t.Errorf("reversed %v: the first player is offered %v, pass %v; want their other creature and a pass", reversed, got, pass)
		}
		if got, _ := attackLabels(g, 1); len(got) != 0 {
			t.Errorf("reversed %v: the teammate is offered %v before the first player passes", reversed, got)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		if got, pass := attackLabels(g, 1); g.Turn.PriorityHolder != 1 || len(got) != 2 || !pass {
			t.Errorf("reversed %v: seat %d holds priority and the teammate is offered %v, pass %v; want two attacks and a pass", reversed, g.Turn.PriorityHolder, got, pass)
		}
		if got, _ := attackLabels(g, 0); len(got) != 0 {
			t.Errorf("reversed %v: the first player is offered %v after passing", reversed, got)
		}
		if _, err := g.DeclareAttackers([]game.AttackDeclaration{{Attacker: mate, Target: g.Seats[3].ID}}); err != nil {
			t.Fatal(err)
		}
		for seat := range g.Seats {
			if got, _ := attackLabels(g, seat); len(got) != 0 {
				t.Errorf("reversed %v: seat %d is offered %v after the team attacked", reversed, seat, got)
			}
		}
	}
}

// CR 508.1d: the teammate's pass is withheld while they owe an attack of
// their own, and the attack that answers it is marked.
func TestTeammateOwesTheirOwnRequiredAttack(t *testing.T) {
	g := teamAttackGame(t)
	mine := battlefieldCard(g, g.Seats[0], game.Card{Name: "Mine", TypeLine: "Creature — Test", Power: 2, Toughness: 2})
	mate := battlefieldCard(g, g.Seats[1], game.Card{Name: "Mate's", TypeLine: "Creature — Test", Power: 3, Toughness: 3})
	if err := g.SetGoaded(mate, g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareAttackers)
	if _, err := g.DeclareAttackers([]game.AttackDeclaration{{Attacker: mine, Target: g.Seats[2].ID}}); err != nil {
		t.Fatal(err)
	}
	if _, pass := attackLabels(g, 0); !pass {
		t.Error("the first player's pass is withheld for their teammate's goaded creature")
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if got, pass := attackLabels(g, 1); pass || len(got) != 1 {
		t.Errorf("the teammate is offered %v, pass %v; want the one attack goad allows and no pass", got, pass)
	}
	if err := g.PassPriority(); err == nil {
		t.Error("the engine accepted the pass the list withholds")
	}
}
