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

// binned_returns_internal_test.go pins #7331's second pass: a creature a
// free return brings back (binned_returns.go), and an instant as the next
// draw (scry_value.go).

// TestSurveilWindowsOfASecondPass replays the judged windows with each
// one's switch on and off.
func TestSurveilWindowsOfASecondPass(t *testing.T) {
	returns := func(c *Config) { c.BinnedCardsReturn = false }
	for _, tc := range []struct {
		position string
		off      func(*Config)
		want     string
		was      string
	}{
		{"judged-ee4d0c2f-2194-s3", returns, "Surveil 1: all to graveyard", "Surveil 1: keep all on top"},
		{"judged-a55be65c-2266-s3", returns, "Surveil 3: Ancient Stone Idol to graveyard", "Surveil 3: keep all on top"},
		{"judged-447a49fd-2001-s3", returns, "Surveil 3: Sinister Starfish to graveyard", "Surveil 3: keep all on top"},
		{"judged-79629853-941-s0", func(c *Config) { c.BinnedCardReturnsItself = false }, "Surveil 2: Reassembling Skeleton to graveyard", "Surveil 2: keep all on top"},
		{"judged-1ae1fb6d-1552-s3", func(c *Config) { c.DrawKeepsInstants = false }, "Surveil 2: Plains to graveyard", "Surveil 2: all to graveyard"},
	} {
		t.Run(tc.position, func(t *testing.T) {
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
			showDetectiveRow(&pos.Input)
			off := DefaultConfig()
			tc.off(&off)
			for _, run := range []struct {
				name string
				cfg  Config
				want string
			}{{"on", DefaultConfig(), tc.want}, {"off", off, tc.was}} {
				d, err := NewWithConfig(run.cfg).Decide(context.Background(), pos.Input)
				if err != nil {
					t.Fatal(err)
				}
				if got := pos.Input.Moves[d.Index].Label; got != run.want {
					t.Errorf("switch %s: chose %q, want %q", run.name, got, run.want)
				}
			}
		})
	}
}

// showDetectiveRow gives Dogged Detective, among a surveil's cards, the
// enters row the server sends with it. judged-a55be65c-2266-s3 was recorded
// before a surveil's cards carried rows, and without one the Detective
// reads as a plain 2/1 (late_small_body.go, #9162).
func showDetectiveRow(in *aiseat.Input) {
	for i := range in.View.PendingChoices {
		opts := in.View.PendingChoices[i].Options
		for j := range opts {
			if opts[j].Name == "Dogged Detective" && opts[j].AbilityRows == nil {
				opts[j].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Surveil 2"}}
			}
		}
	}
}

