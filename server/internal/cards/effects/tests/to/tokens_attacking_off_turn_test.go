package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tokens_attacking_off_turn_test.go — CR 506.3b: a creature put onto the
// battlefield attacking under a player who isn't the attacking player enters,
// but is never an attacking creature. Andúril on an opponent's legendary
// creature makes two tapped Spirits that aren't attacking (its ruling).

const (
	offTurnAnduril = "e6521404-8474-4727-b2d0-537d15d8a63f"
	offTurnRosette = "4a3a25ae-61f5-4bcd-ae3d-4b31feaa83d8"
)

func offTurnAttack(t *testing.T, name, oracle string) (tokens []game.Card) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	legend := effectstest.B12Creature(g, opp.ID, "Legend", "Legendary Creature — Human", 2, 2)
	eq := effectstest.SeedEquipment(g, me.ID, name, oracle)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(eq, game.TargetRef{Kind: game.TargetCard, ID: legend}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
	for i := 0; g.Turn.ActiveSeat != 1 || g.Turn.Step != game.StepDeclareAttackers; i++ {
		if i > 60 {
			t.Fatal("never reached the opponent's declare attackers step")
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if err := g.DeclareAttacker(legend, third.ID); err != nil {
		t.Fatalf("attack: %v", err)
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("lock in the attack: %v", err)
	}
	for i := 0; i < 6 && !effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("asked %q, but the tokens can't attack", g.PendingChoices[0].Reason)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			tokens = append(tokens, c)
		}
	}
	for _, c := range tokens {
		if c.AttackingTarget != uuid.Nil {
			t.Errorf("a %s token is attacking on another player's turn", c.Name)
		}
	}
	return tokens
}

func TestAndurilOnAnOpponentsLegendMakesSpiritsThatAreNotAttacking(t *testing.T) {
	tokens := offTurnAttack(t, "Andúril, Flame of the West", offTurnAnduril)
	if len(tokens) != 2 {
		t.Fatalf("%d Spirits, want 2", len(tokens))
	}
	for _, c := range tokens {
		if !c.Tapped {
			t.Error("a Spirit entered untapped")
		}
	}
}

func TestInquisitorialRosetteOnAnOpponentsCreatureMakesATokenThatIsNotAttacking(t *testing.T) {
	tokens := offTurnAttack(t, "Inquisitorial Rosette", offTurnRosette)
	if len(tokens) != 1 {
		t.Fatalf("%d Astartes Warriors, want 1", len(tokens))
	}
}
