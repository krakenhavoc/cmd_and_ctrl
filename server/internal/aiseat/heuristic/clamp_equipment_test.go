package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_equipment_test.go — #7243: the creature a clamp kills is charged
// without what its own Equipment grants, because the Equipment stays.

func withAbilities(kw ...string) cardOpt {
	return func(c *protocol.CardView) { c.Abilities = kw }
}

func grantRow(label string) cardOpt {
	return func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "static", Label: label})
	}
}

// greavesElf is the bot's 1/1 elf wearing Lightning Greaves ("haste and
// shroud", on the wire as the elf's keywords) beside an unattached
// Skullclamp, an empty hand and two lands.
func greavesElf() protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(2), 0, "Elvish Mystic", 1, 1, withAbilities("haste", "shroud")),
			equipment(cardID(4), 0, "Lightning Greaves", attachedToCard(cardID(2)),
				grantRow("Attached creature has haste and shroud.")),
			skullclamp(cardID(3), 0),
			land(cardID(10), 0),
			land(cardID(11), 0),
		))
}

// The Greaves stay when the elf dies, so their haste and shroud are not
// part of what the clamp costs: two cards for a 1/1 elf is taken. Before
// #7243 the 1.10 of keywords priced the equip under a pass.
func TestClampTakesTheCardsFromACreatureWearingEquipment(t *testing.T) {
	kill := clampMove(t, cardID(3), cardID(2), "Elvish Mystic")
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		want   string
	}{
		{"on", heuristic.New(), kill.Label},
		{"off", withConfig(func(c *heuristic.Config) { c.ClampKeepsEquipment, c.ClampReplacementLoss = false, false }), passMove(0).Label},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input(0, greavesElf(), passMove(0), kill)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("the bot chose %q, want %q", got, tc.want)
			}
		})
	}
}

// data26, wide 53111 A, turn 11: Birds of Paradise wears Swiftfoot Boots
// ("hexproof and haste"). The clamp's price for it is the bare Birds',
// as if the Boots were elsewhere: 2.10 of keywords were charged before.
func TestClampPricesBootedBirdsAsTheBareBirds(t *testing.T) {
	birds := func(opts ...cardOpt) protocol.CardView {
		return creature(cardID(2), 0, "Birds of Paradise", 0, 1, append([]cardOpt{withCost("{G}")}, opts...)...)
	}
	board := func(cards ...protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(append(cards,
			skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0))...))
	}
	booted := board(birds(withAbilities("flying", "hexproof", "haste")),
		equipment(cardID(4), 0, "Swiftfoot Boots", attachedToCard(cardID(2)),
			grantRow("Attached creature has hexproof and haste.")))
	bare := board(birds(withAbilities("flying")),
		equipment(cardID(4), 0, "Swiftfoot Boots", grantRow("Attached creature has hexproof and haste.")))
	kill := clampMove(t, cardID(3), cardID(2), "Birds of Paradise")
	// ClampReplacementLoss (#7146) caps both boards alike.
	whole := withConfig(func(c *heuristic.Config) { c.ClampReplacementLoss = false })
	on := valueOf(t, whole, booted, 1, passMove(0), kill)
	want := valueOf(t, whole, bare, 1, passMove(0), kill)
	if math.Abs(on-want) > 1e-9 {
		t.Errorf("the clamp onto the booted Birds is priced %.2f, the bare Birds %.2f: the Boots' grant was charged", on, want)
	}
	off := valueOf(t, withConfig(func(c *heuristic.Config) { c.ClampKeepsEquipment, c.ClampReplacementLoss = false, false }), booted, 1, passMove(0), kill)
	if off > want-2.0 {
		t.Errorf("with the switch off the booted Birds is priced %.2f, want the old charge of the Boots' 2.10 under %.2f", off, want)
	}
}

// A pump an Equipment grants is taken off as well: Llanowar Elves under
// Bonesplitter's +2/+0 is a 3/1 the clamp kills, and is charged as the
// 1/1 it is without the Bonesplitter.
func TestClampTakesOffAnEquipmentPump(t *testing.T) {
	board := func(power int, attached bool) protocol.GameView {
		opts := []cardOpt{grantRow("Equipped creature gets +2/+0.")}
		if attached {
			opts = append(opts, attachedToCard(cardID(2)))
		}
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(
			creature(cardID(2), 0, "Llanowar Elves", power, 1),
			equipment(cardID(4), 0, "Bonesplitter", opts...),
			skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0)))
	}
	kill := clampMove(t, cardID(3), cardID(2), "Llanowar Elves")
	on := valueOf(t, heuristic.New(), board(3, true), 1, passMove(0), kill)
	want := valueOf(t, heuristic.New(), board(1, false), 1, passMove(0), kill)
	if math.Abs(on-want) > 1e-9 {
		t.Errorf("the clamp onto the 3/1 under Bonesplitter is priced %.2f, the bare 1/1 %.2f", on, want)
	}
}
