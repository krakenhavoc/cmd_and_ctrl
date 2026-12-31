package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exchange_row_test.go is exchange_row.go (data190, #10359): an
// undeclared exchange-of-control row's pick of the bot's own permanent
// costs what giving it away does.

const (
	okoFoodRow     = "+2: Create a Food token."
	okoExchangeRow = "−5: Exchange control of target artifact or creature you control and target creature an opponent controls with power 3 or less."
	okoFood        = "Oko, Thief of Crowns: " + okoFoodRow
)

func okoExchangeLabel(mine, theirs string) string {
	return "Oko, Thief of Crowns: " + okoExchangeRow + " targeting " + mine + " and " + theirs
}

// okoTable is the bot's precombat main with Oko at 10 loyalty, offered
// its +2 and its −5 at mine and theirs.
func okoTable(t *testing.T, mine, theirs protocol.CardView) aiseat.Input {
	oko := walker(cardID(1), 10,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: okoFoodRow, Purpose: &protocol.PurposeView{Tokens: 1}},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: okoExchangeRow},
	)
	oko.Name = "Oko, Thief of Crowns"
	exchange := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: okoExchangeLabel(mine.Name, theirs.Name), Source: uuid.MustParse(oko.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": oko.InstanceID, "ability_index": 1, "targets": []map[string]any{
			{"kind": "card", "id": mine.InstanceID},
			{"kind": "card", "id": theirs.InstanceID, "slot": 1},
		}}),
		Cost: &legal.MoveCost{Loyalty: -5},
	}
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{oko, mine, theirs}, manaLands(4, 0, 100)...)...),
		withTurn(11, 0, "precombat_main")),
		passMove(0),
		loyaltyMove(t, oko, 0, 2, okoFood),
		exchange,
	)
}

func opponents(c *protocol.CardView) { c.Controller, c.Owner = seatID(1).String(), seatID(1).String() }

// data190 (seed 19060807, round 11, seq 2008): the −5 handed the bot's
// commander Atraxa to an opponent for a 3/3 Elephant token, priced at
// +4.68 like every other pick of its own. It makes a Food now. Off, it
// gives Atraxa away again.
func TestOkoDoesNotGiveAwayItsCommanderForAToken(t *testing.T) {
	atraxa := creature(cardID(2), 0, "Atraxa, Praetors' Voice", 5, 5, commander(), keywords("flying", "vigilance", "deathtouch", "lifelink"))
	elephant := creatureToken(3, "Elephant", 3, 3, opponents)
	in := okoTable(t, atraxa, elephant)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == okoExchangeLabel(atraxa.Name, elephant.Name) {
		t.Errorf("the heuristic gave its commander away for a 3/3 token")
	}
	off := heuristic.DefaultConfig()
	off.RemovalRowsHarmOwn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != okoExchangeLabel(atraxa.Name, elephant.Name) {
		t.Errorf("with RemovalRowsHarmOwn off the heuristic chose %q; the test shows nothing", got)
	}
}

// The −5 is still worth making for a creature that is worth more than
// what it hands over: a Food for an opponent's 3/3 deathtouch flier.
func TestOkoStillTradesAFoodForAnOpponentsCreature(t *testing.T) {
	food := artifact(cardID(2), 0, "Food")
	food.IsToken = true
	food.TypeLine = "Token Artifact — Food"
	flier := creature(cardID(3), 1, "Vampire Nighthawk", 2, 3, keywords("flying", "deathtouch", "lifelink"))
	in := okoTable(t, food, flier)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != okoExchangeLabel(food.Name, flier.Name) {
		t.Errorf("the heuristic chose %q, want the Food for the Nighthawk", got)
	}
}
