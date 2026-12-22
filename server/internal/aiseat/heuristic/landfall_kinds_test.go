package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_kinds_test.go — #7135, Config.LandfallPayoffKinds
// (landfall_kinds.go): lands7's audit judged the land played before
// Mossborn Hydra (142413, round 9), Seer's Sundial (143003, round 11) and
// Titania, Nature's Force (142911, round 8) a clear mistake. Their rows now
// declare doubles_counters, cost and land_subtype.

var kindsOff = withConfig(func(c *heuristic.Config) { c.LandfallPayoffKinds = false })

// payoffBeforeThisLand is payoffBeforeLand with `drop` as the land in
// hand.
func payoffBeforeThisLand(t *testing.T, lands int, drop, payoff protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(drop, payoff)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(9, 0, "precombat_main"),
	)
	cast := castMove(t, 0, payoff.InstanceID, "Cast "+payoff.Name)
	cast.Cost = &legal.MoveCost{Mana: payoff.ManaCost}
	return input(0, v, passMove(0), landMove(t, 0, drop.InstanceID), cast)
}

func mossbornHydra() protocol.CardView {
	c := creature(cardID(22), 0, "Mossborn Hydra", 0, 0)
	c.TypeLine, c.ManaCost = "Creature — Elemental Hydra", "{2}{G}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{DoublesCounters: true})
}

func seersSundial() protocol.CardView {
	c := creature(cardID(22), 0, "Seer's Sundial", 0, 0)
	c.TypeLine, c.ManaCost = "Artifact", "{4}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{Draws: 1, Cost: 2})
}

func titania() protocol.CardView {
	c := creature(cardID(22), 0, "Titania, Nature's Force", 6, 6)
	c.TypeLine, c.ManaCost = "Legendary Creature — Elemental", "{2}{G}{G}{G}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{Tokens: 1, LandSubtype: "Forest"})
}

func wantFirst(t *testing.T, pol *heuristic.Policy, in aiseat.Input, want string) {
	t.Helper()
	d := decide(t, pol, in)
	if got := chose(t, in, d); got != want {
		t.Errorf("chose %q (%s); want %q", got, d.Reason, want)
	}
}

func wantLand(t *testing.T, pol *heuristic.Policy, in aiseat.Input, why string) {
	t.Helper()
	d := decide(t, pol, in)
	if in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("chose %q (%s); want the land first: %s", chose(t, in, d), d.Reason, why)
	}
}

func TestMossbornHydraIsCastBeforeTheLand(t *testing.T) {
	in := payoffBeforeThisLand(t, 4, forest(cardID(30)), mossbornHydra())
	wantLand(t, kindsOff, in, "the back-out reads no landfall row on the Hydra")
	wantFirst(t, heuristic.New(), in, "Cast Mossborn Hydra")
}

func TestSeersSundialIsCastBeforeTheLandWhenTheDrawIsPaid(t *testing.T) {
	// Six lands and the drop: the Sundial's four leaves three, {2} for
	// the draw.
	in := payoffBeforeThisLand(t, 6, forest(cardID(30)), seersSundial())
	wantLand(t, kindsOff, in, "the back-out reads no landfall row on the Sundial")
	wantFirst(t, heuristic.New(), in, "Cast Seer's Sundial")
}

func TestSeersSundialWaitsWhenTheDrawCannotBePaid(t *testing.T) {
	// Four lands and the drop: one mana left, short of the {2}.
	in := payoffBeforeThisLand(t, 4, forest(cardID(30)), seersSundial())
	wantLand(t, heuristic.New(), in, "the land's trigger could not pay the Sundial's {2}")
}

func TestTitaniaIsCastBeforeAForest(t *testing.T) {
	in := payoffBeforeThisLand(t, 5, forest(cardID(30)), titania())
	wantLand(t, kindsOff, in, "the back-out reads no landfall row on Titania")
	wantFirst(t, heuristic.New(), in, "Cast Titania, Nature's Force")
}

func TestTitaniaWaitsForAMountain(t *testing.T) {
	in := payoffBeforeThisLand(t, 5, land(cardID(30), 0), titania())
	wantLand(t, heuristic.New(), in, "a Mountain makes no Elemental")
}
