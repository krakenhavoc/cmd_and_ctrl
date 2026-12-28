package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// binned_self_return_internal_test.go pins #7331's
// Config.BinnedCardReturnsItself: what a surveil gives a card that returns
// itself from the graveyard, and when it gives nothing.

// surveilTable is a bot with the named basic lands out, each making its
// colour.
func surveilTable(cfg Config, basics ...string) *state {
	st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{}, stack: map[string]*protocol.CardView{}, myEval: &SeatEval{Life: 40}}
	st.view = &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me", Life: 40}}}
	st.seat = &st.view.Seats[0]
	for i, mana := range basics {
		id := string(rune('a' + i))
		st.bf[id] = &protocol.CardView{InstanceID: id, Owner: "me", Controller: "me", TypeLine: "Basic Land", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: mana}}}
	}
	return st
}

// selfReturner is a creature of the bot's that returns itself for r.
func selfReturner(id string, size int, r *protocol.SelfReturnView) *protocol.CardView {
	c := &protocol.CardView{InstanceID: id, Name: id, Owner: "me", Controller: "me", KnownByYou: true, TypeLine: "Creature — Skeleton", ManaCost: "{1}{B}", Power: size, Toughness: size}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Purpose: &protocol.PurposeView{SelfReturn: r}}}
	return c
}

func TestBinnedCardThatReturnsItself(t *testing.T) {
	cfg := DefaultConfig()
	off := cfg
	off.BinnedCardReturnsItself = false
	swamps := []string{"{B}", "{B}"}
	paid := &protocol.SelfReturnView{To: "battlefield", Mana: "{1}{B}"}
	skeleton, twin := selfReturner("skeleton", 1, paid), selfReturner("twin", 1, paid)
	free := selfReturner("free", 1, &protocol.SelfReturnView{To: "battlefield"})
	forLife := selfReturner("for life", 1, &protocol.SelfReturnView{To: "hand", Life: 3})
	otherCost := selfReturner("other cost", 1, nil) // its row wants more than it names, so it declares no return
	land := selfReturner("land", 0, paid)
	land.TypeLine, land.ManaCost = "Land", ""
	hate := func(controller, whose string) *protocol.CardView {
		return &protocol.CardView{InstanceID: "hate", Owner: controller, Controller: controller, TypeLine: "Enchantment",
			AbilityRows: []protocol.AbilityRowView{{Kind: "static", StopsDeaths: &protocol.DeathStopView{Whose: whose}}}}
	}
	for _, tc := range []struct {
		name      string
		mana      []string
		hand      []protocol.CardView
		life      int
		graveyard []*protocol.CardView
		permanent *protocol.CardView
		binned    []*protocol.CardView
		credited  []*protocol.CardView
	}{
		{name: "a return it can pay", mana: swamps, binned: []*protocol.CardView{skeleton}, credited: []*protocol.CardView{skeleton}},
		{name: "one mana short", mana: []string{"{B}"}, binned: []*protocol.CardView{skeleton}},
		{name: "a land in hand makes it up", mana: []string{"{B}"}, hand: []protocol.CardView{{InstanceID: "h", TypeLine: "Basic Land", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}}}, binned: []*protocol.CardView{skeleton}, credited: []*protocol.CardView{skeleton}},
		{name: "without the colour", mana: []string{"{G}", "{G}", "{G}"}, binned: []*protocol.CardView{skeleton}},
		{name: "a return that wants another cost", mana: swamps, binned: []*protocol.CardView{otherCost}},
		{name: "a land", mana: swamps, binned: []*protocol.CardView{land}},
		{name: "life it has", life: 4, binned: []*protocol.CardView{forLife}, credited: []*protocol.CardView{forLife}},
		{name: "the last of its life", life: 3, binned: []*protocol.CardView{forLife}},
		{name: "Rest in Peace", mana: swamps, permanent: hate("you", "all"), binned: []*protocol.CardView{skeleton}},
		{name: "an opponent's Leyline of the Void", mana: swamps, permanent: hate("you", "opponents"), binned: []*protocol.CardView{skeleton}},
		{name: "its own Leyline of the Void", mana: swamps, permanent: hate("me", "opponents"), binned: []*protocol.CardView{skeleton}, credited: []*protocol.CardView{skeleton}},
		{name: "the mana is the first one's", mana: swamps, graveyard: []*protocol.CardView{twin}, binned: []*protocol.CardView{skeleton}},
		{name: "mana for both", mana: []string{"{B}", "{B}", "{B}", "{B}"}, graveyard: []*protocol.CardView{twin}, binned: []*protocol.CardView{skeleton}, credited: []*protocol.CardView{skeleton}},
		{name: "two binned, mana for one", mana: swamps, binned: []*protocol.CardView{skeleton, twin}, credited: []*protocol.CardView{skeleton}},
		{name: "a free return beside a paid one", mana: swamps, graveyard: []*protocol.CardView{twin}, binned: []*protocol.CardView{free}, credited: []*protocol.CardView{free}},
	} {
		st := surveilTable(cfg, tc.mana...)
		st.seat.Hand.Cards = tc.hand
		if tc.life > 0 {
			st.myEval.Life, st.seat.Life = tc.life, tc.life
		}
		for _, c := range tc.graveyard {
			st.seat.Graveyard.Cards = append(st.seat.Graveyard.Cards, *c)
		}
		if tc.permanent != nil {
			st.bf[tc.permanent.InstanceID] = tc.permanent
		}
		want := 0.0
		for _, c := range tc.credited {
			d := st.drawValue(cfg, withoutRows(c))
			if d <= 0 {
				t.Fatalf("%s: %s is worth %v as a draw", tc.name, c.Name, d)
			}
			want += cfg.FuelRecast * d
		}
		if got := NewWithConfig(cfg).binnedCardsValue(st, "", tc.binned); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: binned for %v, want %v", tc.name, got, want)
		}
		if got := NewWithConfig(off).binnedCardsValue(st, "", tc.binned); got != 0 {
			t.Errorf("%s: with the switch off, binned for %v, want 0", tc.name, got)
		}
	}
}

