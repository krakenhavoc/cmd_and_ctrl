package heuristic_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// casualty_copy_test.go is #7719's Config.PriceCasualtyCopy
// (casualty_copy.go): a cast that pays casualty is priced with its copy.

// casualtyRemoval is Go for the Throat with a granted casualty 1, its
// legal targets the given creatures.
func casualtyRemoval(id string, targets []string, sacrifice []string) protocol.CardView {
	c := spell(id, 0, "Go for the Throat", "{1}{B}")
	answers := []string{"remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	c.TargetMode = "creature"
	c.LegalTargets = &protocol.LegalTargetsView{Cards: targets, Min: 1, Max: 1}
	c.OptionalCosts = []protocol.OptionalCostView{{
		Index: 0, Key: "casualty", Label: "Casualty 1", MaxTimes: 1,
		SacrificeOptions: &protocol.LegalTargetsView{Cards: sacrifice, Min: 1, Max: 1},
	}}
	return c
}

// removalCast casts it at target, sacrificing sac to casualty when sac
// is not empty.
func removalCast(t *testing.T, id, label, target, sac string) legal.Move {
	params := map[string]any{"instance_id": id, "from_zone": "hand", "targets": []map[string]string{cardTarget(target)}}
	if sac != "" {
		params["optional_costs"] = []int{0}
		params["sacrifice_ids"] = []string{sac}
	}
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: label, Source: uuid.MustParse(id), Params: mustJSON(t, params),
	}
}

func withoutCasualtyCopy() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceCasualtyCopy = false
	return heuristic.NewWithConfig(cfg)
}

// casualtyTable: the bot has three lands and a Llanowar Elves; seat 1
// has the creatures in opp.
func casualtyTable(hand protocol.CardView, opp ...protocol.CardView) protocol.GameView {
	board := append(manaLands(3, 0, 100), creature(cardID(5), 0, "Llanowar Elves", 1, 1))
	board = append(board, opp...)
	return newView([]protocol.PlayerView{
		newSeat(0, withHand(hand)), newSeat(1), newSeat(2), newSeat(3),
	}, withBattlefield(board...), withTurn(7, 0, "precombat_main"))
}

// Two opposing creatures: the casualty cast kills both, so it is priced
// above the plain cast by the second, and off it is priced below it by
// the Elves.
func TestCasualtyCopyIsPriced(t *testing.T) {
	id := cardID(1)
	beast, titania := cardID(11), cardID(12)
	opp := []protocol.CardView{creature(beast, 1, "Questing Beast", 4, 4), creature(titania, 1, "Titania, Protector of Argoth", 5, 3)}
	card := casualtyRemoval(id, []string{cardID(5), beast, titania}, []string{cardID(5)})
	in := input(0, casualtyTable(card, opp...), passMove(0),
		removalCast(t, id, "plain", beast, ""),
		removalCast(t, id, "casualty", beast, cardID(5)))
	on, off := heuristic.New(), withoutCasualtyCopy()
	if c, p := rankValue(t, on, in, "casualty"), rankValue(t, on, in, "plain"); c <= p {
		t.Errorf("casualty cast %.2f, plain %.2f: the copy at Titania is not priced", c, p)
	}
	if c, p := rankValue(t, off, in, "casualty"), rankValue(t, off, in, "plain"); c >= p {
		t.Errorf("PriceCasualtyCopy off: casualty cast %.2f, plain %.2f, want the old price (the Elves for nothing)", c, p)
	}
}

// One opposing creature: the copy has nothing to kill but the bot's own
// creatures, so it adds nothing and the Elves stay.
func TestCasualtyCopyWithNothingElseToKill(t *testing.T) {
	id := cardID(1)
	beast := cardID(11)
	card := casualtyRemoval(id, []string{cardID(5), beast}, []string{cardID(5)})
	in := input(0, casualtyTable(card, creature(beast, 1, "Questing Beast", 4, 4)), passMove(0),
		removalCast(t, id, "plain", beast, ""),
		removalCast(t, id, "casualty", beast, cardID(5)))
	for name, pol := range map[string]*heuristic.Policy{"on": heuristic.New(), "off": withoutCasualtyCopy()} {
		if c, p := rankValue(t, pol, in, "casualty"), rankValue(t, pol, in, "plain"); c >= p {
			t.Errorf("%s: casualty cast %.2f, plain %.2f: a copy with no other pick bought something", name, c, p)
		}
	}
}
