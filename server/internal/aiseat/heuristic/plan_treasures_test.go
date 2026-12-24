package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_treasures_test.go covers Config.PlanEnterTreasures (#7871) on
// judged-6057c064-786-s1's two cards, Prosperous Innkeeper {1}{G} and
// Twinblade Assassins {3}{B}{G}, over six lands. The judged board has five
// lands' mana and a Treasure, which the plan does not count.

const (
	castInnkeeper = "Cast Prosperous Innkeeper"
	castAssassins = "Cast Twinblade Assassins"
)

// innkeeperBoard is the two creatures over bf. Twinblade Assassins costs
// the given mana.
func innkeeperBoard(t *testing.T, cost string, bf ...protocol.CardView) aiseat.Input {
	t.Helper()
	inn := creature(cardID(20), 0, "Prosperous Innkeeper", 1, 1, withCost("{1}{G}"))
	inn.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure", Enters: true, EntersTreasures: 1}}
	big := creature(cardID(21), 0, "Twinblade Assassins", 5, 4, withCost(cost))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(big, inn)), newSeat(1)},
		withTurn(5, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(21), castAssassins, cost),
		stampedCast(t, cardID(20), castInnkeeper, "{1}{G}"),
	)
}

// landsOf is n Swamps and m Forests.
func landsOf(n, m int) []protocol.CardView {
	var out []protocol.CardView
	for i := range n {
		out = append(out, planSwamp(cardID(1+i)))
	}
	for i := range m {
		out = append(out, planForest(cardID(1+n+i)))
	}
	return out
}

func treasuresOff(c *heuristic.Config) { c.PlanEnterTreasures = false }

// wantTreasureFirst checks the first cast with the switch on and off.
func wantTreasureFirst(t *testing.T, in aiseat.Input, on, off string) {
	t.Helper()
	if d := decideWith(t, in, treasuresOff); moveLabel(in, d) != off {
		t.Errorf("with PlanEnterTreasures off the bot chose %q (%s), want %q", moveLabel(in, d), d.Reason, off)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != on {
		t.Errorf("the bot chose %q (%s), want %q", moveLabel(in, d), d.Reason, on)
	}
}

// The Innkeeper's Treasure is the seventh mana, so it goes first.
func TestTheInnkeepersTreasurePaysForTheNextCreature(t *testing.T) {
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{G}", landsOf(3, 3)...), castInnkeeper, castAssassins)
}

// Seven lands pay for both either way: the dearer creature still goes
// first, and the Treasure is kept.
func TestATreasureTheTurnDoesNotNeedChangesNoOrder(t *testing.T) {
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{G}", landsOf(2, 5)...), castAssassins, castAssassins)
}

// Five lands and the Treasure are still one short.
func TestATreasureThatDoesNotCoverTheSetChangesNothing(t *testing.T) {
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{G}", landsOf(3, 2)...), castAssassins, castAssassins)
}

// The Treasure is one mana of any one colour, never {C}: with one Forest
// for the Innkeeper it is the Assassins' {G}, but not two of them, and not
// a colourless symbol.
func TestTheTreasurePaysOneColouredSymbol(t *testing.T) {
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{G}", landsOf(5, 1)...), castInnkeeper, castAssassins)
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{G}{G}", landsOf(5, 1)...), castAssassins, castAssassins)
	wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{C}", landsOf(3, 3)...), castAssassins, castAssassins)
}

// A Treasure that enters tapped pays for nothing this turn: under an
// opponent's Kismet or anyone's Root Maze the order stays. The bot's own
// Kismet taps only its opponents' artifacts.
func TestATreasureThatEntersTappedPaysForNothing(t *testing.T) {
	for _, tc := range []struct {
		name, whose string
		seat        int
		want        string
	}{
		{"an opponent's Kismet", "opponents", 1, castAssassins},
		{"the bot's own Kismet", "opponents", 0, castInnkeeper},
		{"the bot's own Root Maze", "all", 0, castAssassins},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lock := protocol.CardView{InstanceID: cardID(15), Name: "Lock", TypeLine: "Enchantment",
				Owner: seatID(tc.seat).String(), Controller: seatID(tc.seat).String(), KnownByYou: true,
				AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Enter tapped", TapsArtifacts: tc.whose}}}
			wantTreasureFirst(t, innkeeperBoard(t, "{3}{B}{G}", append(landsOf(3, 3), lock)...), tc.want, castAssassins)
		})
	}
}

// Once the Innkeeper has resolved, the Treasure is on the battlefield and
// the bot finishes the plan with it.
func TestTheTreasureIsSpentOnTheSecondCast(t *testing.T) {
	lands := landsOf(3, 3)
	lands[0].Tapped, lands[5].Tapped = true, true
	in := innkeeperBoard(t, "{3}{B}{G}", append(lands, openTreasure(cardID(12)))...)
	in.View.Seats[0].Hand.Cards = in.View.Seats[0].Hand.Cards[:1]
	in.View.Seats[0].Hand.Count = 1
	in.Moves = in.Moves[:2]
	if d := decideWith(t, in, nil); moveLabel(in, d) != castAssassins {
		t.Errorf("the bot chose %q (%s), want the Assassins", moveLabel(in, d), d.Reason)
	}
}
