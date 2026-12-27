package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leftover_answers_test.go is #6696's Config.LeftoverKeepsAnswers.

// leftoverBoltTable is judged-5b100a3a-218-s3's shape: the end step
// before the bot's turn, one untapped Mountain and Lightning Bolt in hand,
// and target the only opposing creature.
func leftoverBoltTable(t *testing.T, target protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myBolt(mine))), newSeat(1, withHandCount(7)), newSeat(2, withHandCount(7))},
		withBattlefield(append([]protocol.CardView{target}, manaLands(1, 0, 100)...)...),
		withTurn(6, 2, "end"),
	)
	v.Turn.PriorityHolder = 0
	label := "Bolt the " + target.Name
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(target.InstanceID))), label
}

func TestLeftoverManaDoesNotSpendARemovalCard(t *testing.T) {
	feeder := creature(cardID(1), 1, "Carrion Feeder", 1, 1)
	in, label := leftoverBoltTable(t, feeder)
	off := heuristic.DefaultConfig()
	off.LeftoverKeepsAnswers = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("with the switch off chose %q (%q), want %q: the test shows nothing", got, d.Reason, label)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Bolt kept", got, d.Reason)
	}
	if heuristic.BaselineConfig().LeftoverKeepsAnswers {
		t.Fatal("baseline must let leftover mana spend removal as before")
	}
}

// A pick worth the cast on its own price is still made: the rule only
// takes away the leftover bar.
func TestLeftoverKeepStillKillsAThreat(t *testing.T) {
	mage := creature(cardID(1), 1, "Archmage", 3, 3, func(c *protocol.CardView) {
		c.Abilities = []string{"flying", "lifelink"}
	})
	in, label := leftoverBoltTable(t, mage)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
	}
}

// myPrismari is Prismari Command as the catalog declares it: "remove" on
// the card, a purpose on three bullets and none on "Destroy target
// artifact." (#8612).
func myPrismari(id string) protocol.CardView {
	c := spell(id, 0, "Prismari Command", "{1}{U}{R}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.Modes = &protocol.ModeSpecView{Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Prismari Command deals 2 damage to any target.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Damage: 2}}}},
		{Label: "Target player draws two cards, then discards two cards.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Draws: 2, Discards: 2}}}},
		{Label: "Target player creates a Treasure token.", Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Tokens: 1}}}},
		{Label: "Destroy target artifact."},
	}}
	return c
}

// prismariAtStone is data120's seed 12000100, round 3: the end step before
// the bot's turn, three untapped lands, and Prismari Command at an
// opponent's face (2 damage) and that seat's Mind Stone.
func prismariAtStone(t *testing.T) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	stone := mindStone(cardID(1))
	stone.Controller, stone.Owner = seatID(1).String(), seatID(1).String()
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myPrismari(mine))), newSeat(1, withHandCount(6)), newSeat(2, withHandCount(6)), newSeat(3, withHandCount(6))},
		withBattlefield(append([]protocol.CardView{stone}, manaLands(3, 0, 100)...)...),
		withTurn(11, 3, "end"),
	)
	v.Turn.PriorityHolder = 0
	const label = "Cast Prismari Command at Seat1 and Mind Stone"
	m := castMove(t, 0, mine, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": mine, "from_zone": "hand", "modes": []int{0, 3},
		"targets": []map[string]any{
			{"kind": "player", "id": seatID(1).String(), "mode": 0},
			{"kind": "card", "id": stone.InstanceID, "mode": 1},
		}})
	return input(0, v, passMove(0), m), label
}

func TestLeftoverManaDoesNotSpendABareModalRemovalBullet(t *testing.T) {
	in, label := prismariAtStone(t)
	off := heuristic.DefaultConfig()
	off.LeftoverReadsBareModes = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("with the switch off chose %q (%q), want %q: the test shows nothing", got, d.Reason, label)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want Prismari Command kept", got, d.Reason)
	}
	if heuristic.BaselineConfig().LeftoverReadsBareModes {
		t.Fatal("baseline must read a bare bullet as before")
	}
}
