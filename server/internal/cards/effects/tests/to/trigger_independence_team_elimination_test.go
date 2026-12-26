package teststo

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_team_elimination_test.go: at a Two-Headed Giant
// table the team's life is one total (CR 810.9a), and the loss dealt to
// each member is applied to it (CR 810.9), so the trigger-order check
// adds a team's members' losses up before it decides whether the batch
// could take a player out partway through.

// newTwoHeadedGiantCatalogGame is NewCatalogGame's four seats as a
// Two-Headed Giant table: seats 0 and 1 against seats 2 and 3.
func newTwoHeadedGiantCatalogGame(t *testing.T) *game.Game {
	t.Helper()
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
	return g
}

// teamWipe sets the board: the active player's Massacre Wurm and Blood
// Artist, and one Bear for each player of the other team. It sets that
// team's life to life, walks to the main phase and casts Wrath of God,
// aiming every Blood Artist drain at the first opponent.
func teamWipe(t *testing.T, life int) (*game.Game, *game.PendingChoice, []*game.Player) {
	t.Helper()
	g := newTwoHeadedGiantCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var opps []*game.Player
	for _, p := range g.Seats {
		if g.IsOpponent(me.ID, p.ID) {
			opps = append(opps, p)
		}
	}
	if len(opps) != 2 {
		t.Fatalf("setup: %d opponents, want 2", len(opps))
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Massacre Wurm", "Creature — Phyrexian Wurm", massacreWurmOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle8295, false)
	effectstest.PushVanillaCreature(g, opps[0].ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opps[1].ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	// One member's write; the next sync gives the team that total.
	opps[0].Life = life
	return g, wipe8295(t, g, opps[0]), opps
}

// The wipe drains the first opponent for 2 (Massacre Wurm) and 4 (Blood
// Artist, one per creature that died), and the second for 2: 8 off the
// team's total. At 7, neither player's own share reaches 0, but the
// team's does, so the team can leave partway through and the batch asks.
// It did not: each player's share was read against the team's total
// alone.
func TestATeamWipeAsksWhenTheTeamsSharesAddUpToItsLife(t *testing.T) {
	_, ch, _ := teamWipe(t, 7)
	if ch == nil {
		t.Fatal("a team at 7 loses 8 across its two players: the batch must ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "could leave the game partway through") {
		t.Errorf("the prompt says %q, want the elimination sentence", ch.TriggerOrderWhy)
	}
}

// At 9 the team survives the whole batch, so nothing can leave and every
// item only moves life: no prompt, as at a free-for-all table.
func TestATeamWipeDoesNotAskWhenTheTeamSurvives(t *testing.T) {
	g, ch, opps := teamWipe(t, 9)
	if ch != nil {
		t.Fatalf("a team at 9 loses 8: the wipe asked %q", ch.TriggerOrderWhy)
	}
	if opps[0].Life != 1 || opps[1].Life != 1 {
		t.Errorf("the team is at %d and %d, want 1", opps[0].Life, opps[1].Life)
	}
	_ = g
}
