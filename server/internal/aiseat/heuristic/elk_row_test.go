package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// elk_row_test.go is Config.PriceElkRows (#10364, data190): Oko, Thief
// of Crowns' +1 at the bot's own permanent is priced by the vanilla 3/3
// Elk it becomes, less what the permanent is worth now.

const (
	okoPlusTwo = "+2: Create a Food token."
	okoPlusOne = "+1: Target artifact or creature loses all abilities and becomes a green Elk creature with base power and toughness 3/3."
)

func noElkRows() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceElkRows = false
	return heuristic.NewWithConfig(c)
}

func oko(id string) protocol.CardView {
	one, two := 1, 2
	return protocol.CardView{
		InstanceID: id, Name: "Oko, Thief of Crowns", TypeLine: "Legendary Planeswalker — Oko",
		ManaCost: "{1}{G}{U}", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Counters: map[string]int{"loyalty": 4},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: okoPlusTwo, SorcerySpeed: true, LoyaltyCost: &two,
				Purpose: &protocol.PurposeView{Tokens: 1}},
			{Index: 1, Ref: "own:1", Label: okoPlusOne, SorcerySpeed: true, LoyaltyCost: &one},
		},
	}
}

func okoMove(t *testing.T, src string, index int, target *protocol.CardView) legal.Move {
	t.Helper()
	params := map[string]any{"source_card_id": src, "ability_index": index, "ref": "own:" + string(rune('0'+index))}
	label := "Oko, Thief of Crowns: " + []string{okoPlusTwo, okoPlusOne}[index]
	if target != nil {
		params["targets"] = []map[string]string{{"kind": "card", "id": target.InstanceID}}
		label += " targeting " + target.Name
	}
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src), Params: mustJSON(t, params),
	}
}

// okoInput offers the +1 at each card on board, and the +2 when plusTwo.
func okoInput(t *testing.T, plusTwo bool, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	o := oko(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{o}, board...)...), withTurn(24, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0)}
	if plusTwo {
		moves = append(moves, okoMove(t, o.InstanceID, 0, nil))
	}
	for i := range board {
		moves = append(moves, okoMove(t, o.InstanceID, 1, &board[i]))
	}
	return input(0, v, moves...)
}

func ownFlyingWurm(n int) protocol.CardView {
	c := creatureToken(n, "Wurm", 7, 7, plusCounters(1))
	c.Abilities = []string{"Flying", "Trample"}
	return c
}

func ownFood(n int) protocol.CardView {
	c := artifactCard(cardID(n), "Food", "")
	c.TypeLine, c.IsToken = "Token Artifact — Food", true
	return c
}

// Seed 19060807, round 12, seq 2112: the +1 made the bot's own 7/7
// flying, trampling Wurm a vanilla Elk over Oko's +2.
func TestOkoPlusOneLeavesTheBotsOwnBigFlierAlone(t *testing.T) {
	in := okoInput(t, true, ownFlyingWurm(2), ownFlyingWurm(3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Oko, Thief of Crowns: "+okoPlusTwo {
		t.Errorf("the heuristic chose %q, want the +2", got)
	}
	if got := chose(t, in, decide(t, noElkRows(), in)); got != "Oko, Thief of Crowns: "+okoPlusOne+" targeting Wurm" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, its own Wurm", got)
	}
}

// With only the +1 on offer, a pick of its own Wurm is still a loss.
func TestOkoPlusOnePassesOverOnlyTheBotsOwnBigFlier(t *testing.T) {
	in := okoInput(t, false, ownFlyingWurm(2))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Oko, Thief of Crowns: "+okoPlusOne+" targeting Wurm" {
		t.Errorf("the heuristic chose %q, want anything but the Elk on its own Wurm", got)
	}
}

// The guard: a Food made a 3/3 is a gain, so the +1 still goes at it.
func TestOkoPlusOneStillMakesAFoodAnElk(t *testing.T) {
	in := okoInput(t, false, ownFood(2), ownFlyingWurm(3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Oko, Thief of Crowns: "+okoPlusOne+" targeting Food" {
		t.Errorf("the heuristic chose %q, want the +1 at its own Food", got)
	}
}

// The guard: an opponent's big flier is priced as before, over its own.
func TestOkoPlusOneStillElksAnOpponentsBigFlier(t *testing.T) {
	opp := creature(cardID(3), 1, "Dragon", 6, 6)
	opp.Abilities = []string{"Flying"}
	in := okoInput(t, false, ownFlyingWurm(2), opp)
	want := "Oko, Thief of Crowns: " + okoPlusOne + " targeting Dragon"
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("the heuristic chose %q, want %q", got, want)
	}
	if got := chose(t, in, decide(t, noElkRows(), in)); got != want {
		t.Errorf("with the switch off the heuristic chose %q, want %q", got, want)
	}
}
