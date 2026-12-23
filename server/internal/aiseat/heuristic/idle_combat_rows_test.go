package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_combat_rows_test.go is Config.IdleCombatRows (#7573, #3615
// data56).

const (
	souleaterRow  = "{R/P}: This creature gets +1/+0 until end of turn."
	snapperRow    = "{U}: This creature gains islandwalk until end of turn."
	tidalFlatsRow = "{U}{U}: For each attacking creature without flying, its controller may pay {1}. If that player doesn't, creatures you control blocking that creature gain first strike until end of turn."
)

func idleOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.IdleCombatRows = false })
}

// souleaterIn is data56's seed 7710005, turn 4 (ta11c-08-wr), cut
// down: Immolating Souleater, which attacked, and mana to pump it.
func souleaterIn(t *testing.T, step string, active int, extra ...protocol.CardView) (legal.Move, protocol.GameView) {
	t.Helper()
	s := creature(cardID(1), 0, "Immolating Souleater", 1, 1)
	s.Tapped = true
	s.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: souleaterRow, ManaCost: "{R/P}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, Pump: &protocol.PumpView{Power: 1}}}}
	cards := append([]protocol.CardView{s}, manaLands(2, 0, 100)...)
	cards = append(cards, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(4, active, step))
	v.Turn.PriorityHolder = 0
	return activateMove(t, 0, s.InstanceID, "Immolating Souleater: "+souleaterRow, nil), v
}

// After its own combat the +1/+0 deals no damage: it passes. Off, it
// spends the mana on it (and in the game, then 2 life a time).
func TestSouleaterPumpAfterCombatWaits(t *testing.T) {
	m, v := souleaterIn(t, "postcombat_main", 0)
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, idleOff(), in)); got == "Pass priority" {
		t.Errorf("with IdleCombatRows off the heuristic passed too; the test shows nothing: %s", decide(t, idleOff(), in).Reason)
	}
}

// In an opponent's end step the turn's combat is over as well.
func TestSouleaterPumpInAnOpponentsEndStepWaits(t *testing.T) {
	m, v := souleaterIn(t, "end", 1)
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
}

// Before combat the pump can still be an attack: the rule has no opinion.
func TestSouleaterPumpBeforeCombatIsNotHeldByTheRule(t *testing.T) {
	m, v := souleaterIn(t, "precombat_main", 0)
	in := input(0, v, passMove(0), m)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, idleOff(), in))
	if on != off {
		t.Errorf("before combat the switch moved the pick: %q on, %q off", on, off)
	}
}

// Shore Snapper's islandwalk (S82OldB510ThisGainsRow's purpose) after
// combat: seed 7710100, turn 6, nine activations in its postcombat main.
func TestShoreSnapperIslandwalkAfterCombatWaits(t *testing.T) {
	s := creature(cardID(1), 0, "Shore Snapper", 2, 2)
	s.Tapped = true
	s.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: snapperRow, ManaCost: "{U}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"combat_grant"}, Pump: &protocol.PumpView{Keywords: []string{"islandwalk"}}}}}
	lands := manaLands(2, 0, 100)
	for i := range lands {
		lands[i].ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(append([]protocol.CardView{s}, lands...)...), withTurn(6, 0, "postcombat_main"))
	in := input(0, v, passMove(0), activateMove(t, 0, s.InstanceID, "Shore Snapper: "+snapperRow, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, idleOff(), in)); got == "Pass priority" {
		t.Errorf("with IdleCombatRows off the heuristic passed too; the test shows nothing: %s", decide(t, idleOff(), in).Reason)
	}
}

// tidalFlatsIn is seed 7710000's turn 12 (ta11c-06-ur): Tidal Flats in
// the bot's own precombat main.
func tidalFlatsIn(t *testing.T, step string, active int, extra ...protocol.CardView) (legal.Move, protocol.GameView) {
	t.Helper()
	f := protocol.CardView{InstanceID: cardID(1), Name: "Tidal Flats", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{U}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: tidalFlatsRow, ManaCost: "{U}{U}",
			Purpose: &protocol.PurposeView{Answers: &[]string{"combat_grant"}, NeedsAttackers: true}}}}
	lands := manaLands(2, 0, 100)
	for i := range lands {
		lands[i].ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	}
	cards := append(append([]protocol.CardView{f}, lands...), extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(12, active, step))
	v.Turn.PriorityHolder = 0
	return activateMove(t, 0, f.InstanceID, "Tidal Flats: "+tidalFlatsRow, nil), v
}

// With no creature attacking the Flats ask nothing: it passes. Off, it
// spends {U}{U} on it.
func TestTidalFlatsWithNoAttackerWaits(t *testing.T) {
	m, v := tidalFlatsIn(t, "precombat_main", 0)
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, idleOff(), in)); got == "Pass priority" {
		t.Errorf("with IdleCombatRows off the heuristic passed too; the test shows nothing: %s", decide(t, idleOff(), in).Reason)
	}
}

// With an opponent's creature attacking, the rule has no opinion.
func TestTidalFlatsUnderAnAttackIsNotHeldByTheRule(t *testing.T) {
	m, v := tidalFlatsIn(t, "declare_blockers", 1, creature(cardID(5), 1, "Grizzly Bears", 2, 2, attacking(0)))
	in := input(0, v, passMove(0), m)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, idleOff(), in))
	if on != off {
		t.Errorf("under an attack the switch moved the pick: %q on, %q off", on, off)
	}
}
