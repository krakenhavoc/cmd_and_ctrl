package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_regoad_test.go is #3615 judged25's Config.GoadSkipsGoaded:
// Laurine, the Diversion's "{2}, Sacrifice an artifact or creature: Goad
// target creature." aimed at Nelly Borca, which the bot had already
// goaded that turn, sacrificing a Mercenary token for nothing
// (judged-7dd0826f-3023-s1, seed 263600).

const laurineRow = "{2}, Sacrifice an artifact or creature: Goad target creature."

func laurine(id string) protocol.CardView {
	return creature(id, 0, "Laurine, the Diversion", 2, 2, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Human Rogue"
		c.ManaCost = "{2}{R}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: laurineRow}}
	})
}

func mercenary(id string) protocol.CardView {
	return creature(id, 0, "Mercenary", 1, 1, func(c *protocol.CardView) {
		c.TypeLine = "Token Creature — Mercenary"
		c.IsToken = true
	})
}

func regoad(c *heuristic.Config) { c.GoadSkipsGoaded = false }

func TestTheBotDoesNotGoadACreatureItAlreadyGoaded(t *testing.T) {
	l, m := laurine(cardID(1)), mercenary(cardID(2))
	for _, tc := range []struct {
		name    string
		goaders []int
		tweak   func(*heuristic.Config)
		want    string
	}{
		{"already goaded by the bot", []int{0}, nil, "Pass priority"},
		{"goaded by another seat", []int{2}, nil, "goad Nelly Borca"},
		{"not goaded", nil, nil, "goad Nelly Borca"},
		{"already goaded by the bot, switch off", []int{0}, regoad, "goad Nelly Borca"},
	} {
		nelly := creature(cardID(3), 1, "Nelly Borca, Impulsive Accuser", 6, 6, func(c *protocol.CardView) {
			c.TypeLine = "Legendary Creature — Human Detective"
			for _, g := range tc.goaders {
				c.Goaders = append(c.Goaders, seatID(g).String())
				c.GoadedBy = seatID(g).String()
			}
		})
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(l, m, nelly, land(cardID(700), 0), land(cardID(701), 0)), withTurn(9, 0, "combat_damage"))
		v.Turn.PriorityHolder = 0
		in := input(0, v, passMove(0), tapMove(t, l.InstanceID, m.InstanceID, nelly.InstanceID, "goad Nelly Borca"))
		if got := chose(t, in, decideWith(t, in, tc.tweak)); got != tc.want {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
