package aiseat_test

import (
	"context"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// TestASecondTeammateHoldsItsPassForBlockers is
// TestActiveBotHoldsPassForBlockers for a Two-Headed Giant team's second
// player, who is an active player too (CR 805.4a): in the same
// restore-point shape it holds its pass while a defender still declares,
// and passes once they are done.
func TestASecondTeammateHoldsItsPassForBlockers(t *testing.T) {
	g := game.NewGame()
	for range 4 {
		if _, err := g.AddPlayer("Bot", monoRedDeck(uuid.Nil)); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(9, 9))); err != nil {
		t.Fatal(err)
	}
	room := ws.NewRoom(g, testLogger(), "")
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	bot, def := g.Seats[1], g.Seats[2]
	atk := limitPush(g, g.Seats[0], "Attacker", "Creature — Bear", "", 2, 2)
	limitPush(g, def, "Blocker", "Creature — Bear", "", 2, 2)
	for g.Turn.Step != game.StepDeclareAttackers {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.DeclareAttacker(atk, def.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	if g.Turn.Step != game.StepDeclareBlockers || g.Turn.ActiveSeat != 0 {
		t.Fatalf("at %s of seat %d", g.Turn.Step, g.Turn.ActiveSeat)
	}
	activeHoldsPriorityWhileDefenderDeclares(t, g)
	g.WithWriteLock(func() { g.Turn.PriorityHolder = bot.Seat })
	holds := func() bool {
		s := g.Snapshot()
		return s.Turn.Step == game.StepDeclareBlockers && s.Turn.PriorityHolder == bot.Seat
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	grace := 3 * time.Second
	startBot(t, ctx, room, bot.ID, &scripted{}, aiseat.Config{BlockGrace: grace}, nil, testLogger())
	time.Sleep(300 * time.Millisecond)
	if !holds() {
		t.Fatal("the second teammate passed while a defender was still declaring blockers")
	}
	if _, _, err := room.Apply(def.ID, func() error { return g.FinishBlocks(def.ID) }); err != nil {
		t.Fatal(err)
	}
	finished := time.Now()
	waitFor(t, "the bot to pass", func() bool { return !holds() })
	if el := time.Since(finished); el > grace/2 {
		t.Errorf("the pass took %v after finish_blocks", el)
	}
}
