package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_after_kill_tokens_test.go — #7738: the swing after a sweep meets
// the creature tokens the sweep's deaths make.

func sweepIgnoresTokens() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SweepAfterKillTokens = false
	return heuristic.NewWithConfig(cfg)
}

func artifactSweep(id string) protocol.CardView {
	c := spell(id, 0, "Vandalblast", "{4}{R}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "artifacts", How: "destroy", OpponentsOnly: true}}
	return c
}

func artifactCreature(id string, controller int, name string, p, t int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, name, p, t, opts...)
	c.TypeLine = "Artifact Creature — Construct"
	return c
}

// sweptTable: sweep in hand, three 3/3s into a seat at 5 whose one creature is victim,
// and a seat at 30 with a board of artifacts that makes the sweep the
// scorer's pick.
func sweptTable(victim, sweep protocol.CardView) protocol.GameView {
	board := append(mountains(5, 40),
		creature(cardID(20), 0, "Raging Goblin", 3, 3),
		creature(cardID(21), 0, "Hill Giant", 3, 3),
		creature(cardID(22), 0, "Gray Ogre", 3, 3),
		victim,
		artifactCreature(cardID(60), 2, "Blightsteel Colossus", 11, 11),
		artifactCreature(cardID(61), 2, "Myr Battlesphere", 4, 7),
		artifactCreature(cardID(62), 2, "Steel Hellkite", 5, 5, keywords("flying")),
		artifact(cardID(63), 2, "Sol Ring"),
		artifact(cardID(64), 2, "Mana Vault"))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sweep)), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	return v
}

// C 1020, second seating, in small: the swing kills the seat at 5 past
// its Hangarback Walker, and a sweep that destroys the Walker leaves four
// flying Thopters to block it. The bot attacks first.
func TestSweepWaitsForTheWalkersThopters(t *testing.T) {
	walker := selfDiesTokens(artifactCreature(cardID(30), 1, "Hangarback Walker", 4, 4, withCounters("+1/+1", 4)),
		"source_plus_one_counters", 0, 1, 1)
	walker.AbilityRows[len(walker.AbilityRows)-1].Purpose.CreatureTokenKeywords = "flying"
	v := sweptTable(walker, artifactSweep(cardID(1)))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Vandalblast")}
	if i, why := decideOn(t, sweepIgnoresTokens(), v, moves...); i != 1 {
		t.Fatalf("with the switch off the bot chose %q (%s), want the sweep (the case this guards)", moves[i].Label, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 0 || !strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the swing first", moves[i].Label, why)
	}
}

// A sweep whose victim leaves no blockers is cast as before.
func TestSweepWithoutDeathTokensIsCastNow(t *testing.T) {
	v := sweptTable(artifactCreature(cardID(30), 1, "Solemn Simulacrum", 4, 4), artifactSweep(cardID(1)))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Vandalblast")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the sweep now", moves[i].Label, why)
	}
}

// An exile sweep makes no deaths, so the Walker's Thopters never come.
func TestExileSweepCountsNoDeathTokens(t *testing.T) {
	walker := selfDiesTokens(artifactCreature(cardID(30), 1, "Hangarback Walker", 4, 4, withCounters("+1/+1", 4)),
		"source_plus_one_counters", 0, 1, 1)
	sweep := artifactSweep(cardID(1))
	sweep.Purpose.Sweep.How = "exile"
	v := sweptTable(walker, sweep)
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Vandalblast")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || strings.Contains(why, "second main phase") {
		t.Fatalf("chose %q (%s), want the exile sweep now", moves[i].Label, why)
	}
}
