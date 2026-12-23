package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// scry_value_test.go pins #3615's scry price (scry_value.go).

// scry builds a scry window over `top`, the bot's lands `bf` and its
// hand, with one answer per subset bottomed, "keep all on top" first.
func scry(t *testing.T, hand []protocol.CardView, bf []protocol.CardView, top ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-scry"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(4, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "scry", Chooser: seatID(0).String(), Count: len(top),
			Reason: "Scry", Options: top,
		}))
	in := input(0, v)
	ids := func(cs ...protocol.CardView) []string {
		out := []string{}
		for _, c := range cs {
			out = append(out, c.InstanceID)
		}
		return out
	}
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"bottom": []string{}, "top_order": ids(top...)}))
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "bottom all", map[string]any{"bottom": ids(top...), "top_order": []string{}}))
	for i := range top {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "bottom "+top[i].Name, map[string]any{"bottom": ids(top[i])}))
	}
	return in
}

func scryLands(n int, opts ...cardOpt) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, land(cardID(100+i), 0, opts...))
	}
	return out
}

// Arena game seed 1000, table A, turn 4: four lands, all tapped for the
// spell that scried. The bot bottomed Infernal Grasp and Rhystic Study.
func TestAScryAfterTappingOutKeepsCheapGoodCards(t *testing.T) {
	grasp := spell(cardID(1), 0, "Infernal Grasp", "{1}{B}")
	study := spell(cardID(2), 0, "Rhystic Study", "{2}{U}")
	study.TypeLine = "Enchantment"
	in := scry(t, nil, scryLands(4, tapped()), grasp, study)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep all on top" {
		t.Errorf("chose %q, want both kept", got)
	}
	off := heuristic.DefaultConfig()
	off.ScryBySources = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "bottom all" {
		t.Errorf("ScryBySources off chose %q, want the old answer", got)
	}
}

// Eight lands out and a hand of cheap spells: a land on top is bottomed,
// tapped out or not.
func TestAScryBottomsALateLand(t *testing.T) {
	hand := []protocol.CardView{spell(cardID(10), 0, "Lightning Bolt", "{R}")}
	in := scry(t, hand, scryLands(8, tapped()), land(cardID(1), 0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "bottom all" {
		t.Errorf("chose %q, want the late land bottomed", got)
	}
	off := heuristic.DefaultConfig()
	off.ScryBySources = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep all on top" {
		t.Errorf("ScryBySources off chose %q, want the old answer", got)
	}
}

// Six Forests out, but an eight-drop in hand: the land is still wanted.
// (#7331: on six Mountains Craterhoof is three green short, out of reach
// of one more land, so LandOnTopByReach bins it there.)
func TestAScryKeepsALandTheHandNeeds(t *testing.T) {
	big := creature(cardID(10), 0, "Craterhoof Behemoth", 5, 5)
	big.ManaCost = "{5}{G}{G}{G}"
	forest := func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Forest", "Basic Land — Forest"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	}
	in := scry(t, []protocol.CardView{big}, scryLands(6, forest), land(cardID(1), 0, forest))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "keep all on top" {
		t.Errorf("chose %q, want the land kept", got)
	}
}
