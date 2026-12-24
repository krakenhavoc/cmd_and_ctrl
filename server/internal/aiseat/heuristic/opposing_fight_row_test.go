package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opposing_fight_row_test.go is Config.FightRowsReadOutcome (#7694,
// #3615 bot41): an activated fight at an opponent's creature is priced by
// what the fight does.

// worldspineBoard is bot41's seed 7890005, round 14, cut down: the bot's
// Wayta and Wakening Sun's Avatar 7/7 against an opponent's 16/14
// Worldspine Wurm. The fight kills nothing, and the Avatar dies.
func worldspineBoard(t *testing.T, victimPower, victimToughness int) (heuristicIn func(*heuristic.Policy) string, offIn func() string) {
	t.Helper()
	w, _, cards := waytaBoard()
	avatar := creature(cardID(3), 0, "Wakening Sun's Avatar", 7, 7)
	wurm := creature(cardID(4), 1, "Worldspine Wurm", victimPower, victimToughness)
	cards = append(cards, avatar, wurm)
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(14, 0, "precombat_main")),
		passMove(0),
		waytaFight(t, w.InstanceID, avatar.InstanceID, avatar.Name, wurm.InstanceID, wurm.Name),
	)
	on := func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
	off := func() string {
		return chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.FightRowsReadOutcome = false }), in))
	}
	return on, off
}

// A fight into a 16/14 kills nothing and loses the 7/7, so the bot passes.
// Off, the Wurm is priced as removed and the bot fights, as develop
// ff31426c5 did at +23.09.
func TestWaytaDoesNotFightACreatureItCannotKill(t *testing.T) {
	on, off := worldspineBoard(t, 16, 14)
	if got := on(heuristic.New()); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := off(); got == "Pass priority" {
		t.Errorf("with FightRowsReadOutcome off the heuristic passed too; the test shows nothing")
	}
}

// A fight the Avatar wins (it kills a 5/5 and survives) is still taken.
func TestWaytaStillFightsACreatureItKills(t *testing.T) {
	on, _ := worldspineBoard(t, 5, 5)
	if got := on(heuristic.New()); got == "Pass priority" {
		t.Errorf("the heuristic passed on a fight that kills a 5/5 and keeps the 7/7")
	}
}

// A fighter whose own death pays (Dinosaur Egg's discover) keeps the old
// price: the switch has no opinion there.
func TestFightRowsReadOutcomeLeavesADiesFighter(t *testing.T) {
	w, _, cards := waytaBoard()
	egg := creature(cardID(3), 0, "Dinosaur Egg", 2, 5)
	egg.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature dies, you may discover X, where X is its toughness.", Dies: true}}
	spawn := creature(cardID(4), 1, "Demolisher Spawn", 7, 7)
	cards = append(cards, egg, spawn)
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(7, 0, "precombat_main")),
		passMove(0),
		waytaFight(t, w.InstanceID, egg.InstanceID, egg.Name, spawn.InstanceID, spawn.Name),
	)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.FightRowsReadOutcome = false }), in))
	if on != off {
		t.Errorf("the switch moved a dies fighter's pick: %q on, %q off", on, off)
	}
}
