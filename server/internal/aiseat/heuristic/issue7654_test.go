package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7654_test.go pins #7654's three switches: PriceTokenDoublers
// (token_doubling.go), PriceFirstMainRows (first_main_rows.go) and
// PriceEnterSteals (enter_steal.go).

func TestIssue7654Switches(t *testing.T) {
	d, b := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !d.PriceTokenDoublers || !d.PriceFirstMainRows || !d.PriceEnterSteals {
		t.Error("want the three #7654 switches on in DefaultConfig")
	}
	if b.PriceTokenDoublers || b.PriceFirstMainRows || b.PriceEnterSteals {
		t.Error("want the three #7654 switches off in BaselineConfig")
	}
}

func parallelLives(id string) protocol.CardView {
	c := engineCard(id, "Parallel Lives", "{3}{G}")
	c.Purpose = &protocol.PurposeView{DoublesTokens: true}
	return c
}

func TestTokenDoublerIsPricedByTheTokensExpected(t *testing.T) {
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceTokenDoublers = false
	price := func(cfg heuristic.Config, bf ...protocol.CardView) float64 {
		return engineRank(t, cfg, []protocol.CardView{parallelLives(cardID(1))}, bf...)[0]
	}
	bare := price(off)
	if got := price(on); !nearly(got, bare) {
		t.Errorf("a doubler with nothing to double is %.3f, want the bare %.3f", got, bare)
	}
	one := price(on, thopterSpyNetwork(cardID(2))) - price(off, thopterSpyNetwork(cardID(2)))
	if one <= 0 {
		t.Fatalf("a doubler with a Thopter each upkeep adds %.3f, want more than nothing", one)
	}
	two := price(on, thopterSpyNetwork(cardID(2)), parallelLives(cardID(3))) - price(off, thopterSpyNetwork(cardID(2)), parallelLives(cardID(3)))
	if !nearly(two, 2*one) {
		t.Errorf("a second doubler adds %.3f, want twice the first's %.3f", two, one)
	}
}

// A token maker in hand counts once the bot's sources pay for it.
func TestTokenDoublerCountsTheHandsTokens(t *testing.T) {
	price := func(cost string) float64 {
		maker := spell(cardID(2), 0, "Token Maker", cost)
		maker.Purpose = &protocol.PurposeView{Tokens: 3, CreatureTokens: 3}
		return engineRank(t, heuristic.DefaultConfig(), []protocol.CardView{parallelLives(cardID(1)), maker})[0]
	}
	if cheap, dear := price("{3}{W}"), price("{8}{W}"); cheap <= dear {
		t.Errorf("with a castable token maker the doubler is %.3f, %.3f with one out of reach: want it higher", cheap, dear)
	}
}

func TestFirstMainRowIsPricedAsAnEngineLessItsLife(t *testing.T) {
	price := func(cfg heuristic.Config, lose int) float64 {
		c := engineCard(cardID(1), "Black Market Connections", "{2}{B}")
		c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "your_first_main", Draws: 1, ControllerLosesLife: lose})}
		return engineRank(t, cfg, []protocol.CardView{c})[0]
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceFirstMainRows = false
	bare, free, paid, ruinous := price(off, 0), price(on, 0), price(on, 2), price(on, 39)
	if !nearly(free-bare, 2*on.Weights.Hand) {
		t.Errorf("a card each first main adds %.3f, want two cards' %.3f", free-bare, 2*on.Weights.Hand)
	}
	if paid >= free || paid <= bare {
		t.Errorf("at 2 life a firing it is %.3f, want between %.3f and %.3f", paid, bare, free)
	}
	if !nearly(ruinous, bare) {
		t.Errorf("at 39 life a firing it is %.3f, want the bare %.3f: its controller may choose less", ruinous, bare)
	}
}

// stealRank ranks the unkicked cast and the cast kicked for X=4 of a
// creature that steals an artifact when kicked, against `target`.
func stealRank(t *testing.T, cfg heuristic.Config, target protocol.CardView) (plain, kicked float64) {
	t.Helper()
	id := cardID(20)
	c := creature(id, 0, "Thieving Skydiver", 2, 1)
	c.ManaCost = "{1}{U}"
	c.Purpose = &protocol.PurposeView{Kicked: &protocol.PurposeView{EntersSteals: "artifact", EntersStealsUpToX: true}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{target}, manaLands(6, 0, 100)...)...), withTurn(5, 0, "precombat_main"))
	k := castMove(t, 0, id, "Cast kicked")
	k.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "optional_costs": []int{0}, "x_value": 4})
	in := input(0, v, passMove(0), castMove(t, 0, id, "Cast plain"), k)
	p := heuristic.NewWithConfig(cfg)
	return rankValue(t, p, in, "Cast plain"), rankValue(t, p, in, "Cast kicked")
}

func TestEnterStealPricesWhatTheKickedCastTakes(t *testing.T) {
	artifact := func(owner int, cost string, abilities ...string) protocol.CardView {
		return protocol.CardView{InstanceID: cardID(30), Name: "Thran Dynamo", TypeLine: "Artifact", ManaCost: cost, Abilities: abilities,
			Owner: seatID(owner).String(), Controller: seatID(owner).String(), KnownByYou: true}
	}
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceEnterSteals = false
	if plain, kicked := stealRank(t, on, artifact(1, "{4}")); kicked <= plain {
		t.Errorf("kicked for a mana value 4 artifact is %.3f, unkicked %.3f: want kicked higher", kicked, plain)
	}
	if plain, kicked := stealRank(t, off, artifact(1, "{4}")); kicked > plain {
		t.Errorf("with PriceEnterSteals off, kicked is %.3f over %.3f: the test shows no difference", kicked, plain)
	}
	for name, target := range map[string]protocol.CardView{
		"over X": artifact(1, "{5}"), "its own": artifact(0, "{4}"),
		"hexproof": artifact(1, "{4}", "hexproof"), "ward it can't pay": artifact(1, "{4}", "ward {3}"),
	} {
		_, with := stealRank(t, on, target)
		if _, without := stealRank(t, off, target); !nearly(with, without) {
			t.Errorf("%s: kicked is %.3f, want %.3f as with nothing to take", name, with, without)
		}
	}
}
