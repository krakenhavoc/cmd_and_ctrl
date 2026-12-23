package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_grant_test.go pins Config.SacrificeKeepsGrants (#7498) on
// judged-539f16f6-1304-s3's board.

// edictPick answers a one-creature edict over cards, asked as kind.
func edictPick(t *testing.T, kind string, on bool, cards ...protocol.CardView) string {
	t.Helper()
	const id = "c-7498"
	ch := protocol.PendingChoiceView{ID: id, Kind: kind, Chooser: seatID(0).String(), Reason: "Kaya's Guile — sacrifice a creature"}
	if kind == "choose_cards" {
		ch.ChooseDestination = "sacrifice"
	}
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(28)), newSeat(1)},
		withTurn(8, 1, "precombat_main"), withBattlefield(cards...), withChoice(ch)))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.SacrificeKeepsGrants = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestASacrificeKeepsTheCreatureThatGrantsFirstStrike(t *testing.T) {
	const kin, walkers, tree = "Ainok Bond-Kin", "Beast Walkers", "Treebeard, Gracious Host"
	board := func(more ...string) []protocol.CardView {
		a := creature(cardID(1), 0, kin, 2, 1)
		a.KeywordGrants = []protocol.KeywordGrantView{{Keyword: "first strike", Creatures: []string{cardID(3)}}}
		b := creature(cardID(2), 0, walkers, 2, 2)
		if len(more) > 0 {
			b.KeywordGrants = []protocol.KeywordGrantView{{Keyword: "first strike", Creatures: []string{cardID(3)}}}
		}
		return []protocol.CardView{a, b, creature(cardID(3), 0, tree, 6, 11, keywords("trample", "first strike"))}
	}
	for _, kind := range []string{"choose_cards", "sacrifice_choice"} {
		if got := edictPick(t, kind, true, board()...); got != walkers {
			t.Errorf("%s: gave up %q, want the 2/2", kind, got)
		}
		if got := edictPick(t, kind, false, board()...); got != kin {
			t.Errorf("%s, switch off: gave up %q; the test no longer shows the difference", kind, got)
		}
		// Another permanent gives the same keyword: nothing is lost.
		if got := edictPick(t, kind, true, board("both")...); got != kin {
			t.Errorf("%s, two granters: gave up %q, want the 2/1", kind, got)
		}
	}
}

// An edict asked as a choose_cards charges the anthem as well.
func TestAnEdictChargesTheAnthem(t *testing.T) {
	lord := creature(cardID(1), 0, "Lord", 1, 1)
	lord.Anthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{cardID(3), cardID(4)}}}
	cards := []protocol.CardView{lord, creature(cardID(2), 0, "Bear", 2, 2), creature(cardID(3), 0, "Ogre", 4, 4), creature(cardID(4), 0, "Giant", 5, 5)}
	if got := edictPick(t, "choose_cards", true, cards...); got != "Bear" {
		t.Errorf("gave up %q, want the Bear", got)
	}
	if got := edictPick(t, "choose_cards", false, cards...); got != "Lord" {
		t.Errorf("switch off: gave up %q; the test no longer shows the difference", got)
	}
}
