package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_sweep_removal_test.go pins Config.RemovalStopsReadySweep (#9055) on
// bot247's window in small (seed 24700205, round 14): Beast Within in hand,
// six creatures and Millikin out, and an opponent's Nevinyrral's Disk that
// entered tapped beside seven lands. The bot cast Gonti a third time, and
// the Disk took the board the next round.

const (
	beastAtDisk = "Cast Beast Within targeting Nevinyrral's Disk"
	castGonti   = "Cast Gonti from the command zone"
)

// readySweepBoard is the bot's side of the window.
func readySweepBoard() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(10), 0, "Savvy Trader", 3, 3), creature(cardID(11), 0, "Thieving Varmint", 1, 3),
		creature(cardID(12), 0, "Cold-Eyed Selkie", 1, 1), creature(cardID(13), 0, "Talrand", 2, 2),
		creature(cardID(14), 0, "Raul", 2, 4), creature(cardID(15), 0, "Slither Blade", 1, 2),
		creature(cardID(16), 0, "Millikin", 0, 1),
	}
}

func beastWithinAnswer() protocol.CardView {
	c := handSpell(cardID(90), "Beast Within", "Instant", "{2}{G}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{
		{Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	return c
}

// readySweepInput is the bot's main phase with `lands` lands, `mine` and
// `foes` out, and removal at sweeper on offer beside the commander.
func readySweepInput(t *testing.T, lands int, sweeper protocol.CardView, mine, foes []protocol.CardView) aiseat.Input {
	t.Helper()
	gonti := creature(cardID(999), 0, "Gonti", 2, 3, commander(), withCost("{2}{B}{G}"))
	bw := beastWithinAnswer()
	bf := append(append(append(manaLandsAnyColour(lands), sweeper), mine...), foes...)
	v := newView([]protocol.PlayerView{newSeat(0, withCommanderCasts(2), withCommand(gonti), withHand(bw)),
		newSeat(1, withHandCount(1)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(2))},
		withBattlefield(bf...), withTurn(14, 0, "precombat_main"))
	return input(0, v, passMove(0), commandCastMove(t, 0, gonti.InstanceID, castGonti),
		castMove(t, 0, bw.InstanceID, beastAtDisk, cardTarget(sweeper.InstanceID)))
}

func stopsReadySweep(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.RemovalStopsReadySweep = on
	return heuristic.NewWithConfig(cfg)
}

func tappedLands(n, controller, from int) []protocol.CardView {
	ls := manaLands(n, controller, from)
	for i := range ls {
		ls[i].Tapped = true
	}
	return ls
}

func TestRemovalGoesAtTheDiskAboutToTakeTheBoard(t *testing.T) {
	// Eight lands: Beast Within or the third Gonti, not both.
	in := readySweepInput(t, 8, netDisk(cardID(50), 1, tapped()), readySweepBoard(), manaLands(7, 1, 200))
	if got := chose(t, in, decide(t, stopsReadySweep(true), in)); got != beastAtDisk {
		t.Errorf("chose %q, want the Disk removed before it untaps", got)
	}
	if got := chose(t, in, decide(t, stopsReadySweep(false), in)); got == beastAtDisk {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().RemovalStopsReadySweep {
		t.Error("the baseline must price the Disk by its body")
	}
}

func TestRemovalReadsOnlyASweepItCanStop(t *testing.T) {
	big := []protocol.CardView{creature(cardID(60), 1, "Wurm", 9, 9), creature(cardID(61), 1, "Dragon", 8, 8),
		creature(cardID(62), 1, "Giant", 8, 8), creature(cardID(63), 1, "Titan", 8, 8)}
	bomb := netDisk(cardID(50), 1, tapped())
	bomb.ActivatedAbilities[0].Label = "{T}, Sacrifice this artifact: Destroy each nonland permanent with mana value equal to the number of charge counters on this artifact."
	needled := netDisk(cardID(50), 1, tapped())
	needled.ActivatedAbilities[0].CantActivate = "Pithing Needle"
	for _, tc := range []struct {
		name    string
		sweeper protocol.CardView
		mine    []protocol.CardView
		foes    []protocol.CardView
		reads   bool
	}{
		{"tapped", netDisk(cardID(50), 1, tapped()), readySweepBoard(), manaLands(7, 1, 200), true},
		{"untapped, its controller tapped out", netDisk(cardID(50), 1), readySweepBoard(), tappedLands(7, 1, 200), true},
		{"a walker's minus", sweeperWalker(5), readySweepBoard(), nil, true},
		// Fired in response, the wipe resolves without its source.
		{"untapped with mana up", netDisk(cardID(50), 1), readySweepBoard(), manaLands(7, 1, 200), false},
		{"no mana for it", netDisk(cardID(50), 1, tapped()), readySweepBoard(), nil, false},
		{"a walker short of loyalty", sweeperWalker(2), readySweepBoard(), nil, false},
		{"a few mana values only", bomb, readySweepBoard(), manaLands(7, 1, 200), false},
		{"it can't be activated", needled, readySweepBoard(), manaLands(7, 1, 200), false},
		{"it would cost its controller more", netDisk(cardID(50), 1, tapped()), readySweepBoard(), append(manaLands(7, 1, 200), big...), false},
		{"nothing of the bot's to take", netDisk(cardID(50), 1, tapped()), nil, manaLands(7, 1, 200), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := readySweepInput(t, 8, tc.sweeper, tc.mine, tc.foes)
			on, off := rankValue(t, stopsReadySweep(true), in, beastAtDisk), rankValue(t, stopsReadySweep(false), in, beastAtDisk)
			if tc.reads && on <= off {
				t.Errorf("removal is worth %.2f with the switch and %.2f without, want more", on, off)
			}
			if !tc.reads && on != off {
				t.Errorf("removal is worth %.2f with the switch and %.2f without, want no change", on, off)
			}
		})
	}
}

// TestADisksOwnTurnIsPast: in the turn of the seat that controls the Disk, a
// tapped Disk untaps only after the bot's own turn, so nothing is urgent.
func TestADisksOwnTurnIsPast(t *testing.T) {
	in := readySweepInput(t, 8, netDisk(cardID(50), 1, tapped()), readySweepBoard(), manaLands(7, 1, 200))
	in.View.Turn.ActiveSeat = 1
	if on, off := rankValue(t, stopsReadySweep(true), in, beastAtDisk), rankValue(t, stopsReadySweep(false), in, beastAtDisk); on != off {
		t.Errorf("removal is worth %.2f with the switch and %.2f without, want no change", on, off)
	}
}

// TestRemovalAtAReadyMagusIsNotHeld: Magus of the Disk untaps and fires before
// the end step instant removal is held for (hold_removal.go).
func TestRemovalAtAReadyMagusIsNotHeld(t *testing.T) {
	magus := netDisk(cardID(50), 1, tapped())
	magus.Name, magus.TypeLine, magus.Power, magus.Toughness = "Magus of the Disk", "Creature — Human Wizard", 2, 4
	in := readySweepInput(t, 3, magus, readySweepBoard(), manaLands(7, 1, 200))
	in.Moves = append(in.Moves[:1:1], in.Moves[2])
	if got := chose(t, in, decide(t, stopsReadySweep(true), in)); got != beastAtDisk {
		t.Errorf("chose %q, want the Magus removed now", got)
	}
	if got := chose(t, in, decide(t, stopsReadySweep(false), in)); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the removal held as before", got)
	}
}

// sweeperWalker is an opponent's planeswalker with a −3 that destroys every
// creature.
func sweeperWalker(loyalty int) protocol.CardView {
	cost := -3
	return protocol.CardView{
		InstanceID: cardID(50), Name: "Sweeping Walker",
		Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{4}{W}{W}", KnownByYou: true,
		Counters: map[string]int{"loyalty": loyalty},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "−3: Destroy all creatures.", LoyaltyCost: &cost, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}},
		},
	}
}
