package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_return_test.go — #7150, Config.LandReturnPayoffs (land_return.go):
// judged-a633f804-1159-s3 played Tainted Wood and never returned a Forest
// and two Swamps with Aftermath Analyst, Titania and Pitiless Plunderer out.

const landReturnLabel = "{3}{G}, Sacrifice this creature: Return all land cards from your graveyard to the battlefield tapped."

func landReturner() protocol.CardView {
	c := creature(cardID(1), 0, "Aftermath Analyst", 1, 3)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: landReturnLabel, ManaCost: "{3}{G}", SacrificeSelf: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, LandsFromGraveyard: true}}}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Mill three cards"}, {Kind: "activated", Label: landReturnLabel}}
	return c
}

// forestTokenMaker pays a token for each Forest that enters (Titania).
func forestTokenMaker() protocol.CardView {
	return withLandfallPayoff(creature(cardID(2), 0, "Titania, Nature's Force", 6, 6, tapped()), protocol.LandfallPayoffView{Tokens: 1, LandSubtype: "Forest"})
}

// treasureOnDeath makes a Treasure when another creature dies.
func treasureOnDeath() protocol.CardView {
	c := creature(cardID(3), 0, "Pitiless Plunderer", 1, 4, tapped())
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure",
		Purpose: &protocol.PurposeView{Tokens: 1, DeathPayoff: true, DeathPayoffOthersOnly: true}}}
	return c
}

// landReturnBoard is seat 0's precombat main with `lands` lands, a land to
// play and a {2}{R} spell in hand, and the Analyst's row on offer.
func landReturnBoard(t *testing.T, lands int, grave []protocol.CardView, more ...protocol.CardView) aiseat.Input {
	t.Helper()
	drop, relic := land(cardID(30), 0), rock(cardID(31), 0, "Relic", "{3}")
	bf := append(append(manaLands(lands, 0, 100), landReturner()), more...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(drop, relic), withGraveyard(grave...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"), withUpcoming("begin_combat", "declare_attackers", "postcombat_main", "end"))
	cast := castMove(t, 0, relic.InstanceID, "Cast Relic")
	cast.Cost = &legal.MoveCost{Mana: "{3}"}
	return input(0, v, passMove(0), landMove(t, 0, drop.InstanceID), cast, activateMove(t, 0, cardID(1), landReturnLabel, nil))
}

func TestGraveyardLandsComeBackBeforeTheLandDrop(t *testing.T) {
	three := append(forests(1, 60), swamps(2, 61)...)
	off := withConfig(func(c *heuristic.Config) { c.LandReturnPayoffs = false })
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		lands  int
		grave  []protocol.CardView
		want   string
	}{
		{"a Forest and two Swamps", heuristic.New(), 8, three, landReturnLabel},
		{"switch off", off, 8, three, "Play Mountain"},
		{"baseline", baseline(), 8, three, "Play Mountain"},
		{"no land in the graveyard", heuristic.New(), 8, nil, "Play Mountain"},
		{"one land is not worth the body", heuristic.New(), 8, swamps(1, 61), "Play Mountain"},
		{"it would take the spell's mana", heuristic.New(), 4, three, "Play Mountain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := landReturnBoard(t, tc.lands, tc.grave, forestTokenMaker(), treasureOnDeath())
			d := decide(t, tc.policy, in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.want)
			}
		})
	}
}

// The price names each returned land: a Forest pays Titania in full and a
// Swamp nothing, and a death payoff is paid once for the source.
func TestLandReturnCountsItsPayoffs(t *testing.T) {
	price := func(grave []protocol.CardView, more ...protocol.CardView) float64 {
		return rankValue(t, heuristic.New(), landReturnBoard(t, 8, grave, more...), landReturnLabel)
	}
	near := func(a, b float64) bool { return a-b < 0.001 && b-a < 0.001 }
	cfg := heuristic.DefaultConfig()
	forest, swamp := forests(1, 60), swamps(1, 60)
	if got := price(swamp, forestTokenMaker()) - price(swamp); !near(got, 0) {
		t.Errorf("a Swamp pays Titania %.2f, want nothing", got)
	}
	if got := price(forest, forestTokenMaker()) - price(forest); !near(got, cfg.TokenWeight) {
		t.Errorf("a Forest pays Titania %.2f, want a token (%.2f)", got, cfg.TokenWeight)
	}
	if got := price(swamp, treasureOnDeath()) - price(swamp); !near(got, cfg.DeathPayoff) {
		t.Errorf("the source's death pays %.2f, want one death payoff (%.2f)", got, cfg.DeathPayoff)
	}
}
