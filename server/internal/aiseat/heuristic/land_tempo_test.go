package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func withoutLandTempo() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LandDropByTurnMana = false
	return heuristic.NewWithConfig(cfg)
}

// #6625: a land that gives no mana this turn goes first when the
// untapped one would buy nothing, and waits when it would.
func TestLandTempoPlaysTheIdleTaplandFirst(t *testing.T) {
	shock := land(cardID(10), 0)
	shock.Name, shock.TypeLine = "Godless Shrine", "Land — Plains Swamp"
	shock.Purpose = &protocol.PurposeView{LandEntry: "pay_life"}
	wilds := land(cardID(10), 0)
	wilds.Name, wilds.TypeLine, wilds.ManaAbilities = "Evolving Wilds", "Land", nil
	wilds.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	wilds.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Purpose: &protocol.PurposeView{Lands: 1}}}
	vista := wilds
	vista.Name = "Prismatic Vista"
	vista.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Purpose: &protocol.PurposeView{Lands: 1, LandsUntapped: 1}}}
	for _, tc := range []struct {
		name     string
		other    protocol.CardView
		oneDrop  bool
		lands    int
		wantIdle bool
	}{
		{"shockland, nothing to cast", shock, false, 0, true},
		{"shockland, a one-drop waiting", shock, true, 0, false},
		{"Evolving Wilds, nothing to cast", wilds, false, 0, true},
		{"Evolving Wilds, a two-drop on time", wilds, true, 1, false},
		{"Prismatic Vista fetches untapped", vista, false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mountain := land(cardID(11), 0)
			hand := []protocol.CardView{mountain, tc.other}
			two := creature(cardID(12), 0, "Two-drop", 2, 2)
			two.ManaCost = "{1}{R}"
			hand = append(hand, two)
			if tc.oneDrop {
				one := creature(cardID(13), 0, "One-drop", 1, 1)
				one.ManaCost = "{R}"
				if tc.lands > 0 {
					one.ManaCost = "{1}{R}"
				}
				hand = append(hand, one)
			}
			var bf []protocol.CardView
			for i := range tc.lands {
				bf = append(bf, land(cardID(20+i), 0))
			}
			v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(bf...), withTurn(1, 0, "precombat_main"))
			// The untapped land is offered first, so enumeration order
			// alone would pick it.
			moves := []legal.Move{passMove(0), landMove(t, 0, mountain.InstanceID), landMove(t, 0, tc.other.InstanceID)}
			in := input(0, v, moves...)
			d := decide(t, heuristic.New(), in)
			want := mountain.InstanceID
			if tc.wantIdle {
				want = tc.other.InstanceID
			}
			if moves[d.Index].Source.String() != want {
				t.Fatalf("chose %s (%s), want %s", moves[d.Index].Source, d.Reason, want)
			}
			if old := decide(t, withoutLandTempo(), in); moves[old.Index].Source.String() != mountain.InstanceID {
				t.Fatalf("back-out reordered: %s (%s)", moves[old.Index].Source, old.Reason)
			}
		})
	}
}

// The commander counts as something the untapped land could unlock.
func TestLandTempoKeepsTheUntappedLandForTheCommander(t *testing.T) {
	tapland := land(cardID(10), 0)
	tapland.Name, tapland.TypeLine = "Tapland", "Land"
	tapland.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	mountain := land(cardID(11), 0)
	cmdr := creature(cardID(12), 0, "Commander", 3, 3)
	cmdr.ManaCost = "{2}{R}"
	seat := newSeat(0, withHand(mountain, tapland))
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(land(cardID(20), 0), land(cardID(21), 0)), withTurn(3, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), landMove(t, 0, tapland.InstanceID), landMove(t, 0, mountain.InstanceID)}
	in := input(0, v, moves...)
	if d := decide(t, heuristic.New(), in); moves[d.Index].Source.String() != mountain.InstanceID {
		t.Fatalf("chose %s (%s), want the Mountain for the commander", moves[d.Index].Source, d.Reason)
	}
}

// A bounce land waits for the casts the land it returns would pay for,
// and is the land drop again once those lands are tapped.
func TestLandTempoPlaysTheBounceLandAfterTheCasts(t *testing.T) {
	bounce := land(cardID(10), 0)
	bounce.Name, bounce.TypeLine = "Orzhov Basilica", "Land"
	bounce.Purpose = &protocol.PurposeView{LandEntry: "tapped", ReturnsLandOnEntry: true}
	rock := artifact(cardID(12), 0, "Mind Stone")
	rock.ManaCost = "{2}"
	rock.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	for _, tapped := range []bool{false, true} {
		a, b := land(cardID(20), 0), land(cardID(21), 0)
		a.Tapped, b.Tapped = tapped, tapped
		hand := []protocol.CardView{bounce, rock}
		big := creature(cardID(13), 0, "Four-drop", 4, 4)
		big.ManaCost = "{3}{R}"
		hand = append(hand, big)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(a, b), withTurn(5, 0, "precombat_main"))
		moves := []legal.Move{passMove(0), landMove(t, 0, bounce.InstanceID)}
		if !tapped {
			moves = append(moves, castMove(t, 0, rock.InstanceID, "Cast Mind Stone"))
		}
		in := input(0, v, moves...)
		d := decide(t, heuristic.New(), in)
		want := rock.InstanceID
		if tapped {
			want = bounce.InstanceID
		}
		if moves[d.Index].Source.String() != want {
			t.Fatalf("tapped=%v: chose %s (%s), want %s", tapped, moves[d.Index].Source, d.Reason, want)
		}
		if !tapped {
			if old := decide(t, withoutLandTempo(), in); moves[old.Index].Source.String() != bounce.InstanceID {
				t.Fatalf("back-out reordered: %s (%s)", moves[old.Index].Source, old.Reason)
			}
		}
	}
	if heuristic.BaselineConfig().LandDropByTurnMana {
		t.Fatal("baseline must keep the old land drop")
	}
}
