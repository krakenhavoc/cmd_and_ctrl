package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_loss_test.go pins #3615's sacrifice price
// (sacrifice_loss.go), from the edicts of arena game seed 1003, table C.

// edict builds an "each player sacrifices a creature" pick over `mine`,
// one answer per creature, labelled by its name.
func edict(t *testing.T, mine ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-edict"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mine...), withTurn(5, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "choose_cards", Chooser: seatID(0).String(), Count: 1,
			Reason: "Sacrifice a creature", Options: mine, ChooseMin: 1, ChooseMax: 1,
			ChooseDestination: "sacrifice",
		}))
	in := input(0, v)
	for i := range mine {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "sacrifice "+mine[i].Name,
			map[string]any{"card_ids": []string{mine[i].InstanceID}}))
	}
	return in
}

// The bot had cast Sai this turn and sacrificed it to keep a Thopter
// token: summoning sickness is gone next turn, and a token is no card.
func TestAnEdictTakesTheTokenNotTheCreatureCastThisTurn(t *testing.T) {
	sai := creature(cardID(1), 0, "Sai, Master Thopterist", 1, 4, sick())
	thopter := creature(cardID(2), 0, "Thopter", 1, 1, keywords("flying"))
	thopter.IsToken = true
	in := edict(t, sai, thopter)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Thopter" {
		t.Errorf("chose %q, want the token", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceSacrificeLoss = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Sai, Master Thopterist" {
		t.Errorf("PriceSacrificeLoss off chose %q, want the old answer", got)
	}
}

// The bot sacrificed Veyran, its commander, to keep a vanilla 3/3.
func TestAnEdictKeepsTheCommander(t *testing.T) {
	veyran := creature(cardID(1), 0, "Veyran, Voice of Duality", 1, 3, commander())
	lizard := creature(cardID(2), 0, "Frog Lizard", 3, 3)
	in := edict(t, veyran, lizard)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Frog Lizard" {
		t.Errorf("chose %q, want the commander kept", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceSacrificeLoss = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Veyran, Voice of Duality" {
		t.Errorf("PriceSacrificeLoss off chose %q, want the old answer", got)
	}
}

// A bigger body still outweighs a small one: the price does not keep a
// 1/1 card over a 5/5.
func TestAnEdictStillKeepsTheBiggerCreature(t *testing.T) {
	small := creature(cardID(1), 0, "Llanowar Elves", 1, 1)
	big := creature(cardID(2), 0, "Goldvein Hydra", 5, 5, sick())
	in := edict(t, big, small)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Llanowar Elves" {
		t.Errorf("chose %q, want the small creature", got)
	}
}
