package heuristic

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// late_small_body_internal_test.go pins #9162's Config.LateSmallBodies
// (late_small_body.go).

func lateBody(name string, power, toughness int, edit func(*protocol.CardView)) protocol.CardView {
	c := protocol.CardView{InstanceID: name, Name: name, Owner: "me", Controller: "me", KnownByYou: true,
		TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: power, Toughness: toughness}
	if edit != nil {
		edit(&c)
	}
	return c
}

func elvishMystic() protocol.CardView {
	return lateBody("Elvish Mystic", 1, 1, func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	})
}

// TestASurveilBinsALateSmallBody prices the bin of each card on a board of
// so many lands: above zero, the card goes.
func TestASurveilBinsALateSmallBody(t *testing.T) {
	spell := func(cost string) protocol.CardView {
		return protocol.CardView{InstanceID: "held", Name: "held", Owner: "me", TypeLine: "Sorcery", ManaCost: cost}
	}
	rows := func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Search for a basic land"}}
	}
	for _, tc := range []struct {
		name  string
		lands int
		card  protocol.CardView
		hand  []protocol.CardView
		bin   bool
	}{
		{name: "a mana creature on thirteen sources", lands: 13, card: elvishMystic(), bin: true},
		{name: "a mana creature on two sources", lands: 2, card: elvishMystic()},
		{name: "a mana creature with a seven-drop on five sources", lands: 5, card: elvishMystic(), hand: []protocol.CardView{spell("{7}")}},
		{name: "a plain 2/2", lands: 13, card: lateBody("bear", 2, 2, nil), bin: true},
		{name: "a plain 3/3", lands: 13, card: lateBody("elephant", 3, 3, nil)},
		{name: "a 2/2 with a row (Solemn Simulacrum)", lands: 13, card: lateBody("solemn", 2, 2, rows)},
		{name: "a 1/1 with a keyword", lands: 13, card: lateBody("rat", 1, 1, func(c *protocol.CardView) { c.Abilities = []string{"deathtouch"} })},
		{name: "a card the engine doesn't know", lands: 13, card: lateBody("unknown", 1, 1, func(c *protocol.CardView) { c.Unimplemented = true })},
		{name: "a body set as it enters", lands: 13, card: lateBody("clay", 0, 0, nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gain := func(cfg Config) (float64, float64) {
				p := NewWithConfig(cfg)
				st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{}}
				st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}}}
				st.seat = &st.view.Seats[0]
				st.seat.Hand.Cards = tc.hand
				for i := range tc.lands {
					id := string(rune('a' + i))
					st.bf[id] = &protocol.CardView{InstanceID: id, Name: "Forest", Owner: "me", Controller: "me", TypeLine: "Basic Land — Forest"}
				}
				late := p.lateSmallBodies(st, []*protocol.CardView{&tc.card})
				return late, late + st.surveilValue(cfg, []string{tc.card.InstanceID}, func(string) *protocol.CardView { return withoutRows(&tc.card) }, false)
			}
			cfg := DefaultConfig()
			late, v := gain(cfg)
			if (late > 0) != tc.bin {
				t.Errorf("the rule adds %.2f, want it to add: %v", late, tc.bin)
			}
			if tc.bin && v <= 0 {
				t.Errorf("the bin is worth %.2f, want it above zero", v)
			}
			cfg.LateSmallBodies = false
			if late, _ := gain(cfg); late != 0 {
				t.Errorf("with the switch off the rule adds %.2f", late)
			}
		})
	}
}

// TestALateSurveilBinsElvishMystic decides a whole surveil. The board is a
// judged one of turn 16, with #9162's Mystic put in the place of the rock it
// showed.
func TestALateSurveilBinsElvishMystic(t *testing.T) {
	f, err := os.Open("../suite/testdata/strength/judged-79991f63-2604-s2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	opts := pos.Input.View.PendingChoices[0].Options
	for i := range opts {
		if opts[i].Name == "Talisman of Hierarchy" {
			c := elvishMystic()
			c.InstanceID, c.Owner, c.Controller = opts[i].InstanceID, opts[i].Owner, opts[i].Controller
			opts[i] = c
		}
	}
	for _, on := range []bool{true, false} {
		cfg, want := DefaultConfig(), "Surveil 2: Talisman of Hierarchy to graveyard" // the Mystic's place
		if !on {
			cfg.LateSmallBodies, want = false, "Surveil 2: keep all on top"
		}
		d, err := NewWithConfig(cfg).Decide(context.Background(), pos.Input)
		if err != nil {
			t.Fatal(err)
		}
		if got := pos.Input.Moves[d.Index].Label; got != want {
			t.Errorf("LateSmallBodies %v: chose %q, want %q", on, got, want)
		}
	}
}
