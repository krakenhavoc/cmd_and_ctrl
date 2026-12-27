package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flicker_loss_test.go is #8223's Config.OwnFlickerChargesLoss: a declared
// flicker of the bot's own permanent pays for the counters and the Auras
// that do not come back.

// cloudshiftAt is what Cloudshift at target is worth less passing, on the
// opponent's turn. threatened puts an opposing Murder at it on the stack.
func cloudshiftAt(t *testing.T, on, threatened bool, target protocol.CardView, rest ...protocol.CardView) float64 {
	t.Helper()
	cs := spell(cardID(10), 0, "Cloudshift", "{W}")
	cs.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}
	opts := []viewOpt{withBattlefield(append(append(manaLands(1, 0, 100), target), rest...)...), withTurn(5, 1, "precombat_main")}
	if threatened {
		c, it := removal(1, cardID(50), target.InstanceID)
		opts = append(opts, withStack(c), withStackItems(it))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cs)), newSeat(1)}, opts...)
	m := castMove(t, 0, cs.InstanceID, "Cast Cloudshift", cardTarget(target.InstanceID))
	pass := passMove(0)
	in := input(0, v, pass, m)
	cfg := heuristic.DefaultConfig()
	cfg.OwnFlickerChargesLoss = on
	pol := heuristic.NewWithConfig(cfg)
	return rankValue(t, pol, in, m.Label) - rankValue(t, pol, in, pass.Label)
}

func TestOwnFlickerChargesLoss(t *testing.T) {
	bear := creature(cardID(20), 0, "Bear", 2, 2)
	aura := protocol.CardView{InstanceID: cardID(22), Name: "Ethereal Armor", TypeLine: "Enchantment — Aura", ManaCost: "{W}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true, AttachedTo: &protocol.TargetRefView{Kind: "card", ID: bear.InstanceID}}
	theirs := aura
	theirs.Owner, theirs.Controller = seatID(1).String(), seatID(1).String()
	soulherder := creature(cardID(20), 0, "Soulherder", 3, 3, withCounters("+1/+1", 2))
	for _, tc := range []struct {
		name       string
		threatened bool
		target     protocol.CardView
		rest       []protocol.CardView
		// change is the sign of the price with the switch less without.
		change int
	}{
		{"counters, for nothing", false, soulherder, nil, -1},
		{"counters, as a save", true, soulherder, nil, -1},
		{"the bot's Aura", false, bear, []protocol.CardView{aura}, -1},
		{"an opponent's Aura", false, bear, []protocol.CardView{theirs}, 0},
		{"nothing to lose", false, bear, nil, 0},
		{"nothing to lose, as a save", true, bear, nil, 0},
		{"-1/-1 counters are shed", false, creature(cardID(20), 0, "Bear", 1, 1, withCounters("-1/-1", 1)), nil, 1},
	} {
		on, off := cloudshiftAt(t, true, tc.threatened, tc.target, tc.rest...), cloudshiftAt(t, false, tc.threatened, tc.target, tc.rest...)
		if tc.change < 0 && on >= off || tc.change == 0 && !nearly(on, off) || tc.change > 0 && on <= off {
			t.Errorf("%s: %+.2f over passing with the switch, %+.2f without, want a change of sign %d", tc.name, on, off, tc.change)
		}
		if !tc.threatened && tc.change < 0 && on >= 0 {
			t.Errorf("%s: %+.2f over passing, want it held", tc.name, on)
		}
	}
}

// Hangarback Walker is a printed 0/0: a flicker is its death, so it can't
// save it from a removal, whatever an Equipment adds to its toughness.
func TestOwnFlickerOfACounterBodyIsItsDeath(t *testing.T) {
	walker := creature(cardID(20), 0, "Hangarback Walker", 5, 5, withCounters("+1/+1", 5))
	if v := cloudshiftAt(t, false, true, walker); v <= 0 {
		t.Fatalf("without the switch the save is %+.2f over passing; the test no longer shows the difference", v)
	}
	if v := cloudshiftAt(t, true, true, walker); v >= 0 {
		t.Errorf("a flicker that kills the Walker is %+.2f over passing", v)
	}
	suited := creature(cardID(20), 0, "Hangarback Walker", 7, 7, withCounters("+1/+1", 5))
	sword := equipment(cardID(23), 0, "Sword", attachedToCard(suited.InstanceID), func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature gets +2/+2."}}
	})
	if v := cloudshiftAt(t, true, true, suited, sword); v >= 0 {
		t.Errorf("wearing a Sword, a flicker that kills the Walker is %+.2f over passing", v)
	}
}

// The Equipment a flicker drops is #8372's charge, made once.
func TestOwnFlickerChargesEquipmentOnce(t *testing.T) {
	bear := creature(cardID(20), 0, "Bear", 2, 2)
	axe := equippedWith(cardID(23), bear.InstanceID, "Bonesplitter", "{1}")
	if on, off := cloudshiftAt(t, true, false, bear, axe), cloudshiftAt(t, false, false, bear, axe); !nearly(on, off) {
		t.Errorf("an equipped creature's flicker is %+.2f with OwnFlickerChargesLoss, %+.2f without", on, off)
	}
}

// Sword of Hearth and Home's "up to one target creature you own": a
// creature with counters is declined, as one wearing Equipment is.
func TestSwordOfHearthAndHomeKeepsTheCounters(t *testing.T) {
	host := creature(cardID(3), 0, "Host", 2, 2)
	soulherder := creature(cardID(1), 0, "Soulherder", 3, 3, withCounters("+1/+1", 2))
	sword := swordOfHearthAndHome(cardID(10), host.InstanceID)
	in := upToInput(t, protocol.LegalTargetsView{Max: 1}, sword.InstanceID, []protocol.CardView{soulherder, host, sword}, soulherder)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != noTarget {
		t.Errorf("the heuristic chose %q, want %q", got, noTarget)
	}
	c := heuristic.DefaultConfig()
	c.OwnFlickerChargesLoss = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Soulherder" {
		t.Errorf("with OwnFlickerChargesLoss off it chose %q, want Soulherder (the test no longer shows the difference)", got)
	}
}
