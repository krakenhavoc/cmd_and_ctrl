package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_edict_commander_test.go pins Config.CommanderWaitsOutReadyEdict
// (#9684) on seed 27700203, round 13, in small: Hazel of the Rootbloom,
// cast twice already, offered from the command zone with no other creature
// of the bot's, while an opponent's Professor Onyx at loyalty 6 has its −3
// ready. The −3 took Hazel the same round.

const (
	onyxGreatest = "−3: Each opponent sacrifices a creature with the greatest power among creatures that player controls."
	plainEdict   = "−2: Each opponent sacrifices a creature."
	hazelCast    = "Cast Hazel from the command zone"
)

// edictWalker is a planeswalker of controller's with loyalty and an edict
// minus labelled label.
func edictWalker(id string, controller, loyalty int, label string) protocol.CardView {
	plus, minus := 1, -3
	if label == plainEdict {
		minus = -2
	}
	return protocol.CardView{
		InstanceID: id, Name: "Professor Onyx",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}", KnownByYou: true,
		Counters: map[string]int{"loyalty": loyalty},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: You lose 1 life. Look at the top three cards of your library.", LoyaltyCost: &plus, SorcerySpeed: true},
			{Index: 1, Ref: "own:1", Label: label, LoyaltyCost: &minus, SorcerySpeed: true},
		},
	}
}

// readyEdictInput is the bot's main phase with seven lands, Hazel (3/4) in
// the command zone after `casts` earlier casts, its own creatures mine and
// the opposing permanents foes.
func readyEdictInput(t *testing.T, casts int, mine []protocol.CardView, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	hazel := creature(cardID(999), 0, "Hazel", 3, 4, commander(), withCost("{2}{B}{G}"))
	seat := newSeat(0, withCommanderCasts(casts), withCommand(hazel))
	bf := append(manaLandsAnyColour(8), mine...)
	bf = append(bf, foes...)
	v := newView([]protocol.PlayerView{seat,
		newSeat(1, withHandCount(1)), newSeat(2, withHandCount(2)), newSeat(3, withHandCount(7))},
		withBattlefield(bf...), withTurn(13, 0, "precombat_main"))
	return input(0, v, passMove(0), commandCastMove(t, 0, hazel.InstanceID, hazelCast))
}

func readyEdictPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.CommanderWaitsOutReadyEdict = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func TestACommanderWaitsOutAnOpponentsReadyEdict(t *testing.T) {
	in := readyEdictInput(t, 2, nil, edictWalker(cardID(50), 3, 6, onyxGreatest))
	if got := readyEdictPick(t, true, in); got != "Pass priority" {
		t.Errorf("cast %q alone into Onyx's ready −3, want it held", got)
	}
	if got := readyEdictPick(t, false, in); got != hazelCast {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().CommanderWaitsOutReadyEdict {
		t.Error("the baseline must not read opposing edict rows on a commander cast")
	}
}

// A greatest-power edict takes the commander over a smaller creature, and
// a plain edict takes the smaller creature.
func TestAReadyEdictReadsWhoIsSacrificed(t *testing.T) {
	squirrel := creature(cardID(60), 0, "Squirrel", 1, 1)
	in := readyEdictInput(t, 2, []protocol.CardView{squirrel}, edictWalker(cardID(50), 3, 6, onyxGreatest))
	if got := readyEdictPick(t, true, in); got != "Pass priority" {
		t.Errorf("cast %q beside a 1/1 into a greatest-power edict, want it held", got)
	}
	in = readyEdictInput(t, 2, []protocol.CardView{squirrel}, edictWalker(cardID(50), 3, 6, plainEdict))
	if got := readyEdictPick(t, true, in); got != hazelCast {
		t.Errorf("chose %q, want the cast: the bot gives a plain edict its 1/1", got)
	}
	// A bigger creature of the bot's is what the greatest-power edict takes.
	big := creature(cardID(61), 0, "Ancient Bear", 5, 5)
	in = readyEdictInput(t, 2, []protocol.CardView{big}, edictWalker(cardID(50), 3, 6, onyxGreatest))
	if got := readyEdictPick(t, true, in); got != hazelCast {
		t.Errorf("chose %q, want the cast: the edict takes the 5/5", got)
	}
}

func TestAReadyEdictChargesOnlyWhenItIsReady(t *testing.T) {
	for _, tc := range []struct {
		name string
		foes []protocol.CardView
	}{
		{"a walker short of loyalty", []protocol.CardView{edictWalker(cardID(50), 3, 2, onyxGreatest)}},
		{"the bot's own walker", []protocol.CardView{edictWalker(cardID(50), 0, 6, onyxGreatest)}},
		{"no edict on the table", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := readyEdictInput(t, 2, nil, tc.foes...)
			if on, off := readyEdictPick(t, true, in), readyEdictPick(t, false, in); on != off || on != hazelCast {
				t.Errorf("chose %q on and %q off, want %q both ways", on, off, hazelCast)
			}
		})
	}
}
