package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_offer_bar_test.go is Config.CounterOfferBarsAttacks, from the
// endgame1 games: seed 210606, round 20, where mono-blue-artifacts took
// Orzhov Advokist's counters heads-up against group hug and could not
// attack with its 11/11 Hangarback Walker.

func counterOffersFree() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterOfferBarsAttacks = false
	return heuristic.NewWithConfig(c)
}

const advokistRow = "Orzhov Advokist — each player may put two +1/+1 counters on a creature they control; those players' creatures can't attack you"

// advokistOffer is the Advokist's upkeep offer to seat 0, with the seats
// given, the bot's creatures and the Advokist under seat 1.
func advokistOffer(t *testing.T, seats []protocol.PlayerView, mine []protocol.CardView, row string) func(p *heuristic.Policy) string {
	t.Helper()
	advokist := creature(cardID(50), 1, "Orzhov Advokist", 1, 4)
	advokist.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: row}}
	bf := append(append([]protocol.CardView(nil), mine...), advokist)
	v := newView(seats,
		withBattlefield(bf...),
		withTurn(20, 1, "upkeep"),
		withChoice(protocol.PendingChoiceView{
			ID: "adv", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: advokist.InstanceID, Reason: "You may put two +1/+1 counters on a creature you control",
			Options: mine, ChooseMax: 1,
		}))
	moves := []legal.Move{choiceMove(t, 0, "adv", "choose nothing", map[string]any{})}
	for _, c := range mine {
		moves = append(moves, choiceMove(t, 0, "adv", "choose "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	in := input(0, v, moves...)
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

// Heads-up, the bot's attack is all its creatures: 11 power behind the
// Advokist's bar is worth more than two counters on a Memnite.
func TestTheBotDeclinesAdvokistsCountersHeadsUpWithABoardToAttackWith(t *testing.T) {
	hangarback := creature(cardID(1), 0, "Hangarback Walker", 11, 11)
	memnite := creature(cardID(2), 0, "Memnite", 1, 1)
	pick := advokistOffer(t, []protocol.PlayerView{newSeat(0), newSeat(1)}, []protocol.CardView{hangarback, memnite}, advokistRow)
	if got := pick(heuristic.New()); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want the offer declined: the bar costs an 11-power attack", got)
	}
	if got := pick(counterOffersFree()); got == "choose nothing" {
		t.Errorf("with CounterOfferBarsAttacks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With three opponents and one small creature the bar costs a third of a
// 2-power hit, so the counters are still worth taking.
func TestTheBotTakesAdvokistsCountersWhenItLosesLittle(t *testing.T) {
	bear := creature(cardID(1), 0, "Grizzly Bears", 2, 2)
	pick := advokistOffer(t, []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}, []protocol.CardView{bear}, advokistRow)
	if got := pick(heuristic.New()); got != "choose Grizzly Bears" {
		t.Errorf("the heuristic chose %q, want the counters on the Bears", got)
	}
}

// Agitator Ant's goad forces an attack instead of barring one: no charge.
func TestTheBotStillTakesAgitatorAntsCountersWithABigBoard(t *testing.T) {
	hangarback := creature(cardID(1), 0, "Hangarback Walker", 11, 11)
	pick := advokistOffer(t, []protocol.PlayerView{newSeat(0), newSeat(1)}, []protocol.CardView{hangarback},
		"Agitator Ant — each player may put two +1/+1 counters on a creature they control; goad each creature that had counters put on it this way")
	if got := pick(heuristic.New()); got != "choose Hangarback Walker" {
		t.Errorf("the heuristic chose %q, want the Ant's counters taken", got)
	}
}

// Noble Heritage's protection keeps the bot's damage off its controller
// the same way.
func TestTheBotDeclinesNobleHeritagesCountersHeadsUp(t *testing.T) {
	hangarback := creature(cardID(1), 0, "Hangarback Walker", 11, 11)
	memnite := creature(cardID(2), 0, "Memnite", 1, 1)
	pick := advokistOffer(t, []protocol.PlayerView{newSeat(0), newSeat(1)}, []protocol.CardView{hangarback, memnite},
		"Noble Heritage — each player may put two +1/+1 counters on a creature they control; you gain protection from each opponent who does")
	if got := pick(heuristic.New()); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want Noble Heritage's offer declined", got)
	}
}