func TestBinnedCreatureIsWorthWhatAFreeReturnBringsBack(t *testing.T) {
	creature := func(id, cost string, size int) *protocol.CardView {
		return &protocol.CardView{InstanceID: id, Name: id, Owner: "me", Controller: "me", TypeLine: "Creature — Bear", ManaCost: cost, Power: size, Toughness: size}
	}
	endStep := func(e protocol.TargetPurposeView) protocol.AbilityRowView {
		return protocol.AbilityRowView{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "your_end_step", Targets: &[]protocol.TargetPurposeView{e}}}
	}
	mirko := func() *protocol.CardView {
		c := creature("mirko", "{1}{U}{B}", 5)
		c.AbilityRows = []protocol.AbilityRowView{endStep(protocol.TargetPurposeView{Reanimates: true, LesserPower: true})}
		return c
	}
	meren := func() *protocol.CardView {
		c := creature("meren", "{2}{B}{G}", 3)
		c.AbilityRows = []protocol.AbilityRowView{endStep(protocol.TargetPurposeView{ReturnsWithinExperience: true})}
		return c
	}
	theirs := func(c *protocol.CardView) *protocol.CardView {
		c.Owner, c.Controller = "you", "you"
		return c
	}
	serenade := &protocol.CardView{InstanceID: "serenade", Owner: "me", Controller: "me", TypeLine: "Sorcery", Purpose: &protocol.PurposeView{SurveilsThenReturnsCreature: true}}
	sorcery := &protocol.CardView{InstanceID: "sorcery", Owner: "me", TypeLine: "Sorcery", ManaCost: "{3}"}
	attackRow := mirko()
	attackRow.AbilityRows[0].Purpose.Fires = "self_attacks"

	bear, giant := creature("bear", "{1}{G}", 2), creature("giant", "{5}{G}", 6)
	cfg := DefaultConfig()
	off := cfg
	off.BinnedCardsReturn = false
	for _, tc := range []struct {
		name       string
		permanent  *protocol.CardView
		spell      *protocol.CardView
		experience int
		graveyard  []*protocol.CardView
		binned     []*protocol.CardView
		worth      *protocol.CardView // the creature that comes back, nil for none
	}{
		{name: "no return", binned: []*protocol.CardView{bear}},
		{name: "an end-step return", permanent: mirko(), binned: []*protocol.CardView{bear}, worth: bear},
		{name: "past the return's power", permanent: mirko(), binned: []*protocol.CardView{giant}},
		{name: "an opponent's return", permanent: theirs(mirko()), binned: []*protocol.CardView{bear}},
		{name: "a return on an attack", permanent: attackRow, binned: []*protocol.CardView{bear}},
		{name: "not a creature", permanent: mirko(), binned: []*protocol.CardView{sorcery}},
		{name: "as good a creature already there", permanent: mirko(), graveyard: []*protocol.CardView{creature("old", "{1}{G}", 2)}, binned: []*protocol.CardView{bear}},
		{name: "a better one there it can't return", permanent: mirko(), graveyard: []*protocol.CardView{giant}, binned: []*protocol.CardView{bear}, worth: bear},
		{name: "one return, two creatures", permanent: mirko(), binned: []*protocol.CardView{bear, creature("cub", "{G}", 1)}, worth: bear},
		{name: "within experience", permanent: meren(), experience: 2, binned: []*protocol.CardView{bear}, worth: bear},
		{name: "past experience", permanent: meren(), experience: 1, binned: []*protocol.CardView{bear}},
		{name: "the spell's own return", spell: serenade, binned: []*protocol.CardView{bear, giant}, worth: giant},
		{name: "another spell's surveil", spell: sorcery, binned: []*protocol.CardView{giant}},
	} {
		st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{}, stack: map[string]*protocol.CardView{}}
		st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me", Counters: map[string]int{"experience": tc.experience}}}}
		st.seat = &st.view.Seats[0]
		for _, c := range tc.graveyard {
			st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, *c)
		}
		if tc.permanent != nil {
			st.bf[tc.permanent.InstanceID] = tc.permanent
		}
		source := ""
		if tc.spell != nil {
			source = tc.spell.InstanceID
			st.stack[source] = tc.spell
		}
		p := NewWithConfig(cfg)
		want := 0.0
		if tc.worth != nil {
			want = p.returnedPermanentValue(st, tc.worth)
			if want <= 0 {
				t.Fatalf("%s: the creature is worth %v on the battlefield", tc.name, want)
			}
		}
		if got := p.binnedReturnValue(st, source, tc.binned); got != want {
			t.Errorf("%s: binned for %v, want %v", tc.name, got, want)
		}
		if got := NewWithConfig(off).binnedReturnValue(st, source, tc.binned); got != 0 {
			t.Errorf("%s: with BinnedCardsReturn off, binned for %v, want 0", tc.name, got)
		}
	}
}

// TestDrawKeepsAnInstantItCanCast: a castable instant is worth more than an
// unknown card however little it costs. One the bot can't cast, and a cheap
// sorcery, keep their price.
func TestDrawKeepsAnInstantItCanCast(t *testing.T) {
	cfg := DefaultConfig()
	off := cfg
	off.DrawKeepsInstants = false
	st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{}}
	st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}}}
	st.seat = &st.view.Seats[0]
	for _, id := range []string{"a", "b", "c"} {
		st.bf[id] = &protocol.CardView{InstanceID: id, Name: "Plains", Owner: "me", Controller: "me", TypeLine: "Basic Land — Plains",
			ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{W}"}}}
	}
	for _, tc := range []struct {
		name, typeLine, cost string
		on, off              bool
	}{
		{"a one-mana instant", "Instant", "{W}", true, false},
		{"an instant of another colour", "Instant", "{B}", false, false},
		{"a one-mana sorcery", "Sorcery", "{W}", false, false},
		{"a three-mana instant", "Instant", "{2}{W}", true, true},
	} {
		c := protocol.CardView{InstanceID: "x", Name: "Spell", Owner: "me", TypeLine: tc.typeLine, ManaCost: tc.cost}
		if got := keptOnTop(st, cfg, c); got != tc.on {
			t.Errorf("%s: kept %v, want %v", tc.name, got, tc.on)
		}
		if got := keptOnTop(st, off, c); got != tc.off {
			t.Errorf("%s: with DrawKeepsInstants off kept %v, want %v", tc.name, got, tc.off)
		}
	}
}
