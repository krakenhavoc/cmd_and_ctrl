package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const baubleLabel = "{2}, {T}, Sacrifice Wayfarer's Bauble: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle."

func wayfarersBauble(id string, controller int) protocol.CardView {
	c := rock(id, controller, "Wayfarer's Bauble", "{1}")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: baubleLabel, TapCost: true, SacrificeSelf: true, ManaCost: "{2}",
		Purpose: &protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}},
	}}
	return c
}

func baubleMove(t *testing.T, seat int, src string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(seat), Kind: legal.KindActivate,
		Label: "Wayfarer's Bauble: " + baubleLabel, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0}),
	}
}

// baubleBoard is round `round` with seat 0 holding the Bauble and `lands`
// untapped lands, in `step` of seat `active`'s turn, seat 0 to act.
func baubleBoard(t *testing.T, round, lands, active int, step string) aiseat.Input {
	t.Helper()
	bf := append(manaLands(lands, 0, 40), wayfarersBauble(cardID(1), 0))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cheapHand()...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(round, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), baubleMove(t, 0, cardID(1)))
}

func baubleRank(cfg heuristic.Config, in aiseat.Input) (act float64, why string, pass float64) {
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == 1 {
			act, why = c.Value, c.Reason
		} else {
			pass = c.Value
		}
	}
	return
}

// #6759: in the end step before the bot's turn, with the mana otherwise
// unused, Wayfarer's Bauble is cracked: it is a permanent whose only use
// is this activation, so giving it up costs nothing the land does not
// repay.
func TestBaubleIsCrackedInTheEndStepBeforeMyTurn(t *testing.T) {
	for _, round := range []int{3, 6, 10} {
		in := baubleBoard(t, round, 4, 3, "end")
		act, why, pass := baubleRank(heuristic.DefaultConfig(), in)
		t.Logf("round %d: Bauble %.2f (%s), pass %.2f", round, act, why, pass)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Wayfarer's Bauble: "+baubleLabel {
			t.Errorf("round %d: the heuristic chose %q (%s) (Bauble %.2f, %s), want the Bauble cracked", round, got, decide(t, heuristic.New(), in).Reason, act, why)
		}
	}
}

// Anywhere the mana may still be wanted (an earlier opponent's end step,
// with two more turns before the bot's) the Bauble keeps its board value
// and is not cracked; and with the switch off it is never cracked.
func TestBaubleIsKeptWhileItsManaMayBeWanted(t *testing.T) {
	in := baubleBoard(t, 6, 4, 1, "end")
	act, why, _ := baubleRank(heuristic.DefaultConfig(), in)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("in seat 1's end step the heuristic chose %q (Bauble %.2f, %s), want a pass", got, act, why)
	}
	cfg := heuristic.DefaultConfig()
	cfg.CrackOneShots = false
	for _, active := range []int{1, 3} {
		in := baubleBoard(t, 6, 4, active, "end")
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Pass priority" {
			t.Errorf("with CrackOneShots off, in seat %d's end step the heuristic chose %q, want a pass", active, got)
		}
		if got := chose(t, in, decide(t, baseline(), in)); got != "Pass priority" {
			t.Errorf("the baseline in seat %d's end step chose %q, want a pass", active, got)
		}
	}
}

// A permanent that does more than sacrifice itself is no one-shot: a
// Bauble that also made mana is a mana rock, and keeps its board value
// in the end step before the bot's turn.
func TestARockWithASacrificeRowIsNoOneShot(t *testing.T) {
	in := baubleBoard(t, 6, 4, 3, "end")
	v := in.View
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].Name == "Wayfarer's Bauble" {
			v.Battlefield.Cards[i].ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}"}}
		}
	}
	in.View = v
	act, why, _ := baubleRank(heuristic.DefaultConfig(), in)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q (%.2f, %s), want the rock kept", got, act, why)
	}
}
