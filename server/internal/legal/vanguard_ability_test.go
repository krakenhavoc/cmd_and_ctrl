package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// vanguard_ability_test.go — ADR 0232 §7: a seat's vanguard is an
// ability source in the command zone (CR 902.7). It lives outside the
// card index (in the emblem container), so the enumerator walks it on its
// own, and the move it offers is one the dispatcher accepts. Another
// seat's vanguard is never a move.
func TestVanguardActivatedAbilityIsEnumeratedForItsOwnerOnly(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(active)
	v := zoneAbilityCard("Test Avatar", "{1}", game.ZoneCommand)
	v.TypeLine = "Vanguard"
	v.Power, v.Toughness = 0, 0
	g.GiveVanguardForTest(active.ID, v)
	var id = func() (c game.Card) {
		g.WithWriteLock(func() { c, _ = g.VanguardOf(active.ID) })
		return c
	}().InstanceID
	advanceTo(t, g, game.StepPrecombatMain)

	if acts := activationsOf(legal.EnumerateFor(g, active.ID), id); len(acts) != 0 {
		t.Fatalf("a seat with no mana: want no vanguard move, got %v", labels(acts))
	}
	battlefieldCard(g, active, basic("Swamp", "Swamp"))
	moves := legal.EnumerateFor(g, active.ID)
	if acts := activationsOf(moves, id); len(acts) != 1 {
		t.Fatalf("want exactly one vanguard move, got %v", labels(acts))
	}
	if acts := activationsOf(legal.EnumerateFor(g, other.ID), id); len(acts) != 0 {
		t.Fatalf("another seat was offered the vanguard's ability: %v", labels(acts))
	}
	dispatchAll(t, g, active.ID, moves)
}

// S7-21: a seat's Rank card is walked the same way.
func TestRankActivatedAbilityIsEnumeratedForItsOwnerOnly(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(active)
	r := zoneAbilityCard("Test Officer (Rank)", "{1}", game.ZoneCommand)
	r.TypeLine = "Rank"
	r.Power, r.Toughness = 0, 0
	g.GiveRankForTest(active.ID, r)
	var id = func() (c game.Card) {
		g.WithWriteLock(func() { c, _ = g.RankOf(active.ID) })
		return c
	}().InstanceID
	advanceTo(t, g, game.StepPrecombatMain)

	if acts := activationsOf(legal.EnumerateFor(g, active.ID), id); len(acts) != 0 {
		t.Fatalf("a seat with no mana: want no rank move, got %v", labels(acts))
	}
	battlefieldCard(g, active, basic("Swamp", "Swamp"))
	moves := legal.EnumerateFor(g, active.ID)
	if acts := activationsOf(moves, id); len(acts) != 1 {
		t.Fatalf("want exactly one rank move, got %v", labels(acts))
	}
	if acts := activationsOf(legal.EnumerateFor(g, other.ID), id); len(acts) != 0 {
		t.Fatalf("another seat was offered the rank's ability: %v", labels(acts))
	}
	dispatchAll(t, g, active.ID, moves)
}
