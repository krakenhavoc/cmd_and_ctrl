package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6765, judged-9148a977-243-s1: turn 2, a Plains out, a Plains and a
// tapped land in hand, two one-drops and a two-drop, and a three-mana
// commander. Plains now casts the two-drop and leaves two mana next turn
// for the one-drops (2 + 2); the tapped land now casts a one-drop and
// puts the commander on curve next turn (1 + 3). Without the commander
// the Plains goes first, as it does below DangerLife.
func TestTaplandNowPutsTheCommanderOnCurve(t *testing.T) {
	plains := func(id string) protocol.CardView {
		p := land(id, 0)
		p.Name, p.TypeLine = "Plains", "Basic Land — Plains"
		p.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
		return p
	}
	slow := land(cardID(10), 0)
	slow.Name, slow.TypeLine = "Tapped Plain", "Land"
	slow.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	slow.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	fast := plains(cardID(11))
	one := creature(cardID(12), 0, "One-Drop", 1, 1, withCost("{W}"))
	two := creature(cardID(13), 0, "Two-Drop", 2, 2, withCost("{1}{W}"))
	one2 := creature(cardID(14), 0, "Other One-Drop", 1, 1, withCost("{W}"))
	cmdr := creature(cardID(999), 0, "Commander", 3, 3, withCost("{1}{W}{W}"))
	cmdr.IsCommander = true
	hand := []protocol.CardView{slow, fast, one, one2, two}
	view := func(withCommander bool, life int) protocol.GameView {
		seat := newSeat(0, withHand(hand...), withLife(life))
		if withCommander {
			seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
		}
		return newView([]protocol.PlayerView{seat, newSeat(1)}, withTurn(3, 0, "precombat_main"), withBattlefield(plains(cardID(20))))
	}
	moves := []legal.Move{passMove(0), landMove(t, 0, fast.InstanceID), landMove(t, 0, slow.InstanceID)}
	chooses(t, heuristic.New(), moves, view(true, 40), slow.InstanceID)
	chooses(t, heuristic.New(), moves, view(false, 40), fast.InstanceID)
	chooses(t, heuristic.New(), moves, view(true, 5), fast.InstanceID)
	off := heuristic.DefaultConfig()
	off.LandDropTwoTurns = false
	chooses(t, heuristic.NewWithConfig(off), moves, view(true, 40), fast.InstanceID)
}

// #8476, judged-3f327f5a-423-s3: turn 3 with an Island, a Mountain and a
// colourless rock out. The Mountain in hand now casts the three-drop and
// the blue one-drop (3 + 1), and next turn's tapped white-blue land leaves
// no white, so only the blue two-drop is payable (2): 6. The tapped land
// now casts the three-drop (3), and next turn's five mana with white cast
// the white five-drop (5): 8. No commander is in either order, so only
// LandTwoTurnsSpendsMore's margin plays the tapped land.
func TestTaplandNowSpendsTwoMoreOverTwoTurns(t *testing.T) {
	island := land(cardID(20), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	island.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	mountain := land(cardID(21), 0)
	stone := rock(cardID(22), 0, "Mind Stone", "{2}", protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: "{C}"})
	fast := land(cardID(11), 0)
	slow := land(cardID(10), 0)
	slow.Name, slow.TypeLine = "Tapped White-Blue Land", "Land"
	slow.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}, {Index: 1, TapCost: true, Produced: "{U}"}}
	slow.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	three := creature(cardID(12), 0, "Three-Drop", 3, 3, withCost("{2}{R}"))
	one := creature(cardID(13), 0, "Blue One-Drop", 1, 1, withCost("{U}"))
	two := creature(cardID(14), 0, "Blue Two-Drop", 2, 2, withCost("{1}{U}"))
	five := creature(cardID(15), 0, "White Five-Drop", 5, 5, withCost("{4}{W}"))
	view := newView([]protocol.PlayerView{newSeat(0, withHand(slow, fast, three, one, two, five)), newSeat(1)},
		withTurn(3, 0, "precombat_main"), withBattlefield(island, mountain, stone))
	moves := []legal.Move{passMove(0), landMove(t, 0, fast.InstanceID), landMove(t, 0, slow.InstanceID)}
	chooses(t, heuristic.New(), moves, view, slow.InstanceID)
	off := heuristic.DefaultConfig()
	off.LandTwoTurnsSpendsMore = false
	chooses(t, heuristic.NewWithConfig(off), moves, view, fast.InstanceID)
}