// TestBinnedCardComesBackOnce: a card Mirko would return for nothing isn't
// credited again for the return it can pay for itself, and a second card is.
func TestBinnedCardComesBackOnce(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	st := surveilTable(cfg, "{B}", "{B}")
	st.bf["mirko"] = &protocol.CardView{InstanceID: "mirko", Owner: "me", Controller: "me", TypeLine: "Creature — Vampire", Power: 5, Toughness: 5,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "your_end_step", Targets: &[]protocol.TargetPurposeView{{Reanimates: true, LesserPower: true}}}}}}
	skeleton := selfReturner("skeleton", 1, &protocol.SelfReturnView{To: "battlefield", Mana: "{1}{B}"})
	bear := &protocol.CardView{InstanceID: "bear", Name: "bear", Owner: "me", Controller: "me", KnownByYou: true, TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}

	free := p.returnedPermanentValue(st, withoutRows(skeleton))
	own := cfg.FuelRecast * st.drawValue(cfg, withoutRows(skeleton))
	if got, want := p.binnedCardsValue(st, "", []*protocol.CardView{skeleton}), max(free, own); math.Abs(got-want) > 1e-9 {
		t.Errorf("the Skeleton alone: %v, want the larger return, %v", got, want)
	}
	if got, want := p.binnedCardsValue(st, "", []*protocol.CardView{bear, skeleton}), p.returnedPermanentValue(st, bear)+own; math.Abs(got-want) > 1e-9 {
		t.Errorf("with a Bear for Mirko: %v, want both returns, %v", got, want)
	}
}

// TestSurveilKeepsAStrongDrawThatReturnsItself: the graveyard keeps only
// part of the card, so one worth well over an unknown card stays on top.
func TestSurveilKeepsAStrongDrawThatReturnsItself(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	st := surveilTable(cfg, "{B}", "{B}")
	r := &protocol.SelfReturnView{To: "battlefield", Mana: "{1}{B}"}
	bins := func(c *protocol.CardView) float64 {
		return st.surveilValue(cfg, []string{c.InstanceID}, func(string) *protocol.CardView { return withoutRows(c) }, false) + p.binnedCardsValue(st, "", []*protocol.CardView{c})
	}
	if v := bins(selfReturner("skeleton", 1, r)); v <= 0 {
		t.Errorf("a 1/1 that returns itself is worth %v in the graveyard, want it binned", v)
	}
	if v := bins(selfReturner("giant", 5, r)); v >= 0 {
		t.Errorf("a 5/5 for two mana is worth %v in the graveyard, want it kept", v)
	}
}
