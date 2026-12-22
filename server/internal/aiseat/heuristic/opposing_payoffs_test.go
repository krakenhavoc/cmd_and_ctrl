package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opposing_payoffs_test.go covers Config.PriceOpposingPayoffs (#7211): an
// opposing creature-enter or cast payoff is priced, as a removal target,
// with what it pays its controller.

func noOpposingPayoffs() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOpposingPayoffs = false
	return heuristic.NewWithConfig(c)
}

// purphorosOnTable is Purphoros, God of the Forge below its devotion: a
// noncreature enchantment whose creature-enter payoff deals 2 damage to
// each opponent, as the catalog declares it.
func purphorosOnTable(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := protocol.CardView{
		InstanceID: id, Name: "Purphoros, God of the Forge", Owner: seatID(controller).String(),
		Controller: seatID(controller).String(), TypeLine: "Legendary Enchantment",
		ManaCost: "{3}{R}", Power: 6, Toughness: 5, KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "2 damage to each opponent", Purpose: &protocol.PurposeView{
				CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}},
			{Kind: "static", Label: "Isn't a creature unless your devotion to red is 5 or more."},
		},
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// vindicateWindow is a main phase in which the bot's Vindicate can take
// the given opposing permanents, with nothing else to do.
func vindicateWindow(t *testing.T, board []protocol.CardView, opp1 []seatOpt, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	kill := spell(cardID(1), 0, "Vindicate", "{1}{W}{B}")
	kill.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, append([]seatOpt{withHandCount(3)}, opp1...)...),
		newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(append(lands(3), board...), picks...)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for _, p := range picks {
		moves = append(moves, castMove(t, 0, kill.InstanceID, "Cast Vindicate targeting "+p.Name, cardTarget(p.InstanceID)))
	}
	return input(0, v, moves...)
}

// Vindicate takes Purphoros, which turns each creature its controller
// casts into 2 damage at every opponent, over a 2/3 with an undeclared
// trigger beside it. Off, the God is priced as a 4-mana enchantment.
func TestRemovalCountsAnOpposingPurphoros(t *testing.T) {
	in := vindicateWindow(t, nil, nil, purphorosOnTable(cardID(40), 1), pingerOnTable(cardID(31), 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Vindicate targeting Purphoros, God of the Forge" {
		t.Errorf("chose %q, want Purphoros", got)
	}
	if got := chose(t, in, decide(t, noOpposingPayoffs(), in)); got == "Cast Vindicate targeting Purphoros, God of the Forge" {
		t.Errorf("with PriceOpposingPayoffs off it chose %q; the test no longer shows the difference", got)
	}
}

// A cast payoff counts too: Guttersnipe's 2 damage to each opponent per
// instant or sorcery puts it over a vanilla body one point bigger.
func TestRemovalCountsAnOpposingGuttersnipe(t *testing.T) {
	snipe := creature(cardID(41), 1, "Guttersnipe", 2, 2)
	snipe.ManaCost = "{2}{R}"
	snipe.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "instant_or_sorcery", DamageEachOpponent: 2}}}}
	bear := creature(cardID(31), 1, "Grizzly Bears", 3, 3)
	in := vindicateWindow(t, nil, nil, snipe, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Vindicate targeting Guttersnipe" {
		t.Errorf("chose %q, want Guttersnipe", got)
	}
	if got := chose(t, in, decide(t, noOpposingPayoffs(), in)); got == "Cast Vindicate targeting Guttersnipe" {
		t.Errorf("with PriceOpposingPayoffs off it chose %q; the test no longer shows the difference", got)
	}
}

// The payoff is an opponent's only: the bot's own Purphoros is no target.
func TestOpposingPayoffIsNotOurOwn(t *testing.T) {
	bear := creature(cardID(31), 1, "Grizzly Bears", 2, 2)
	in := vindicateWindow(t, nil, nil, purphorosOnTable(cardID(40), 0), bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Vindicate targeting Purphoros, God of the Forge" {
		t.Errorf("chose %q, its own Purphoros", got)
	}
}
