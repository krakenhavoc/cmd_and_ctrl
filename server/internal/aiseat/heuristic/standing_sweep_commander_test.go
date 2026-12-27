package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// standing_sweep_commander_test.go pins Config.CommanderWaitsOutStandingSweep
// (#9035) on bot247's window in small (seed 24700205, round 14): Gonti, cast
// twice already, offered from the command zone while an opponent's tapped
// Nevinyrral's Disk waits to untap beside seven lands. The Disk fired the
// next round and sent Gonti home.

const diskWipe = "{1}, {T}: Destroy all artifacts, creatures, and enchantments"

func standingDisk(id string, controller int, opts ...cardOpt) protocol.CardView {
	sweep := protocol.SweepView{Matches: "nonland_permanents", How: "destroy", Partial: true}
	c := protocol.CardView{
		InstanceID: id, Name: "Nevinyrral's Disk",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: diskWipe, TapCost: true, ManaCost: "{1}",
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// standingSweepInput is the bot's main phase with ten lands, its commander
// in the command zone after `casts` earlier casts, and the opposing permanents
// given.
func standingSweepInput(t *testing.T, casts int, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	gonti := creature(cardID(999), 0, "Gonti", 2, 3, commander(), withCost("{2}{B}{G}"))
	seat := newSeat(0, withCommanderCasts(casts), withCommand(gonti))
	bf := append(manaLandsAnyColour(10), foes...)
	v := newView([]protocol.PlayerView{seat,
		newSeat(1, withHandCount(1)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(2))},
		withBattlefield(bf...), withTurn(14, 0, "precombat_main"))
	return input(0, v, passMove(0), commandCastMove(t, 0, gonti.InstanceID, "Cast Gonti from the command zone"))
}

func standingSweepPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.CommanderWaitsOutStandingSweep = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func TestACommanderWaitsOutAnOpponentsReadyDisk(t *testing.T) {
	foes := append(manaLands(7, 1, 200), standingDisk(cardID(50), 1, tapped()))
	in := standingSweepInput(t, 2, foes...)
	if got := standingSweepPick(t, true, in); got != "Pass priority" {
		t.Errorf("cast %q into a Disk that untaps before the bot's turn, want it held", got)
	}
	if got := standingSweepPick(t, false, in); got != "Cast Gonti from the command zone" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().CommanderWaitsOutStandingSweep {
		t.Error("the baseline must not read opposing sweeps on a commander cast")
	}
}

func TestAStandingSweepChargesOnlyWhenItIsReady(t *testing.T) {
	const cast = "Cast Gonti from the command zone"
	for _, tc := range []struct {
		name string
		foes []protocol.CardView
	}{
		// No mana source for the Disk's {1}.
		{"no mana for it", []protocol.CardView{standingDisk(cardID(50), 1)}},
		// The bot's own Disk is #8078's and the plan's business.
		{"the bot's own Disk", append(manaLands(7, 1, 200), standingDisk(cardID(50), 0))},
		// A walker without the loyalty for its minus.
		{"a walker short of loyalty", append(manaLands(7, 1, 200), sweepWalker(cardID(51), 1, 2, -3))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := standingSweepInput(t, 2, tc.foes...)
			if on, off := standingSweepPick(t, true, in), standingSweepPick(t, false, in); on != off || on != cast {
				t.Errorf("cast %q on and %q off, want %q both ways", on, off, cast)
			}
		})
	}
	// A walker with the loyalty for its minus is ready on its owner's turn.
	in := standingSweepInput(t, 2, append(manaLands(7, 1, 200), sweepWalker(cardID(51), 1, 5, -3))...)
	if got := standingSweepPick(t, true, in); got != "Pass priority" {
		t.Errorf("cast %q into a walker's ready −3, want it held", got)
	}
}

// sweepWalker is a planeswalker of controller's with loyalty and a minus
// that destroys every creature.
func sweepWalker(id string, controller, loyalty, cost int) protocol.CardView {
	sweep := protocol.SweepView{Matches: "creatures", How: "destroy"}
	return protocol.CardView{
		InstanceID: id, Name: "Sweeping Walker",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{4}{W}{W}", KnownByYou: true,
		Counters: map[string]int{"loyalty": loyalty},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "−3: Destroy all creatures.", LoyaltyCost: &cost, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
}
