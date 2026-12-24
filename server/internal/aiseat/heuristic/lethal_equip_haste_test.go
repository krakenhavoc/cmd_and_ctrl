package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_equip_haste_test.go — #7736 (Config.KillEquipsHaste): the
// judged-bbcc57bb-1742-s3 window in small. Grumgully (4/4, entry
// counter) and Tribute to the World Tree (two counters on a creature
// under 3 power) are on the battlefield; Kami of Whispered Hopes and
// Swiftfoot Boots are in hand; the seat at 9 has nothing to block.

func equipHasteBoard(lands int, hand ...protocol.CardView) protocol.GameView {
	grum := creature(cardID(40), 0, "Grumgully, the Generous", 4, 4)
	grum.Purpose = &protocol.PurposeView{CreatureEntryCounters: 1}
	tribute := protocol.CardView{InstanceID: cardID(41), Name: "Tribute to the World Tree", TypeLine: "Enchantment",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw, or two +1/+1 counters",
			Purpose: &protocol.PurposeView{Draws: 1, Fires: "creature_enters", EnteringCounters: 2, DrawsAtPower: 3}}}}
	board := append(mountains(lands, 50), grum, tribute)
	return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(9)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
}

func kami(id string, extra int) protocol.CardView {
	c := creature(id, 0, "Kami of Whispered Hopes", 1, 1)
	c.TypeLine = "Creature — Spirit"
	c.ManaCost = "{2}{R}"
	if extra > 0 {
		c.Purpose = &protocol.PurposeView{ExtraPlusOneCounters: extra}
	}
	return c
}

func boots(id, row string) protocol.CardView {
	c := spell(id, 0, "Swiftfoot Boots", "{2}")
	c.TypeLine = "Artifact — Equipment"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: row}}
	c.Purpose = &protocol.PurposeView{EquipCost: "{1}"}
	return c
}

const hasteRow = "Attached creature has hexproof and haste."

func equipHasteMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Kami of Whispered Hopes"),
		castMove(t, 0, cardID(2), "Cast Swiftfoot Boots"),
	}
}

func TestKillEquipsHasteCastsTheKamiFirst(t *testing.T) {
	v := equipHasteBoard(6, kami(cardID(1), 1), boots(cardID(2), hasteRow))
	moves := equipHasteMoves(t)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "lethal line") {
		t.Fatalf("chose %q (%s), want Kami as the line's first piece", moves[i].Label, why)
	}
	off := withoutConfig(func(c *heuristic.Config) { c.KillEquipsHaste = false })
	if _, why := decideOn(t, off, v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("switch off: no line hastes the Kami: %s", why)
	}
}

func TestKillEquipsHasteGuards(t *testing.T) {
	moves := equipHasteMoves(t)
	cases := map[string]protocol.GameView{
		// 3 + 2 + 1 is 6 mana.
		"one mana short": equipHasteBoard(5, kami(cardID(1), 1), boots(cardID(2), hasteRow)),
		// Without Kami's own counter it is a 4/4 and 8 damage.
		"Kami's extra counter is what makes 9": equipHasteBoard(6, kami(cardID(1), 0), boots(cardID(2), hasteRow)),
		"an Equipment without haste":           equipHasteBoard(6, kami(cardID(1), 1), boots(cardID(2), "Equipped creature gets +1/+0.")),
	}
	for name, v := range cases {
		if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
			t.Errorf("%s: no kill, got %s", name, why)
		}
	}
	// A creature that can already attack gains nothing from the haste:
	// a 5/5 beside Grumgully is 9 into a seat at 10, Boots or not.
	v := equipHasteBoard(6, boots(cardID(2), hasteRow))
	v.Seats[1].Life = 10
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(42), 0, "Ready Beast", 5, 5))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves[0], moves[2]); strings.Contains(why, "lethal line") {
		t.Errorf("the Boots on a creature that can attack is no kill: %s", why)
	}
}

// The windows after: with the Kami on the battlefield (a sick 5/5) the
// Boots are cast, and with the Boots there too the equip goes on the Kami.
func TestKillEquipsHasteFinishesTheLine(t *testing.T) {
	k := kami(cardID(1), 1)
	k.Power, k.Toughness = 5, 5
	k.SummoningSick = true
	v := equipHasteBoard(3, boots(cardID(2), hasteRow))
	v.Battlefield.Cards = append(v.Battlefield.Cards, k)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Swiftfoot Boots")}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "lethal line") {
		t.Fatalf("chose %q (%s), want the Boots for the Kami", moves[i].Label, why)
	}

	b := boots(cardID(2), hasteRow)
	b.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Equip {1}", Equip: true}}
	v = equipHasteBoard(1)
	v.Battlefield.Cards = append(v.Battlefield.Cards, k, b)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	moves = []legal.Move{passMove(0),
		activateMove(t, 0, cardID(2), "Swiftfoot Boots: Equip {1} targeting Grumgully", &legal.MoveCost{Mana: "{1}"}, map[string]string{"kind": "card", "id": cardID(40)}),
		activateMove(t, 0, cardID(2), "Swiftfoot Boots: Equip {1} targeting Kami", &legal.MoveCost{Mana: "{1}"}, map[string]string{"kind": "card", "id": cardID(1)}),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("chose %q (%s), want the equip on the Kami", moves[i].Label, why)
	}
}

func TestKillEquipsHasteIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().KillEquipsHaste || heuristic.BaselineConfig().KillEquipsHaste {
		t.Error("KillEquipsHaste should be on in DefaultConfig and off in BaselineConfig")
	}
}
