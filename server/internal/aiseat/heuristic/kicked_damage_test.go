package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kicked_damage_test.go is #7780's Config.PriceKickedDamage, and Burst
// Lightning's declared 2 damage (4 kicked).

func noKickedDamage() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceKickedDamage = false
	return heuristic.NewWithConfig(c)
}

// kickableBurst is the catalog's Burst Lightning as the view sends it:
// removal, 2 damage at its pick, 4 when kicked. With declared false it is
// develop's card before #7780, removal with no amount.
func kickableBurst(id string, declared bool) protocol.CardView {
	c := spell(id, 0, "Burst Lightning", "{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	if declared {
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{Slot: 0, Damage: 2, DamageKicked: 4}}
	}
	return c
}

func burstMove(t *testing.T, id, label, target string, kicked bool) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	params := map[string]any{"instance_id": id, "from_zone": "hand", "targets": []map[string]string{cardTarget(target)}}
	if kicked {
		params["optional_costs"] = []int{0}
	}
	m.Params = mustJSON(t, params)
	return m
}

// burstTable is data65's Standard games cut down to one duel window: the
// opponent's end step, the bot with six untapped Mountains and Burst
// Lightning in hand, against a 12/12 Ghalta, a 4/3 Cackling Prowler and
// a 2/2 Dwynen's Elite (seeds 7965010 and 7965016 picked the Ghalta).
func burstTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	ghalta := creature(cardID(1), 1, "Ghalta, Primal Hunger", 12, 12)
	prowler := creature(cardID(2), 1, "Cackling Prowler", 4, 3)
	elf := creature(cardID(3), 1, "Dwynen's Elite", 2, 2)
	bolt := kickableBurst(cardID(20), declared)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(bolt)), newSeat(1, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{ghalta, prowler, elf}, manaLands(6, 0, 100)...)...),
		withTurn(7, 1, "end"),
	)
	moves := []legal.Move{passMove(0)}
	for _, c := range []protocol.CardView{ghalta, prowler, elf} {
		moves = append(moves,
			burstMove(t, bolt.InstanceID, "Burst at "+c.Name, c.InstanceID, false),
			burstMove(t, bolt.InstanceID, "Kicked Burst at "+c.Name, c.InstanceID, true))
	}
	return input(0, v, moves...)
}

func TestBurstLightningGoesWhereItsDamageKills(t *testing.T) {
	// Before #7780 the card declared no amount, so every pick was the
	// whole creature's removal and the 12/12 won it.
	in := burstTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Burst at Ghalta, Primal Hunger" {
		t.Errorf("undeclared Burst Lightning chose %q; the test no longer shows the old pick at Ghalta", got)
	}
	// Declared, the kicker is paid for the 4/3 only 4 damage kills.
	in = burstTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Kicked Burst at Cackling Prowler" {
		t.Errorf("chose %q, want the kicked Burst Lightning at the 4/3 Prowler", got)
	}
	// With PriceKickedDamage off a kicked cast deals the unkicked 2: the
	// kicker is never worth its mana, and the 2/2 is the kill.
	if got := chose(t, in, decide(t, noKickedDamage(), in)); got != "Burst at Dwynen's Elite" {
		t.Errorf("with PriceKickedDamage off chose %q, want the unkicked Burst Lightning at the 2/2", got)
	}
}

func TestPriceKickedDamageIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceKickedDamage {
		t.Fatal("PriceKickedDamage is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceKickedDamage {
		t.Fatal("PriceKickedDamage is on in BaselineConfig")
	}
}
