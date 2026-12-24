package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_payoff_payment_test.go is #7654 (Config.PlanCastPayoffsFirst): a
// permanent that pays on each spell cast goes down before the plan's
// spells it pays on.

// payoffBoard has a 2/2 for {2}{R} that pays on the spells `pays` names
// and a two-card draw sorcery for {R}, over the lands given.
func payoffBoard(t *testing.T, pays string, lands ...protocol.CardView) aiseat.Input {
	t.Helper()
	snipe := creature(cardID(11), 0, "Payoff", 2, 2, withCost("{2}{R}"))
	snipe.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: pays, DamageEachOpponent: 2}}}}
	if pays == "none" {
		snipe.AbilityRows = nil
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(snipe, sorcery(cardID(10), 0, "Draw", "{R}", &protocol.PurposeView{Draws: 2, Discards: 1}))), newSeat(1)},
		withTurn(8, 0, "precombat_main"),
		withBattlefield(lands...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(10), "Cast Draw", "{R}"),
		stampedCast(t, cardID(11), "Cast Payoff", "{2}{R}"),
	)
}

func payoffMountain(i int) protocol.CardView {
	return basicLand(cardID(i), "Mountain", "Mountain", "{R}")
}

func TestCastPayoffGoesBeforeTheSpellItPaysOn(t *testing.T) {
	// The last board is the judged one's mana: the plan's worst case pays
	// the payoff with both red sources, and only the bot's own payment
	// (KeepManaSources) keeps one for the draw.
	dual := basicLand(cardID(3), "Volcanic Island", "Island Mountain", "{U|R}")
	tri := basicLand(cardID(4), "Tri-land", "Tri-land", "{W|U|B}")
	for name, lands := range map[string][]protocol.CardView{
		"four mountains": {payoffMountain(1), payoffMountain(2), payoffMountain(3), payoffMountain(4)},
		"scarce red":     {payoffMountain(1), planIsland(cardID(2)), dual, tri},
	} {
		in := payoffBoard(t, "instant_or_sorcery", lands...)
		off := decideWith(t, in, func(c *heuristic.Config) { c.PlanCastPayoffsFirst = false })
		if got := moveLabel(in, off); got != "Cast Draw" {
			t.Fatalf("%s: with PlanCastPayoffsFirst off the bot makes %q (%s); this board no longer shows the problem", name, got, off.Reason)
		}
		on := decideWith(t, in, nil)
		if got := moveLabel(in, on); got != "Cast Payoff" {
			t.Errorf("%s: the bot makes %q (%s), want the payoff first", name, got, on.Reason)
		}
	}
}

// TestCastPayoffKeepsThePlansOrder: the draw still goes first when no
// row of the permanent pays on it.
func TestCastPayoffKeepsThePlansOrder(t *testing.T) {
	four := []protocol.CardView{payoffMountain(1), payoffMountain(2), payoffMountain(3), payoffMountain(4)}
	costly := payoffBoard(t, "", four...)
	costly.View.Seats[0].Hand.Cards[0].AbilityRows[0].Purpose.CastPayoff.MinManaValue = 5
	for name, in := range map[string]aiseat.Input{
		"no payoff row":      payoffBoard(t, "none", four...),
		"pays on big spells": costly,
	} {
		if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Draw" {
			t.Errorf("%s: the bot makes %q (%s), want the draw first", name, moveLabel(in, d), d.Reason)
		}
	}
}

// TestCastPayoffPaymentKeepsTheDrawsRed: the scarce-red order above rests
// on the bot keeping a red source while it pays for the payoff, so with
// KeepManaSources off the draw goes first.
func TestCastPayoffPaymentKeepsTheDrawsRed(t *testing.T) {
	in := payoffBoard(t, "instant_or_sorcery", payoffMountain(1), planIsland(cardID(2)),
		basicLand(cardID(3), "Volcanic Island", "Island Mountain", "{U|R}"), basicLand(cardID(4), "Tri-land", "Tri-land", "{W|U|B}"))
	keep := heuristic.New().ManaKeep(in)
	price := func(id string) float64 {
		return keep(legal.ManaKeepCast{Spell: uuid.MustParse(cardID(11)), Mana: "{2}{R}"}, legal.TargetCandidate{ID: uuid.MustParse(id)})
	}
	if red, blue := price(cardID(1)), price(cardID(2)); red <= blue {
		t.Errorf("keeping the Mountain is priced %.2f, the Island %.2f: the draw's red would be spent", red, blue)
	}
	d := decideWith(t, in, func(c *heuristic.Config) { c.KeepManaSources = false })
	if got := moveLabel(in, d); got != "Cast Draw" {
		t.Errorf("with KeepManaSources off the bot makes %q (%s), want the draw first", got, d.Reason)
	}
}
