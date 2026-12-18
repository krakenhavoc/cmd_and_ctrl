package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// picked_removal_test.go pins #6921: Council's Judgment, removal with no
// target, is priced at the permanent the bot would vote to exile.

func councilsJudgment(id string) protocol.CardView {
	c := spell(id, 0, "Council's Judgment", "{1}{W}{W}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{PickedRemoval: &protocol.PickedRemovalView{
		Matches: "nonland_permanents", How: "exile", By: "vote", NotYours: true,
	}}
	return c
}

func noPickedRemoval() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePickedRemoval = false
	return heuristic.NewWithConfig(cfg)
}

// TestCouncilsJudgmentExilesTheHydra is B-13020-sw R8's shape: a
// Kalonian Hydra with four counters across the table beside a 6/6
// Polukranos, a 3/3 to cast instead. The bot casts Council's Judgment at
// the Hydra, which its next attack makes an 8/8; the back-out casts the
// 3/3, as the issue recorded.
func TestCouncilsJudgmentExilesTheHydra(t *testing.T) {
	cj := councilsJudgment(cardID(1))
	dog := creature(cardID(2), 0, "Loyal Warhound", 3, 3)
	dog.ManaCost = "{1}{W}"
	hydra := creature(cardID(20), 1, "Kalonian Hydra", 4, 4, withCounters("+1/+1", 4))
	hydra.ManaCost = "{3}{G}{G}"
	keywords("trample")(&hydra)
	hydra.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Double the +1/+1 counters on each creature you control",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", DoublesTeamCounters: true}}}
	polukranos := creature(cardID(22), 1, "Polukranos, World Eater", 6, 6, withCounters("+1/+1", 1))
	board := append(manaLands(4, 0, 90), hydra, polukranos, creature(cardID(21), 1, "Llanowar Elves", 1, 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(27), withHand(cj, dog)), newSeat(1)},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cj.InstanceID, "Cast Council's Judgment"), castMove(t, 0, dog.InstanceID, "Cast Loyal Warhound")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "Kalonian Hydra") {
		t.Errorf("the bot chose %q (%s); want Council's Judgment at the Hydra", moves[i].Label, why)
	}
	if i, why := decideOn(t, noPickedRemoval(), v, moves...); i == 1 {
		t.Errorf("back-out: the bot chose %q (%s); want the cast floor's pick, the Warhound", moves[i].Label, why)
	}
}

// TestCouncilsJudgmentWithNothingToPick: with only the bot's own
// permanents on the battlefield it removes nothing, and keeps the floor.
func TestCouncilsJudgmentWithNothingToPick(t *testing.T) {
	cj := councilsJudgment(cardID(1))
	board := append(manaLands(4, 0, 90), creature(cardID(3), 0, "My Bear", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cj)), newSeat(1)}, withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cj.InstanceID, "Cast Council's Judgment")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "removes") {
		t.Errorf("Council's Judgment priced at a pick with nothing to pick: %s", why)
	}
}

// TestCouncilsJudgmentVoteFollowsTheThreat: the ballot goes to the
// permanent the cast was priced at, by the removal price, not the board
// value: the Hydra a turn from a kill over a bigger idle wall.
func TestCouncilsJudgmentVoteFollowsTheThreat(t *testing.T) {
	hydra := creature("c-hydra", 1, "Kalonian Hydra", 8, 8, withCounters("+1/+1", 8))
	keywords("trample")(&hydra)
	other := creature("c-other", 1, "Elf", 1, 1)
	vote := protocol.CouncilVoteView{Options: []string{"Kalonian Hydra", "Elf"}, Tally: []int{0, 0}, Offered: []int{0, 1}}
	vote.Controller = seatID(0).String()
	opts := []protocol.PickOptionView{
		{Label: "Kalonian Hydra", Cards: []protocol.CardView{hydra}},
		{Label: "Elf", Cards: []protocol.CardView{other}},
	}
	in := ballotInput(t, vote, opts, hydra, other)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Kalonian Hydra" {
		t.Errorf("the bot voted for %q, want the Hydra", got)
	}
}

func withCounters(kind string, n int) cardOpt {
	return func(c *protocol.CardView) {
		if c.Counters == nil {
			c.Counters = map[string]int{}
		}
		c.Counters[kind] += n
	}
}
