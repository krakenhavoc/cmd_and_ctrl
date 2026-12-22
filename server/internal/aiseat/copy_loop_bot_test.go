package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_loop_bot_test.go — #7256, through the real card, the real wire and
// the real runner. A bot's Venser, Fervent Forger that copies an opponent's
// Venser gets a Venser whose own trigger asks again, for ever: the legend
// rule leaves one token, and the loop breaker never counts it, because each
// time round is a new source with two answered prompts in it.

const botVenserFerventOracle = "9b1ae6d8-0cf3-4a67-9241-37f4bc5ddbdd"

// venserMirror casts a Venser for the active seat with an opponent's
// Venser and Colossus on the battlefield, steps both bots until the stack
// is empty or maxSteps rounds pass, and returns the game and the rounds.
func venserMirror(t *testing.T, pol func() aiseat.Policy, maxSteps int) (*game.Game, *game.Player, int) {
	t.Helper()
	room := newRoom(t, 2, 7256)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
		p.Hand.Cards = nil
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := otherSeat(g, me)
	venser := func(p *game.Player) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: "Venser, Fervent Forger", OracleID: botVenserFerventOracle,
			TypeLine: "Legendary Creature — Human Sorcerer", Power: 5, Toughness: 3, Owner: p.ID, Controller: p.ID}
		c.AddKnowersAll(seatIDs(g))
		return c
	}
	g.Battlefield.PushTop(venser(opp))
	putCreature(g, opp, "Colossus", 4, 4)
	mine := venser(me)
	me.Hand.PushTop(mine)
	if err := g.CastSpell(me.ID, mine.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	var runners []*aiseat.Runner
	for _, p := range g.Seats {
		runners = append(runners, aiseat.NewSteppedRunner(room, p.ID, pol(), aiseat.Config{MaxActionsPerWake: 1}, testLogger()))
	}
	for n := 1; n <= maxSteps; n++ {
		for _, r := range runners {
			r.Step(context.Background())
		}
		if len(g.StackMeta) == 0 && len(g.PendingChoices) == 0 && len(g.PendingTriggers) == 0 {
			return g, me, n
		}
	}
	return g, me, maxSteps
}

func TestTheBotDoesNotCopyVenserForever(t *testing.T) {
	const limit = 60
	g, me, n := venserMirror(t, func() aiseat.Policy { return heuristic.New() }, limit)
	if n == limit {
		t.Fatalf("after %d rounds the stack still holds %d items: the bot is copying Venser in a loop", n, len(g.StackMeta))
	}
	copies := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Colossus" && c.Controller == me.ID {
			copies++
		}
	}
	if copies != 2 {
		t.Errorf("the bot controls %d Colossus tokens, want the two copies it keeps", copies)
	}

	cfg := heuristic.DefaultConfig()
	cfg.PriceOpposingCopyPicks = false
	if _, _, n := venserMirror(t, func() aiseat.Policy { return heuristic.NewWithConfig(cfg) }, limit); n != limit {
		t.Errorf("without PriceOpposingCopyPicks the stack emptied after %d rounds: the test shows nothing", n)
	}
}

// TestAModalTriggersTargetPromptNamesItsMode pins the wire field the price
// reads: the clause alone does not say what happens to the pick.
func TestAModalTriggersTargetPromptNamesItsMode(t *testing.T) {
	g := newSettledTable(t, 7256)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	putCreature(g, otherSeat(g, me), "Colossus", 4, 4)
	me.Hand.Cards = nil
	c := game.Card{InstanceID: uuid.New(), Name: "Venser, Fervent Forger", OracleID: botVenserFerventOracle,
		TypeLine: "Legendary Creature — Human Sorcerer", Power: 5, Toughness: 3, Owner: me.ID, Controller: me.ID}
	c.AddKnowersAll(seatIDs(g))
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for range g.Seats {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	for _, pc := range g.PendingChoices {
		if pc.Kind == game.PendingChoiceModePick {
			if err := g.ResolveModePick(pc.ID, me.ID, []int{1}); err != nil {
				t.Fatalf("mode: %v", err)
			}
			break
		}
	}
	for _, pc := range protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices {
		if pc.Kind != "pick_target" {
			continue
		}
		if !strings.HasPrefix(pc.TargetModeLabel, "Create two tokens that are copies of target permanent") {
			t.Errorf("target_mode_label = %q, want the chosen bullet", pc.TargetModeLabel)
		}
		return
	}
	t.Fatal("no pick_target prompt")
}
