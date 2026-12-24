package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_lockout_test.go pins Config.PriceCastLockout (#7643): Conduit of
// Worlds' graveyard cast bars the bot's other spells this turn, so it costs
// the best one it could cast instead.

const conduitText = "{T}: Choose target nonland permanent card in your graveyard. If you haven't cast a spell this turn, you may cast that card. If you do, "

// conduitOffer is the offer to cast a 1/1 from the graveyard, with n
// untapped lands and a 5/5 for {4}{G} in hand. rowText is the source's.
func conduitOffer(t *testing.T, cfg heuristic.Config, n int, rowText string) string {
	t.Helper()
	const choiceID = "00000000-0000-4000-8000-000000000043"
	dryad := creature(cardID(60), 0, "Dryad", 1, 1)
	dryad.ManaCost = "{G}"
	wurm := creature(cardID(61), 0, "Wurm", 5, 5)
	wurm.ManaCost = "{4}{G}"
	conduit := creature(cardID(62), 0, "Conduit", 0, 0)
	conduit.TypeLine, conduit.ManaCost, conduit.Tapped = "Artifact", "{2}{G}{G}", true
	conduit.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: rowText}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wurm), withGraveyard(dryad)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{conduit}, forests(n, 100)...)...),
		withTurn(7, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "resolution_cast", Chooser: seatID(0).String(),
			Source: conduit.InstanceID, Options: []protocol.CardView{dryad}}))
	cast := castMove(t, 0, dryad.InstanceID, "cast")
	cast.ResolutionCast = choiceID
	cast.Params = mustJSON(t, map[string]any{"instance_id": dryad.InstanceID, "from_zone": "graveyard", "resolution_cast": choiceID})
	decline := choiceMove(t, 0, choiceID, "don't cast", map[string]any{})
	decline.AlwaysLegal, decline.ResolutionCast = true, choiceID
	in := input(0, v, cast, decline)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestCastLockoutCostsTheSpellItBars(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceCastLockout = false
	bars := conduitText + heuristic.CastLockoutText + "."
	for _, tc := range []struct {
		name string
		cfg  heuristic.Config
		n    int
		text string
		want string
	}{
		{"the Wurm is castable", heuristic.DefaultConfig(), 5, bars, "don't cast"},
		{"switch off", off, 5, bars, "cast"},
		{"no mana for the Wurm", heuristic.DefaultConfig(), 3, bars, "cast"},
		{"an offer that bars nothing", heuristic.DefaultConfig(), 5, "{T}: You may cast target card from your graveyard.", "cast"},
	} {
		if got := conduitOffer(t, tc.cfg, tc.n, tc.text); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
	if heuristic.BaselineConfig().PriceCastLockout || !heuristic.DefaultConfig().PriceCastLockout {
		t.Error("want PriceCastLockout on in DefaultConfig and off in BaselineConfig")
	}
}
