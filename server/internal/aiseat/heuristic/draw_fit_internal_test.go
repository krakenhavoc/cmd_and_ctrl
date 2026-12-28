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

// draw_fit_internal_test.go pins #7331's price of the next draw
// (draw_fit.go).

// TestTheNextDrawFitsTheMana replays judged windows with
// Config.DrawFitsMana on and off.
func TestTheNextDrawFitsTheMana(t *testing.T) {
	for _, tc := range []struct{ name, position, on, off string }{
		{"a land is not wanted for a card three mana away", "judged-f26ce41e-1830-s2", "Surveil 2: Swamp to graveyard", "Surveil 2: keep all on top"},
		{"a land is not wanted for a card four mana away", "judged-7adec31c-825-s0", "Surveil 2: Swamp to graveyard", "Surveil 2: keep all on top"},
		{"a land is not wanted with three in hand", "judged-6bf484b6-633-s1", "Surveil 2: Swamp to graveyard", "Surveil 2: keep all on top"},
		{"a rock is not wanted on ten sources", "judged-79991f63-2604-s2", "Surveil 2: Talisman of Hierarchy to graveyard", "Surveil 2: keep all on top"},
		{"a ten-drop on seven sources goes", "judged-81a7b2eb-956-s1", "Surveil 2: Ancient Stone Idol to graveyard", "Surveil 2: keep all on top"},
		{"two lands dig past two big spells", "judged-bdb7bd48-426-s3", "Scry 2: bottom all", "Scry 2: keep all on top"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.Open("../suite/testdata/strength/" + tc.position + ".json.gz")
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
			for _, on := range []bool{true, false} {
				cfg, want := DefaultConfig(), tc.on
				if !on {
					cfg.DrawFitsMana, want = false, tc.off
					// The recorded moves don't hold #9141's reordered
					// keeps, which ScryKeepsByRank prices them against.
					cfg.ScryKeepsByRank = false
				}
				d, err := NewWithConfig(cfg).Decide(context.Background(), pos.Input)
				if err != nil {
					t.Fatal(err)
				}
				if got := pos.Input.Moves[d.Index].Label; got != want {
					t.Errorf("DrawFitsMana %v: chose %q, want %q", on, got, want)
				}
			}
		})
	}
}

// TestDrawFitKeepsWantedDraws pins the other side: what the bot still
// wants keeps its price.
func TestDrawFitKeepsWantedDraws(t *testing.T) {
	cfg := DefaultConfig()
	board := func(lands int, hand ...protocol.CardView) *state {
		st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{}}
		st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}}}
		st.seat = &st.view.Seats[0]
		st.seat.Hand.Cards = hand
		for i := range lands {
			id := string(rune('a' + i))
			st.bf[id] = &protocol.CardView{InstanceID: id, Name: "Swamp", Owner: "me", Controller: "me", TypeLine: "Basic Land — Swamp"}
		}
		return st
	}
	land := protocol.CardView{InstanceID: "land", Name: "Swamp", Owner: "me", TypeLine: "Basic Land — Swamp"}
	spell := func(id, cost string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: "Spell", Owner: "me", TypeLine: "Sorcery", ManaCost: cost}
	}
	rock := protocol.CardView{InstanceID: "rock", Name: "Arcane Signet", Owner: "me", TypeLine: "Artifact", ManaCost: "{2}",
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{B}"}}}
	cycler := spell("cycler", "{9}")
	cycler.Abilities = []string{"cycling"} // all a library card's view says of it
	// A split card's ManaCost joins both halves.
	connive := spell("connive", "{2}{U/B}{U/B}{3}{U}{B}")
	connive.Layout = "split"
	connive.Faces = []protocol.CardFaceView{{Name: "Connive", TypeLine: "Sorcery", ManaCost: "{2}{U/B}{U/B}"}, {Name: "Concoct", TypeLine: "Sorcery", ManaCost: "{3}{U}{B}"}}
	landBack := spell("landback", "{4}{B}{B}{B}")
	landBack.Layout = "modal_dfc"
	landBack.Faces = []protocol.CardFaceView{{TypeLine: "Sorcery", ManaCost: "{4}{B}{B}{B}"}, {TypeLine: "Land"}}
	flips := spell("flips", "{4}{B}{B}{B}")
	flips.Layout = "transform"
	flips.Faces = []protocol.CardFaceView{{TypeLine: "Enchantment", ManaCost: "{4}{B}{B}{B}"}, {TypeLine: "Land"}}

	for _, tc := range []struct {
		name string
		st   *state
		card protocol.CardView
		keep bool
	}{
		{"a land on two sources", board(2), land, true},
		{"a land for a seven-drop on five sources", board(5, spell("x", "{7}")), land, true},
		{"a land for an eight-drop on five sources", board(5, spell("x", "{8}")), land, false},
		{"a land on six sources, nothing to cast", board(6), land, false},
		{"a rock on four sources", board(4), rock, true},
		{"a rock for a seven-drop on five sources", board(5, spell("x", "{7}")), rock, true},
		{"a rock on five sources", board(5), rock, false},
		{"a five-drop on three sources", board(3), spell("y", "{5}"), true},
		{"a six-drop on three sources", board(3), spell("y", "{6}"), false},
		{"a nine-drop that cycles on three sources", board(3), cycler, true},
		{"a split card with a four-mana half on five sources", board(5), connive, true},
		{"a split card with a four-mana half on one source", board(1), connive, false},
		{"a land for the four-mana half of a split card in hand", board(5, connive), land, false},
		{"a seven-drop with a land face on two sources", board(2), landBack, true},
		{"a seven-drop that only transforms into a land", board(2), flips, false},
	} {
		if got := keptOnTop(tc.st, cfg, tc.card); got != tc.keep {
			t.Errorf("%s: kept %v, want %v", tc.name, got, tc.keep)
		}
	}

	// An order of the library's top reads the same price: with two lands
	// out the land goes over the eight-drop.
	st, far := board(2), spell("far", "{8}")
	if l, f := st.drawValue(cfg, &land), st.drawValue(cfg, &far); l <= f {
		t.Errorf("on two lands a land draws at %v and an eight-drop at %v, want the land first", l, f)
	}
}

// keptOnTop reports whether a scry or a surveil would leave c on top.
func keptOnTop(st *state, cfg Config, c protocol.CardView) bool {
	return st.drawValue(cfg, &c) >= cfg.ScryKeep
}
