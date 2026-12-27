package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap_toll_test.go — tap55 (#8386, #8387): which taps a declared
// TapToll charges, by what is tapped and who taps it when.
func TestTapTollOfFilters(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	island := Card{Name: "Island", TypeLine: "Basic Land — Island"}
	tower := Card{Name: "Command Tower", TypeLine: "Land"}
	rock := Card{Name: "Mind Stone", TypeLine: "Artifact"}
	cases := []struct {
		name   string
		toll   TapToll
		owner  uuid.UUID
		c      Card
		active uuid.UUID
		damage int
		loss   bool
	}{
		{"Manabarbs, any land", TapToll{Damage: 1}, opp, island, me, 1, false},
		{"Manabarbs ignores a rock", TapToll{Damage: 1}, opp, rock, me, 0, false},
		{"Burning Earth skips a basic", TapToll{Damage: 1, Nonbasic: true}, opp, island, me, 0, false},
		{"Burning Earth, a nonbasic", TapToll{Damage: 1, Nonbasic: true}, opp, tower, me, 1, false},
		{"Scald, an Island", TapToll{Damage: 1, Subtype: "Island"}, opp, island, me, 1, false},
		{"Scald skips another land", TapToll{Damage: 1, Subtype: "Island"}, opp, tower, me, 0, false},
		{"Haunting Wind, an artifact", TapToll{Damage: 1, Of: TapTollArtifact}, opp, rock, me, 1, false},
		{"Haunting Wind skips a land", TapToll{Damage: 1, Of: TapTollArtifact}, opp, island, me, 0, false},
		{"Price of Glory, off turn", TapToll{Loss: true, OffTurnOnly: true}, opp, island, opp, 0, true},
		{"Price of Glory, your turn", TapToll{Loss: true, OffTurnOnly: true}, opp, island, me, 0, false},
		{"Vorinclex, an opponent's", TapToll{Loss: true, OpponentsOnly: true}, opp, island, me, 0, true},
		{"Vorinclex, your own", TapToll{Loss: true, OpponentsOnly: true}, me, island, me, 0, false},
	}
	for _, c := range cases {
		d, l, _ := tapTollOf([]boundTapToll{{toll: c.toll, controller: c.owner}}, &c.c, me, c.active == me)
		if d != c.damage || l != c.loss {
			t.Errorf("%s: damage %d loss %v, want %d %v", c.name, d, l, c.damage, c.loss)
		}
	}
}

// tap70 (#8651): Forbidden Peach Orchard's gift, on a nonbasic land its
// controller taps, and on nothing else.
func TestTapTollGiftFilters(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	island := Card{Name: "Island", TypeLine: "Basic Land — Island"}
	tower := Card{Name: "Command Tower", TypeLine: "Land"}
	orchard := TapToll{Gift: true, ControllerOnly: true, Nonbasic: true}
	cases := []struct {
		name  string
		owner uuid.UUID
		c     Card
		gift  bool
	}{
		{"your nonbasic land", me, tower, true},
		{"your basic land", me, island, false},
		{"another player's plane", opp, tower, false},
	}
	for _, c := range cases {
		d, l, g := tapTollOf([]boundTapToll{{toll: orchard, controller: c.owner}}, &c.c, me, true)
		if d != 0 || l || g != c.gift {
			t.Errorf("%s: damage %d loss %v gift %v, want 0 false %v", c.name, d, l, g, c.gift)
		}
	}
}

// tap73 (#8696): a teammate's "whenever an opponent taps" row charges
// nothing (CR 102.3), and an opponent's still does.
func TestTapTollOpponentsOnlySkipsATeammate(t *testing.T) {
	me, mate := uuid.New(), uuid.New()
	island := Card{Name: "Island", TypeLine: "Basic Land — Island"}
	vorinclex := TapToll{Loss: true, OpponentsOnly: true}
	if _, l, _ := tapTollOf([]boundTapToll{{toll: vorinclex, controller: mate, mate: true}}, &island, me, true); l {
		t.Error("a teammate's Vorinclex: loss, want none")
	}
	if _, l, _ := tapTollOf([]boundTapToll{{toll: vorinclex, controller: mate}}, &island, me, true); !l {
		t.Error("an opponent's Vorinclex: no loss, want one")
	}
	// Manabarbs hits every player, a teammate's included.
	if d, _, _ := tapTollOf([]boundTapToll{{toll: TapToll{Damage: 1}, controller: mate, mate: true}}, &island, me, true); d != 1 {
		t.Errorf("a teammate's Manabarbs: damage %d, want 1", d)
	}
}
