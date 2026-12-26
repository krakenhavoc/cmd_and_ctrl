package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_threat_test.go is #6657's Config.PriceCounterThreat: a counter
// on an opponent's spell priced by what the spell would do to the bot,
// and kept for a spell worth it.

func noCounterThreat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCounterThreat = false
	return heuristic.NewWithConfig(c)
}

// threatTable is four seats. Seat 1 has `cast` on the stack, the bot
// (seat 0) holds Counterspell with two lands up, and every opponent holds
// cards. board is the battlefield besides the lands.
func threatTable(t *testing.T, cast protocol.CardView, targets []protocol.TargetRefView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	item := protocol.StackItemView{
		ID: "item-" + cast.InstanceID, Kind: "spell", Controller: cast.Controller,
		SourceCardID: cast.InstanceID, Targets: targets,
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(counter)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append(board, manaLands(2, 0, 100)...)...),
		withStack(cast), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(cast.InstanceID)))
}

// The round-7 cluster: Mana Drain on a Preordain, Counterspell on a
// Faithless Looting. A cantrip is not worth the bot's counter; with the
// price off it was countered at the flat CounterValue.
func TestCounterKeptOffACantrip(t *testing.T) {
	c := spell(cardID(30), 1, "Preordain", "{U}")
	c.TypeLine = "Sorcery"
	in := threatTable(t, c, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Counterspell", got)
	}
	if got := chose(t, in, decide(t, noCounterThreat(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterThreat off the heuristic passed; the test no longer shows the difference")
	}
}

// A mana rock (An Offer You Can't Refuse on an Arcane Signet) is kept off.
func TestCounterKeptOffAManaRock(t *testing.T) {
	c := spell(cardID(30), 1, "Arcane Signet", "{2}")
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}"}}
	in := threatTable(t, c, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Counterspell", got)
	}
}

// A big body is worth the counter: a 6/6 with lifelink and deathtouch.
func TestCounterSpentOnABigThreat(t *testing.T) {
	c := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	c.ManaCost = "{6}"
	in := threatTable(t, c, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("the heuristic chose %q, want to counter the Wurmcoil", got)
	}
}

// opponentWrath is a "destroy all creatures" sorcery cast by seat 1.
func opponentWrath() protocol.CardView {
	c := spell(cardID(30), 1, "Wrath", "{2}{W}{W}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	return c
}

// A wipe that takes the bot's board while its opponents have none is
// countered; one that takes only an opponent's army, the table's leader,
// is let through: it helps the bot.
func TestCounterAWipeByWhatItCostsTheBot(t *testing.T) {
	mine := []protocol.CardView{
		creature(cardID(10), 0, "Angel", 4, 4, keywords("flying")),
		creature(cardID(11), 0, "Knight", 3, 3, keywords("first_strike")),
	}
	in := threatTable(t, opponentWrath(), nil, mine...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("against a wipe of its own board the heuristic chose %q, want the counter", got)
	}
	theirs := []protocol.CardView{
		creature(cardID(10), 2, "Angel", 4, 4, keywords("flying")),
		creature(cardID(11), 2, "Knight", 3, 3, keywords("first_strike")),
		creature(cardID(12), 2, "Dragon", 5, 5, keywords("flying")),
	}
	in = threatTable(t, opponentWrath(), nil, theirs...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("against a wipe of the leader's board the heuristic chose %q, want to let it resolve", got)
	}
	if got := chose(t, in, decide(t, noCounterThreat(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterThreat off the heuristic passed; the test no longer shows the difference")
	}
}

// An opponent's counter at the bot's own spell was fought with what is
// held, whatever the bot's spell is: no reserve in a counter war. Since
// #8483 (Config.CounterWarByStake) a Divination, three mana of cards
// (1.80), is below the keep bar, so the Counterspell waits for a threat;
// with the switch off the war is fought as before.
func TestCounterWarIsNotKept(t *testing.T) {
	mineOnStack := spell(cardID(40), 0, "Divination", "{2}{U}")
	mineOnStack.TypeLine = "Sorcery"
	theirs := spell(cardID(30), 1, "Negate", "{1}{U}")
	in := threatTable(t, theirs, []protocol.TargetRefView{{Kind: "card", ID: mineOnStack.InstanceID}})
	in.View.Stack.Cards = append([]protocol.CardView{mineOnStack}, in.View.Stack.Cards...)
	in.View.Stack.Count = len(in.View.Stack.Cards)
	in.View.StackItems = append([]protocol.StackItemView{{ID: "item-mine", Kind: "spell", Controller: mineOnStack.Controller, SourceCardID: mineOnStack.InstanceID}}, in.View.StackItems...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("in a counter war over a Divination the heuristic chose %q, want the counter kept", got)
	}
	off := heuristic.DefaultConfig()
	off.CounterWarByStake = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Counter it" {
		t.Errorf("CounterWarByStake off, in a counter war the heuristic chose %q, want to counter the Negate", got)
	}
}

// A pitched card is a second card spent: a 2/2 flier from the table's
// leader, priced between one and two cards' reserve, is countered with
// Counterspell and kept off with a Force of Negation that exiles another
// card.
func TestPitchCounterNeedsABiggerThreat(t *testing.T) {
	c := creature(cardID(30), 1, "Wind Drake", 2, 2, keywords("flying"))
	c.ManaCost = "{2}{U}"
	in := threatTable(t, c, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Fatalf("with Counterspell the heuristic chose %q, want the counter", got)
	}
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	pitched := spell(cardID(3), 0, "Brainstorm", "{U}")
	in.View.Seats[0].Hand.Cards = []protocol.CardView{force, pitched}
	in.View.Seats[0].Hand.Count = 2
	in.View.Battlefield.Cards = []protocol.CardView{} // no mana: the pitch is the only way
	in.View.Battlefield.Count = 0
	pitch := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Force it", Source: uuid.MustParse(force.InstanceID),
		Params: mustJSON(t, map[string]any{
			"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
			"alt_cost_ids": []string{pitched.InstanceID}, "targets": []map[string]string{cardTarget(c.InstanceID)},
		}),
	}
	in.Moves = []legal.Move{passMove(0), pitch}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with a pitch counter the heuristic chose %q, want to keep both cards", got)
	}
}

// The reserve falls with the threats still to come: a vanilla 2/1 is
// kept off while the opponents hold full hands, and countered once they
// hold a card each.
func TestCounterReserveFallsWithTheOpponentsHands(t *testing.T) {
	raider := func() protocol.CardView {
		c := creature(cardID(30), 1, "Goblin Raider", 2, 1)
		c.ManaCost = "{1}{R}"
		return c
	}
	in := threatTable(t, raider(), nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("full hands: the heuristic chose %q, want to keep Counterspell", got)
	}
	for i := 1; i <= 3; i++ {
		in.View.Seats[i].Hand.Count = 1
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("one card a hand: the heuristic chose %q, want the counter", got)
	}
}
