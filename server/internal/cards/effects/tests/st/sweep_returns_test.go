package testsst

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sweep_returns_test.go is #7682: a sweep declares what it gives the players
// whose permanents it takes. What each card really does is its own test's.

func TestSweepReturnDeclarations(t *testing.T) {
	card := func(s effects.Spec) game.Purpose { return s.Purpose }
	for _, c := range []struct {
		oracle, name string
		of           func(effects.Spec) game.Purpose
		want         game.SweepReturn
	}{
		{"25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", "Oversimplify", card, game.SweepReturn{CreatureTokens: 1, PerPlayer: true, TotalPowerCounters: true}},
		{"5dc34e93-97e3-434b-9f12-f45c6d556f13", "Rampage of the Clans", card, game.SweepReturn{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}},
		{"bca7101b-e74b-42af-ac63-1b3defb4137d", "March of Souls", card, game.SweepReturn{CreatureTokens: 1, TokenPower: 1, TokenToughness: 1, TokenKeywords: "flying"}},
		{"cfd61b53-83c6-4886-8503-ddcb92dc7f85", "Mogg Infestation", card, game.SweepReturn{CreatureTokens: 2, TokenPower: 1, TokenToughness: 1}},
		{"533767ca-7208-4c88-b160-375479b68285", "Fade from History", card, game.SweepReturn{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2, PerPlayer: true}},
		{"b636f17d-b54a-4a72-9a5e-ce13e7b4f00a", "Martyr's Cry", card, game.SweepReturn{Draws: 1}},
		{"2a2ea189-b663-4f4a-bb23-ff7a4af25f71", "Settle the Wreckage", card, game.SweepReturn{Lands: 1}},
		{"6b92a5f4-a241-48c8-9aec-c8e9d5b01fa5", "The Phasing of Zhalfir",
			func(s effects.Spec) game.Purpose { return s.Triggered[len(s.Triggered)-1].Purpose }, game.SweepReturn{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2}},
		{"499a4715-6776-461b-bee4-22ed172d455e", "Winds of Abandon",
			func(s effects.Spec) game.Purpose { return s.AlternativeCosts[0].Purpose }, game.SweepReturn{Lands: 1}},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		if s := c.of(spec).Sweep; s.IsZero() || s.Returns != c.want {
			t.Errorf("%s declares %+v, want a sweep that returns %+v", c.name, s, c.want)
		}
	}
}

func TestSweepReturnGuard(t *testing.T) {
	for _, c := range []struct {
		name string
		r    game.SweepReturn
		want string // "" = accepted
	}{
		{"a printed token", game.SweepReturn{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3, TokenKeywords: "flying"}, ""},
		{"a land", game.SweepReturn{Lands: 1}, ""},
		{"Oversimplify's Fractal", game.SweepReturn{CreatureTokens: 1, PerPlayer: true, TotalPowerCounters: true}, ""},
		{"nothing", game.SweepReturn{PerPlayer: true}, "nothing in it"},
		{"a negative amount", game.SweepReturn{Draws: -1}, "negative"},
		{"a token of no size", game.SweepReturn{CreatureTokens: 1}, "without a printed toughness"},
		{"a size and no token", game.SweepReturn{Draws: 1, TokenPower: 1}, "without a printed toughness"},
		{"counters for each permanent", game.SweepReturn{CreatureTokens: 1, TotalPowerCounters: true}, "TotalPowerCounters without"},
		{"a keyword and no token", game.SweepReturn{Draws: 1, TokenKeywords: "flying"}, "TokenKeywords"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Returns: c.r}}
			msg := effectstest.Refusal(func() { effects.CheckPurpose("Test Card", "card", effects.PurposeOnCard, p) })
			if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
				t.Errorf("refused with %q, want %q", msg, c.want)
			}
		})
	}
}
