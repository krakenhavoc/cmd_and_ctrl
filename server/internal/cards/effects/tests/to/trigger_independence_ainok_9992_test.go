package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ainok_9992_test.go — #9992 section 2: Ainok Strike
// Leader's "for each opponent, create a 1/1 red Goblin creature token
// that's tapped and attacking that player" was a closure, so beside
// another attack trigger it asked "can't yet compare Ainok Strike
// Leader's trigger" (148203 T6, 248704 T7, 248707 T12). It declares a
// token step attacking each opponent now. How many Goblins it makes reads
// who the opponents are, so an item that could take one out of the game
// still makes the order show.

func TestAinokStrikeLeaderDeclaresItsGoblins9992(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Ainok Strike Leader")) {
		if r.Key != "Ainok Strike Leader — a tapped and attacking Goblin for each opponent" {
			continue
		}
		if len(r.Footprint) != 1 || r.Footprint[0].Kind != game.FootprintCreateToken || !r.Footprint[0].TokenAttackingEachOpponent || !r.Footprint[0].TokenTapped {
			t.Fatalf("footprint %+v, want one tapped token step attacking each opponent", r.Footprint)
		}
		return
	}
	t.Fatal("no Goblin row")
}

// ainokAttackTrig178 attacks the next player with my Ainok Strike Leader
// beside Attack Drainer's "each opponent loses 1 life", with each opponent
// at life, and returns the game and the first order prompt.
func ainokAttackTrig178(t *testing.T, life int) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	registerProbesTrig178(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		if p.ID != me.ID {
			p.Life = life
		}
	}
	opp := effectstest.M3cb1Opponent(g)
	ainok := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Ainok Strike Leader", TypeLine: "Creature — Dog Warrior",
		OracleID: effectstest.OracleByName("Ainok Strike Leader"), ManaCost: "{1}{W}", Power: 2, Toughness: 2})
	effectstest.PushCatalogPermanent(g, me.ID, "Attack Drainer", "Enchantment", attackDrainTrig178, false)
	effectstest.DeclareAttack(t, g, opp.ID, ainok)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

// On develop this asked "can't yet compare Ainok Strike Leader's trigger".
func TestAinokStrikeLeaderBesideADrainDoesNotAsk9992(t *testing.T) {
	g, me, ch := ainokAttackTrig178(t, 20)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	goblins := effectstest.B30TokensNamed(g, me.ID, "Goblin")
	if want := len(g.Seats) - 1; goblins != want {
		t.Errorf("%d Goblins, want %d: one for each opponent", goblins, want)
	}
	attacking := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Goblin" && c.Tapped && c.AttackingTarget != [16]byte{} {
			attacking++
		}
	}
	if attacking != goblins {
		t.Errorf("%d of %d Goblins are tapped and attacking", attacking, goblins)
	}
}

// At 1 life the drain takes every opponent out first if it goes first,
// and then Ainok makes no Goblin: the batch asks.
func TestAinokStrikeLeaderBesideALethalDrainStillAsks9992(t *testing.T) {
	_, _, ch := ainokAttackTrig178(t, 1)
	if ch == nil {
		t.Fatal("Ainok beside a drain that can take its opponents out did not ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want a reason read off the footprint", ch.TriggerOrderWhy)
	}
}
