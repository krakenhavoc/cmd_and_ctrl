package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// greater_good_draw_test.go is #6790's "sacrificed_power" draw count:
// Greater Good draws the sacrificed creature's power, so the library
// clock sees the draw.

const greaterGoodLabel = "Sacrifice a creature: Draw cards equal to the sacrificed creature's power, then discard three cards."

func greaterGood(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Greater Good", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{G}{G}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: greaterGoodLabel,
			Purpose: &protocol.PurposeView{DrawsCounted: "sacrificed_power", Discards: 3, Answers: &[]string{"sac_outlet"}},
		}},
	}
}

func greaterGoodMove(t *testing.T, sacrificed string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Greater Good: " + greaterGoodLabel, Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0, "sacrifice_ids": []string{sacrificed}}),
	}
}

// greaterGoodRank prices sacrificing a 1/1 and a 5/5 to Greater Good with
// `library` cards left.
func greaterGoodRank(t *testing.T, library int) (small, big float64) {
	t.Helper()
	bf := []protocol.CardView{greaterGood(cardID(1)), creature(cardID(2), 0, "Elf", 1, 1), creature(cardID(3), 0, "Wurm", 5, 5)}
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library)), newSeat(1)}, withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0), greaterGoodMove(t, cardID(2)), greaterGoodMove(t, cardID(3)))
	vals := map[int]float64{}
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		vals[c.Index] = c.Value
	}
	return vals[1], vals[2]
}

// Five cards drawn from a library of three lose the game; one does not.
func TestGreaterGoodDrawIsCountedAgainstTheLibrary(t *testing.T) {
	small, big := greaterGoodRank(t, 3)
	if big > -10 {
		t.Errorf("sacrificing the 5/5 with 3 cards in library priced %.2f; want it refused (it decks the bot)", big)
	}
	if small <= big {
		t.Errorf("the 1/1's draw (%.2f) priced at or below the 5/5's (%.2f) with 3 cards left", small, big)
	}
}

// With a full library, the 5/5's five cards are counted: its sacrifice
// prices above sacrificing the same 5/5 to a row that draws nothing.
func TestGreaterGoodDrawCountsTheSacrificedPower(t *testing.T) {
	_, big := greaterGoodRank(t, 60)
	bf := []protocol.CardView{greaterGood(cardID(1)), creature(cardID(2), 0, "Elf", 1, 1), creature(cardID(3), 0, "Wurm", 5, 5)}
	bf[0].ActivatedAbilities[0].Purpose = &protocol.PurposeView{Answers: &[]string{"sac_outlet"}}
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(60)), newSeat(1)}, withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0), greaterGoodMove(t, cardID(3)))
	var bare float64
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		if c.Index == 1 {
			bare = c.Value
		}
	}
	if big <= bare {
		t.Errorf("sacrificing the 5/5 for five cards priced %.2f, the bare sacrifice %.2f; want the cards counted", big, bare)
	}
	t.Logf("5/5 for five cards %.2f, bare %.2f", big, bare)
}
