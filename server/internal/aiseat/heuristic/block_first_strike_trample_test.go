package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_first_strike_trample_test.go pins Config.BlockFirstStrikeTramples
// (block_first_strike_trample.go) on a board cut down from bot62's seed
// 6262101, turn 22: Courser of Kruphix (2/4), Goreclaw (5/4, trample),
// Rampaging Baloths (7/7, trample) and two 5/5 trampling Beasts come at
// the bot on 26, 24 in all. Its one free creature is Thalia (2/1, first
// strike). Thalia's 2 first-strike damage kills none of the tramplers, so
// on one of them she holds back 1; on the Courser she holds back 2.
func TestAFirstStrikeChumpOnATramplerItCannotKillSavesItsToughness(t *testing.T) {
	courser := creature(cardID(900), 1, "Courser of Kruphix", 2, 4)
	goreclaw := creature(cardID(901), 1, "Goreclaw, Terror of Qal Sisma", 5, 4)
	goreclaw.Abilities = []string{"trample"}
	baloths := creature(cardID(902), 1, "Rampaging Baloths", 7, 7)
	baloths.Abilities = []string{"trample"}
	beast1 := creature(cardID(903), 1, "Beast", 5, 5)
	beast1.Abilities = []string{"trample"}
	beast1.IsToken = true
	beast2 := creature(cardID(904), 1, "Beast", 5, 5)
	beast2.Abilities = []string{"trample"}
	beast2.IsToken = true
	thalia := creature(cardID(1), 0, "Thalia, Guardian of Thraben", 2, 1)
	thalia.Abilities = []string{"first strike"}
	b := blockTable{
		life:      26,
		attackers: []protocol.CardView{baloths, goreclaw, beast1, beast2, courser},
		blockers:  []protocol.CardView{thalia},
		opp:       []seatOpt{withHandCount(1)},
	}
	if got := b.decide(t, nil); got != "Block Courser of Kruphix with Thalia, Guardian of Thraben" {
		t.Fatalf("26 life, 24 coming: chose %q; want Thalia on the Courser, which she holds back 2 of", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockFirstStrikeTramples = false }); got != "Block Rampaging Baloths with Thalia, Guardian of Thraben" {
		t.Fatalf("switch off (reads Thalia as holding the Baloths' 7): chose %q; want the old pick", got)
	}
}

// A first striker that does kill the trampler first still holds all of
// it: a 3/3 trampler into a 3/3 first striker deals no damage at all.
func TestAFirstStrikeBlockThatKillsTheTramplerStillHoldsItAll(t *testing.T) {
	wolf := creature(cardID(900), 1, "Trampling Wolf", 3, 3)
	wolf.Abilities = []string{"trample"}
	bear := creature(cardID(901), 1, "Grizzly Bears", 2, 2)
	knight := creature(cardID(1), 0, "Knight of the White Orchid", 3, 3)
	knight.Abilities = []string{"first strike"}
	b := blockTable{
		life:      4,
		attackers: []protocol.CardView{wolf, bear},
		blockers:  []protocol.CardView{knight},
		opp:       []seatOpt{withHandCount(1)},
	}
	// On 4 facing 5: the Knight on the Wolf holds all 3 and kills it.
	if got := b.decide(t, nil); got != "Block Trampling Wolf with Knight of the White Orchid" {
		t.Fatalf("chose %q; want the Knight on the Wolf it kills first", got)
	}
}
