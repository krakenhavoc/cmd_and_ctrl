package testsbr

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// chandra_torch_team_10276_test.go — #10276: Chandra, Torch of Defiance's
// "deals 2 damage to each opponent" reads CR 102.3's opponent. At a
// Two-Headed Giant table (data181, seed 18150000) it dealt 2 to the
// controller's teammate as well.

// TestChandraTorchDeclineSparesTheTeammateAt2HG: the decline deals 2 to
// each player of the other team and none to the teammate.
func TestChandraTorchDeclineSparesTheTeammateAt2HG(t *testing.T) {
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	chandra := effectstest.PushCatalogPermanent(g, me.ID, "Chandra, Torch of Defiance", "Legendary Planeswalker — Chandra", chandraTorchOracle, false)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(chandra, game.CounterLoyalty, 4) })
	spell := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: spell, Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", Owner: me.ID, Controller: me.ID})

	var mate *game.Player
	var opps []*game.Player
	for _, p := range g.Seats {
		switch {
		case p.ID == me.ID:
		case p.Team == me.Team:
			mate = p
		default:
			opps = append(opps, p)
		}
	}
	if mate == nil || len(opps) != 2 {
		t.Fatalf("want a teammate and two opponents, got %v and %d", mate, len(opps))
	}
	myLife, mateLife := me.Life, mate.Life
	oppLife := []int{opps[0].Life, opps[1].Life}
	effectstest.B16Activate(t, g, me.ID, chandra, 0, game.ActivateAbilityParams{})
	effectstest.AnswerMayCastPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife || mate.Life != mateLife {
		t.Errorf("Chandra's own team lost life: controller %d → %d, teammate %d → %d; the teammate is not an opponent (CR 102.3)",
			myLife, me.Life, mateLife, mate.Life)
	}
	for i, o := range opps {
		if o.Life >= oppLife[i] {
			t.Errorf("opponent %s took no damage: life %d → %d", o.Name, oppLife[i], o.Life)
		}
	}
}
