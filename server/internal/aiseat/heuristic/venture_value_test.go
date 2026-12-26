package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_value_test.go — #8338: a declared venture priced at the room it
// would enter.

func noVentures() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceVentures = false
	return heuristic.NewWithConfig(cfg)
}

// withDungeon puts the seat's venture marker in `room` of Lost Mine of
// Phandelver.
func withDungeon(room string) seatOpt {
	return func(p *protocol.PlayerView) {
		p.Dungeon = &protocol.DungeonView{ID: cardID(900), Key: "lost-mine-of-phandelver", Name: "Lost Mine of Phandelver", Room: room,
			Rooms: []protocol.DungeonRoomView{
				{Key: "cave-entrance", LeadsTo: []string{"goblin-lair", "mine-tunnels"}},
				{Key: "goblin-lair", LeadsTo: []string{"storeroom", "dark-pool"}},
				{Key: "mine-tunnels", LeadsTo: []string{"dark-pool", "fungi-cavern"}},
				{Key: "storeroom", LeadsTo: []string{"temple-of-dumathoin"}},
				{Key: "dark-pool", LeadsTo: []string{"temple-of-dumathoin"}},
				{Key: "fungi-cavern", LeadsTo: []string{"temple-of-dumathoin"}},
				{Key: "temple-of-dumathoin"},
			}}
	}
}

func dungeoneerView(opts ...seatOpt) (protocol.GameView, protocol.CardView) {
	vd := creature(cardID(1), 0, "Veteran Dungeoneer", 1, 1)
	vd.ManaCost, vd.Purpose = "{2}{W}", &protocol.PurposeView{Ventures: 1}
	me := append([]seatOpt{withHand(vd)}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0, me...), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(4, 40)...), withTurn(5, 0, "precombat_main"))
	return v, vd
}

// Veteran Dungeoneer is a 1/1 for three and a room: with the switch it is
// worth more than the body.
func TestVentureCastPricesTheRoom(t *testing.T) {
	v, vd := dungeoneerView()
	moves := []legal.Move{passMove(0), castMove(t, 0, vd.InstanceID, "Cast Veteran Dungeoneer")}
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noVentures(), v, 1, moves...)
	// No dungeon: the best dungeon to enter at half, Tomb of
	// Annihilation's 3.5 with the bot above 15 life.
	if want := off + 0.5*3.5; on < want-0.01 || on > want+0.01 {
		t.Errorf("Veteran Dungeoneer scored %.2f, %.2f off: want %.2f, the body and half the best dungeon", on, off, want)
	}
}

// In a dungeon the venture is the best room an arrow leads to: from
// Goblin Lair, Dark Pool (3) over a Storeroom with no creature of the
// bot's to take its counter.
func TestVentureCastPricesTheNextRoom(t *testing.T) {
	v, vd := dungeoneerView(withDungeon("goblin-lair"))
	moves := []legal.Move{passMove(0), castMove(t, 0, vd.InstanceID, "Cast Veteran Dungeoneer")}
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noVentures(), v, 1, moves...)
	if want := off + 0.5*3; on < want-0.01 || on > want+0.01 {
		t.Errorf("Veteran Dungeoneer from Goblin Lair scored %.2f, %.2f off: want %.2f (Dark Pool at half)", on, off, want)
	}
	// From the bottommost room the venture completes the dungeon and
	// enters a new one.
	v, vd = dungeoneerView(withDungeon("temple-of-dumathoin"))
	moves = []legal.Move{passMove(0), castMove(t, 0, vd.InstanceID, "Cast Veteran Dungeoneer")}
	if on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noVentures(), v, 1, moves...); on <= off {
		t.Errorf("Veteran Dungeoneer from the Temple scored %.2f, %.2f off: want a new dungeon's room on top", on, off)
	}
}

// Dungeon Map's row was the flat ActivateBase; it is now half the room.
func TestVentureRowPricesTheRoom(t *testing.T) {
	dm := artifact(cardID(2), 0, "Dungeon Map")
	dm.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{3}, {T}: Venture into the dungeon. Activate only as a sorcery.",
		ManaCost: "{3}", TapCost: true, SorcerySpeed: true, Purpose: &protocol.PurposeView{Ventures: 1}}}
	v := newView([]protocol.PlayerView{newSeat(0, withDungeon("cave-entrance")), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(4, 40), dm)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, dm.InstanceID, "Dungeon Map: {3}, {T}: Venture into the dungeon.", nil)}
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noVentures(), v, 1, moves...)
	// From Cave Entrance: Goblin Lair (2.5) over Mine Tunnels (2.25).
	if on <= off {
		t.Errorf("Dungeon Map's venture scored %.2f, %.2f off: want Goblin Lair at half in place of ActivateBase", on, off)
	}
}
