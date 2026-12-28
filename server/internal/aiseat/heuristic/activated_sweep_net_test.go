package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activated_sweep_net_test.go pins Config.ActivatedSweepNetsBoard (#9043) on
// judged111's window in small (seed 11110307, round 7, an opponent's end
// step): the bot's Nevinyrral's Disk beside the best board at the table.

const netDiskLabel = "Nevinyrral's Disk: {1}, {T}: Destroy all artifacts, creatures, and enchantments"

// netDisk is a Nevinyrral's Disk as the catalog declares it.
func netDisk(id string, controller int, opts ...cardOpt) protocol.CardView {
	sweep := protocol.SweepView{Matches: "nonland_permanents", How: "destroy", Partial: true}
	c := protocol.CardView{
		InstanceID: id, Name: "Nevinyrral's Disk",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "{1}, {T}: Destroy all artifacts, creatures, and enchantments",
				TapCost: true, ManaCost: "{1}", Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// windowFoes is the opponents' permanents in the window, by size and cost,
// with the tapped lands that make seat 2 the strongest of them. The cards'
// triggers are left out, so two of seat 2's bodies are 2 bigger instead.
func windowFoes() []protocol.CardView {
	other := func(id string, controller int, name, typeLine, cost string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, KnownByYou: true,
			Owner: seatID(controller).String(), Controller: seatID(controller).String()}
	}
	foes := append(append(tappedLands(6, 1, 200), tappedLands(7, 2, 210)...), tappedLands(5, 3, 220)...)
	return append(foes,
		other(cardID(37), 2, "Enhanced Surveillance", "Enchantment", "{1}{U}"),
		other(cardID(44), 3, "Theater of Horrors", "Enchantment", "{1}{B}{R}"),
		other(cardID(45), 3, "Sword of the Animist", "Legendary Artifact — Equipment", "{2}"),
		creature(cardID(20), 1, "Merrow Reejerey", 2, 2), creature(cardID(21), 1, "Dinosaur Egg", 1, 4),
		creature(cardID(22), 1, "Their Hydra", 4, 4),
		creature(cardID(30), 2, "Dogged Detective", 2, 1), creature(cardID(31), 2, "Ranging Raptors", 2, 3),
		creature(cardID(32), 2, "Their Mirko", 5, 7, keywords("flying", "vigilance"), commander()), creature(cardID(33), 2, "Scrap Trawler", 2, 1),
		creature(cardID(34), 2, "Detective of the Month", 2, 3), creature(cardID(35), 2, "Detective", 2, 2),
		creature(cardID(36), 2, "Lazav", 3, 3),
		creature(cardID(40), 3, "Zulaport Cutthroat", 1, 1), creature(cardID(41), 3, "Ancient Cellarspawn", 3, 3),
		creature(cardID(42), 3, "Valgavoth", 5, 5, keywords("flying"), commander()), creature(cardID(43), 3, "Psychosis Crawler", 3, 3),
	)
}

// windowMine is the bot's creatures in the window.
func windowMine() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(10), 0, "Omo", 1, 5, commander()), creature(cardID(11), 0, "Steelbane Hydra", 4, 4),
		creature(cardID(12), 0, "Mirko", 8, 10, keywords("flying", "vigilance")), creature(cardID(13), 0, "Benthic Anomaly", 7, 7),
	}
}

func netDiskInput(t *testing.T, disk protocol.CardView, mine, foes []protocol.CardView) aiseat.Input {
	t.Helper()
	bf := append(append(append(manaLands(1, 0, 100), disk), mine...), foes...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(28), withHandCount(3)), newSeat(1, withLife(19), withHandCount(5)),
		newSeat(2, withLife(34), withHandCount(1)), newSeat(3, withLife(33), withHandCount(3))},
		withBattlefield(bf...), withTurn(7, 3, "end"))
	return input(0, v, passMove(0), activate(t, 0, disk.InstanceID, netDiskLabel, nil))
}

func netsBoard(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ActivatedSweepNetsBoard = on
	return heuristic.NewWithConfig(cfg)
}

// oldSweepPrices is netsBoard(false) with bot230-1's sweep prices (#8512)
// off too: they also keep the Disk on the best board, so the off arm of
// TestTheDiskIsNotFiredFromTheBestBoard drops them to show the old fire.
func oldSweepPrices() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ActivatedSweepNetsBoard, cfg.SweepCommanderRecast, cfg.WipeReserveThinsOnBoards = false, false, false
	return heuristic.NewWithConfig(cfg)
}

func TestTheDiskIsNotFiredFromTheBestBoard(t *testing.T) {
	in := netDiskInput(t, netDisk(cardID(50), 0), windowMine(), windowFoes())
	if got := chose(t, in, decide(t, netsBoard(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the Disk kept", got)
	}
	if v := rankValue(t, netsBoard(true), in, netDiskLabel); v >= 0 {
		t.Errorf("the Disk is worth %.2f, want below passing", v)
	}
	if got := chose(t, in, decide(t, oldSweepPrices(), in)); got != netDiskLabel {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().ActivatedSweepNetsBoard {
		t.Error("the baseline must keep the old price")
	}
}

func TestTheDiskIsStillFiredWhenBehind(t *testing.T) {
	in := netDiskInput(t, netDisk(cardID(50), 0), windowMine()[:1], windowFoes())
	if got := chose(t, in, decide(t, netsBoard(true), in)); got != netDiskLabel {
		t.Errorf("behind on board: chose %q, want the Disk", got)
	}
}

// TestOnlyAPartialSymmetricActivationChanges: a sweep that is already read
// whole keeps its price, and so does one that spares the bot's side.
func TestOnlyAPartialSymmetricActivationChanges(t *testing.T) {
	for name, sweep := range map[string]protocol.SweepView{
		"whole class":     {Matches: "creatures", How: "destroy"},
		"names a counter": {Matches: "nonland_permanents", How: "destroy", Partial: true, SparesCounter: "fate"},
		"names a keyword": {Matches: "creatures", How: "destroy", Partial: true, SparesKeyword: "flying"},
		"opponents only":  {Matches: "nonland_permanents", How: "destroy", Partial: true, OpponentsOnly: true},
	} {
		disk := netDisk(cardID(50), 0)
		disk.ActivatedAbilities[0].Purpose = &protocol.PurposeView{Sweep: &sweep}
		in := netDiskInput(t, disk, windowMine(), windowFoes())
		on, off := rankValue(t, netsBoard(true), in, netDiskLabel), rankValue(t, netsBoard(false), in, netDiskLabel)
		if math.Abs(on-off) > 1e-9 {
			t.Errorf("%s: %.4f with the switch, %.4f without", name, on, off)
		}
	}
}
