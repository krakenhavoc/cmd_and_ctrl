package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_gains_test.go is Config.DiscardSeesGains (discard_gains.go,
// #7242). The judged windows are in suite/issue7242_discard_test.go; these
// are the limits: a reanimation the bot can't use, a permanent that exiles
// the discard, and Currency Converter's question.

func missesGains() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DiscardSeesGains = false
	return c
}

func reanimation(id, cost string) protocol.CardView {
	c := spell(id, 0, "Persist", cost)
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}
	return c
}

// discardExiler is a permanent whose trigger exiles seat 0's discards.
func discardExiler(id, how string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Exiler", TypeLine: "Artifact", KnownByYou: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{ExilesDiscard: how}}}}
}

// fattyDiscard is seat 0 with `lands` lands discarding an 8/8, a cheap
// spell or a reanimation that costs `cost`.
func fattyDiscard(t *testing.T, lands int, cost string, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	fatty := creature(cardID(1), 0, "Fatty", 8, 8)
	fatty.ManaCost = "{6}{B}"
	in := ownDiscard(t, 40, lands, fatty, spell(cardID(2), 0, "Opt", "{U}"), reanimation(cardID(3), cost))
	in.View.Seats[0].HandFromGraveyard = []protocol.HandFromGraveyardView{{Card: cardID(1), ReturnedBy: []string{cardID(3)}}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, extra...)
	return in
}

func TestDiscardPitchesTheCreatureItCanReanimate(t *testing.T) {
	in := fattyDiscard(t, 4, "{1}{B}")
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(missesGains()), in)); got == "discard Fatty" {
		t.Fatalf("DiscardSeesGains off chose %q too: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Fatty" {
		t.Errorf("chose %q, want the 8/8 the reanimation returns", got)
	}
}

func TestDiscardKeepsTheCreatureItCannotReanimate(t *testing.T) {
	better := graveyardCardView(cardID(50), 0, "Fattier", "Creature — Wurm", "{8}")
	better.Power, better.Toughness = 12, 12
	already := fattyDiscard(t, 4, "{1}{B}")
	withGraveyardCards(better)(&already.View.Seats[0])
	already.View.Seats[0].Hand.Cards[2].LegalTargets = &protocol.LegalTargetsView{Cards: []string{cardID(50)}}
	for name, in := range map[string]aiseat.Input{
		"the reanimation costs too much":    fattyDiscard(t, 4, "{8}{B}"),
		"the discard is exiled":             fattyDiscard(t, 4, "{1}{B}", discardExiler(cardID(60), "always")),
		"a better body is in the graveyard": already,
	} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == "discard Fatty" {
			t.Errorf("%s: discarded the 8/8", name)
		}
	}
}

// "You may exile that card from your graveyard": no for the creature the
// reanimation in hand returns, yes for a card nothing returns.
func TestMayExileTheDiscardKeepsTheReanimationTarget(t *testing.T) {
	ask := func(cfg heuristic.Config, targets ...string) string {
		fatty := graveyardCardView(cardID(1), 0, "Fatty", "Creature — Wurm", "{6}{B}")
		fatty.Power, fatty.Toughness = 8, 8
		re := reanimation(cardID(3), "{1}{B}")
		re.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: targets}
		v := newView([]protocol.PlayerView{newSeat(0, withHand(re), withGraveyardCards(fatty)), newSeat(1)},
			withBattlefield(append(manaLandsAnyColour(4), discardExiler(cardID(60), "may"))...),
			withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{ID: mayChoiceID, Kind: "trigger_prompt", Chooser: seatID(0).String(),
				Source: cardID(60), Reason: "exile that card from your graveyard?", Subject: &fatty}))
		in := input(0, v,
			choiceMove(t, 0, mayChoiceID, "no", map[string]any{"apply": false}),
			choiceMove(t, 0, mayChoiceID, "yes", map[string]any{"apply": true}))
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := ask(missesGains(), cardID(1)); got != "yes" {
		t.Fatalf("DiscardSeesGains off: %q, want the old yes", got)
	}
	if got := ask(heuristic.DefaultConfig(), cardID(1)); got != "no" {
		t.Errorf("the reanimation's target: %q, want no", got)
	}
	if got := ask(heuristic.DefaultConfig()); got != "yes" {
		t.Errorf("a card nothing returns: %q, want yes", got)
	}
}

func manaLandsAnyColour(n int) []protocol.CardView {
	bf := manaLands(n, 0, 100)
	for i := range bf {
		bf[i].ManaAbilities[0].Produced = "{W|U|B|R|G}"
	}
	return bf
}
