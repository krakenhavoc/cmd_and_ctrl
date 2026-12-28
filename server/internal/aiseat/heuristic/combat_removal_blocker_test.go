package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_removal_blocker_test.go is #9469's
// Config.CombatRemovalSparesTheirBlocker, on the shape of seed 13570402's
// turn 7: seat 3's Pyrogoyf, chump-blocked by seat 1's Beast Whisperer.

// labyrinthAt offers a pass and seat 0's Labyrinth of Skophos at target, in
// seat active's declare-blockers step.
func labyrinthAt(t *testing.T, cfg heuristic.Config, active int, seats []protocol.PlayerView, target string, board ...protocol.CardView) (value float64, used bool) {
	t.Helper()
	lab := land(cardID(1), 0)
	lab.Name, lab.TypeLine = "Labyrinth of Skophos", "Land"
	lab.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: labyrinthLabel, TapCost: true, ManaCost: "{4}",
		Purpose: &protocol.PurposeView{RemovesAttacker: true}}}
	bf := []protocol.CardView{lab}
	for i := 0; i < 4; i++ {
		bf = append(bf, land(cardID(20+i), 0))
	}
	v := newView(seats, withBattlefield(append(bf, board...)...), withTurn(7, active, "declare_blockers"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), activateMove(t, 0, lab.InstanceID, "Labyrinth of Skophos: "+labyrinthLabel, nil, cardTarget(target)))
	p := heuristic.NewWithConfig(cfg)
	return moveValue(t, p, in, 1), decide(t, p, in).Index == 1
}

func labyrinthConfigs() (on, off heuristic.Config) {
	on = heuristic.DefaultConfig()
	off = on
	off.CombatRemovalSparesTheirBlocker = false
	return on, off
}

func brawlSeats(opts ...seatOpt) []protocol.PlayerView {
	return []protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, opts...), newSeat(2), newSeat(3)}
}

func TestLabyrinthSparesAnotherFightsBlocker(t *testing.T) {
	on, off := labyrinthConfigs()
	goyf := func(opts ...cardOpt) protocol.CardView {
		return creature(cardID(2), 3, "Pyrogoyf", 6, 7, append(opts, tapped(), attacking(1))...)
	}
	whisperer := creature(cardID(3), 1, "Beast Whisperer", 2, 3, blocking(cardID(2)))
	wall := creature(cardID(3), 1, "Wall", 2, 9, blocking(cardID(2)))
	other := creature(cardID(4), 1, "Ox", 2, 6, blocking(cardID(2)))
	for _, tc := range []struct {
		name  string
		seats []protocol.PlayerView
		board []protocol.CardView
	}{
		{"the chump blocker", brawlSeats(withLife(29)), []protocol.CardView{goyf(), whisperer}},
		{"a blocker that lives", brawlSeats(withLife(29)), []protocol.CardView{goyf(), wall}},
		{"a chump of a trampler, saved for 3 damage", brawlSeats(withLife(29)), []protocol.CardView{goyf(keywords("trample")), whisperer}},
		{"a trampler whose other blocker takes it all", brawlSeats(withLife(29)), []protocol.CardView{goyf(keywords("trample")), wall, other}},
		{"a chump of an attacker that would kill", brawlSeats(withLife(4)), []protocol.CardView{goyf(), whisperer}},
	} {
		if v, used := labyrinthAt(t, on, 3, tc.seats, cardID(3), tc.board...); used || v > 0 {
			t.Errorf("%s: worth %.2f, used %v; want declined", tc.name, v, used)
		}
	}
	// Off, a blocker that lives is removal's price.
	if v, used := labyrinthAt(t, off, 3, brawlSeats(withLife(29)), cardID(3), goyf(), wall); !used {
		t.Errorf("with the switch off the blocker is worth %.2f and not taken; this board no longer shows the problem", v)
	}
	// Six trample damage at a player on 6 gets through and kills.
	if v, used := labyrinthAt(t, on, 3, brawlSeats(withLife(6)), cardID(3), goyf(keywords("trample")), wall); !used {
		t.Errorf("letting a lethal trampler through is worth %.2f, not taken", v)
	}
	// And at 29 it is worth its damage, less than the removal price.
	a, _ := labyrinthAt(t, on, 3, brawlSeats(withLife(29)), cardID(3), goyf(keywords("trample")), wall)
	b, _ := labyrinthAt(t, off, 3, brawlSeats(withLife(29)), cardID(3), goyf(keywords("trample")), wall)
	if a <= 0 || a >= b {
		t.Errorf("six trample damage at 29 life is worth %.2f, removal %.2f; want something less", a, b)
	}
}

// An attacker at the bot, a blocker in front of the bot's attacker or its
// teammate's, and the bot's own blocker keep their price.
func TestLabyrinthKeepsTheBotsOwnFights(t *testing.T) {
	on, off := labyrinthConfigs()
	blocker := creature(cardID(3), 2, "Giant", 4, 6, blocking(cardID(2)))
	mine := creature(cardID(2), 0, "Bear", 4, 4, tapped(), attacking(2))
	mates := creature(cardID(2), 1, "Ox", 4, 4, tapped(), attacking(2))
	for _, tc := range []struct {
		name   string
		active int
		seats  []protocol.PlayerView
		target string
		board  []protocol.CardView
	}{
		{"an attacker at the bot", 3, brawlSeats(), cardID(2), []protocol.CardView{creature(cardID(2), 3, "Pyrogoyf", 6, 7, tapped(), attacking(0))}},
		{"a blocker of the bot's attacker", 0, brawlSeats(), cardID(3), []protocol.CardView{mine, blocker}},
		{"a blocker of the teammate's attacker", 0, twoTeams(), cardID(3), []protocol.CardView{mates, blocker}},
		{"the bot's own blocker", 3, brawlSeats(), cardID(3), []protocol.CardView{
			creature(cardID(2), 3, "Pyrogoyf", 6, 7, tapped(), attacking(0)), creature(cardID(3), 0, "Bear", 4, 4, blocking(cardID(2)))}},
	} {
		a, _ := labyrinthAt(t, on, tc.active, tc.seats, tc.target, tc.board...)
		b, _ := labyrinthAt(t, off, tc.active, tc.seats, tc.target, tc.board...)
		if a != b {
			t.Errorf("%s: %.2f on, %.2f off; want the same", tc.name, a, b)
		}
	}
}

func TestCombatRemovalSparesTheirBlockerIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().CombatRemovalSparesTheirBlocker || heuristic.BaselineConfig().CombatRemovalSparesTheirBlocker {
		t.Error("want CombatRemovalSparesTheirBlocker on in the defaults and off in the baseline")
	}
}
