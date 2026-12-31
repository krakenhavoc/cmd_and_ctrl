package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_why_counters_trig162_test.go — #10120: a batch asked
// because of a finality or a shield counter's rule said "Something in
// play watches cards changing zones", naming nothing (trig162's team
// audit: 14 prompts, Dire Fleet Daredevil's finality counter at Emperor
// seed 162450). The sentence now names the permanent the counter is on,
// and a face-down one only as a face-down permanent (CR 708.2). Whether
// the seat is asked doesn't change. It runs on #8742's table: two
// attackers' combat damage triggers, Soulknife Spy's draw as the quiet
// one.

func TestACounterRulesReasonNamesThePermanentTrig162(t *testing.T) {
	parallelUnlessRace(t)
	faceDownMarked := func(c *game.Card) {
		t8572Marked(c)
		c.SetFaceDown(game.FaceDownManifested)
	}
	shielded := func(c *game.Card) { c.Counters = map[string]int{game.CounterShield: 1} }
	for _, c := range []struct {
		name, row string
		board     t8572Board
		want      string
	}{
		{"a marked legend while a token enters", "Precinct Captain",
			t8572Theirs("Marked", "Legendary Creature — Bear", t8572Marked),
			"Marked has a finality counter, and the game can't rule out that one of these triggers puts it into a graveyard."},
		{"a face-down marked permanent under a static that lowers toughness", "Precinct Captain",
			t8572Boards(t8572Theirs("Night of Souls' Betrayal", "Legendary Enchantment", nil),
				t8572Theirs("Hidden Name", "Creature — Bear", faceDownMarked)),
			"A face-down permanent has a finality counter, and the game can't rule out that one of these triggers puts it into a graveyard."},
		{"a shield counter while a creature is destroyed", "Throat Slitter",
			t8572Boards(t8572Theirs("A Bear", "Creature — Bear", nil), t8572Theirs("Shielded", "Creature — Bear", shielded)),
			"Shielded has a shield counter, which changes what happens if one of these triggers damages or destroys it."},
	} {
		t.Run(c.name, func(t *testing.T) {
			tb := t8742Table{attackers: []string{c.row, "Soulknife Spy"}, setup: c.board}
			g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
			ch := t8742Settle(t, g, false)
			if ch == nil {
				t.Fatal("nothing was asked")
			}
			if ch.TriggerOrderWhy != c.want {
				t.Errorf("sentence %q, want %q", ch.TriggerOrderWhy, c.want)
			}
			if strings.Contains(ch.TriggerOrderWhy, "Hidden Name") {
				t.Errorf("the sentence gives a face-down permanent's name away: %q", ch.TriggerOrderWhy)
			}
		})
	}
}
