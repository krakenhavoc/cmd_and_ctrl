package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// survivorState is the bot ("a") against one opponent ("b"), the cards on
// the battlefield.
var survivorSeatA, survivorSeatB = uuid.MustParse("00000000-0000-0000-0000-00000000000a"), uuid.MustParse("00000000-0000-0000-0000-00000000000b")

func survivorState(cards ...protocol.CardView) *state {
	v := protocol.GameView{Seats: []protocol.PlayerView{{ID: survivorSeatA.String(), Life: 20}, {ID: survivorSeatB.String(), Life: 20}}}
	for _, c := range cards {
		seat := survivorSeatB.String()
		if c.Controller == "a" {
			seat = survivorSeatA.String()
		}
		c.Controller, c.Owner = seat, seat
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
	}
	return New().newState(aiseat.Input{Seat: survivorSeatA, View: v})
}

func survivorCard(id, ctrl, typeLine string, pw, tg int, kw ...string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: id, Controller: ctrl, Owner: ctrl, TypeLine: typeLine, Power: pw, Toughness: tg, Abilities: kw}
}

// #10306: the per-seat read reuses a blocker that survives its block, and
// not one that dies blocking. A 3/3 that chumps a 4/4 blocks once; a 5/5
// with protection from Dragons holds off an 11/11 Dragon every turn, and
// so does a first striker that kills its attacker first.
func TestCrackSurvivorsKeepOnlyBlockersThatLive(t *testing.T) {
	cases := []struct {
		name    string
		blocker protocol.CardView
		attack  protocol.CardView
		lives   bool
	}{
		{"chump", survivorCard("bear", "a", "Creature — Bear", 3, 3), survivorCard("ogre", "b", "Creature — Ogre", 4, 4), false},
		{"bigger", survivorCard("giant", "a", "Creature — Giant", 3, 5), survivorCard("ogre", "b", "Creature — Ogre", 4, 4), true},
		{"protection", func() protocol.CardView {
			c := survivorCard("baneslayer", "a", "Creature — Angel", 5, 5, "flying", "first strike", "lifelink")
			c.Protection = []protocol.ProtectionView{{Printed: "Dragons", Kind: "subtype", Value: "Dragon"}}
			return c
		}(), survivorCard("ur", "b", "Creature — Elder Dragon", 11, 11, "flying"), true},
		{"first strike kills first", survivorCard("knight", "a", "Creature — Knight", 4, 2, "first strike"), survivorCard("ogre", "b", "Creature — Ogre", 3, 3), true},
		{"indestructible", survivorCard("wall", "a", "Creature — Wall", 0, 1, "indestructible"), survivorCard("ogre", "b", "Creature — Ogre", 9, 9), true},
	}
	for _, tc := range cases {
		st := survivorState(tc.blocker, tc.attack)
		blk, atk := &st.view.Battlefield.Cards[0], &st.view.Battlefield.Cards[1]
		weight := func(c *protocol.CardView) float64 { return float64(combatPower(c)) }
		left := crackSurvivors(st, []*protocol.CardView{atk}, []*protocol.CardView{blk}, weight)
		if got := len(left) == 1; got != tc.lives {
			t.Errorf("%s: survives=%v, want %v", tc.name, got, tc.lives)
		}
	}
}

// A blocker that blocks nothing is still home for the next seat, and two
// chumps that each block once are both gone.
func TestCrackSurvivorsKeepTheUnusedBlocker(t *testing.T) {
	st := survivorState(
		survivorCard("bear1", "a", "Creature — Bear", 2, 2),
		survivorCard("bear2", "a", "Creature — Bear", 2, 2),
		survivorCard("bear3", "a", "Creature — Bear", 2, 2),
		survivorCard("ogre1", "b", "Creature — Ogre", 4, 4),
		survivorCard("ogre2", "b", "Creature — Ogre", 4, 4),
	)
	c := st.view.Battlefield.Cards
	weight := func(c *protocol.CardView) float64 { return float64(combatPower(c)) }
	left := crackSurvivors(st, []*protocol.CardView{&c[3], &c[4]}, []*protocol.CardView{&c[0], &c[1], &c[2]}, weight)
	if len(left) != 1 {
		t.Fatalf("%d blockers left, want 1: two chumped, one unused", len(left))
	}
}
