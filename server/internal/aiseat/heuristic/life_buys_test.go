package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_buys_test.go covers Config.PriceLifeBuys (#6713): life paid is
// priced by what it buys. Each position is a window of #3615's round 9
// judged wrong blind.

func freeLife() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceLifeBuys = false
	return c
}

const beledrosUntap = "Beledros Witherbloom: Pay 10 life: Untap all lands you control."

// beledrosBoard is seat 0's main phase with Beledros and six tapped
// lands, holding `hand`.
func beledrosBoard(life int, hand ...protocol.CardView) protocol.GameView {
	b := creature(cardID(1), 0, "Beledros Witherbloom", 4, 4, keywords("flying"))
	b.ManaCost = "{5}{B}{G}"
	b.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Pay 10 life: Untap all lands you control.", LifeCost: 10,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, UntapsLands: true},
	}}
	board := []protocol.CardView{b}
	for i := range 6 {
		board = append(board, land(cardID(100+i), 0, tapped()))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1)},
		withTurn(9, 0, "precombat_main"), withBattlefield(board...))
}

func artifactCard(id, name, cost string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: name, TypeLine: "Artifact", ManaCost: cost,
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
	}
}

// B 5015 sw, seq 586 and B 5010 sw, seq 932: ten life to untap the
// lands for Swiftfoot Boots, or for Arcane Signet at 17.
func TestBeledrosUntapIsPricedByWhatTheManaCasts(t *testing.T) {
	cases := []struct {
		name string
		life int
		hand []protocol.CardView
		want bool
	}{
		{"Swiftfoot Boots at 27", 27, []protocol.CardView{artifactCard(cardID(20), "Swiftfoot Boots", "{2}")}, false},
		{"Arcane Signet at 17", 17, []protocol.CardView{artifactCard(cardID(20), "Arcane Signet", "{2}")}, false},
		{"nothing to cast at 40", 40, nil, false},
		{"two six-drops at 40", 40, []protocol.CardView{
			creature(cardID(20), 0, "Big", 6, 6), creature(cardID(21), 0, "Bigger", 6, 6),
		}, true},
	}
	for _, tc := range cases {
		for i := range tc.hand {
			if tc.hand[i].TypeLine != "Artifact" {
				tc.hand[i].ManaCost = "{4}{G}{G}"
			}
		}
		in := input(0, beledrosBoard(tc.life, tc.hand...), passMove(0),
			activateMove(t, 0, cardID(1), beledrosUntap, payLife(10)))
		got := chose(t, in, decide(t, heuristic.New(), in))
		if (got == beledrosUntap) != tc.want {
			t.Errorf("%s: chose %q, want untap=%v", tc.name, got, tc.want)
		}
	}
	// The old price paid for the Boots.
	in := input(0, beledrosBoard(27, artifactCard(cardID(20), "Swiftfoot Boots", "{2}")), passMove(0),
		activateMove(t, 0, cardID(1), beledrosUntap, payLife(10)))
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(freeLife()), in)); got != beledrosUntap {
		t.Errorf("freelife chose %q; the old price untapped for the Boots", got)
	}
}

// sylvanBoard is seat 0's draw step holding `held` cards, asked whether
// to pay 4 life to keep one.
func sylvanBoard(t *testing.T, life, held int) (protocol.GameView, []legal.Move) {
	var hand []protocol.CardView
	for i := range held {
		hand = append(hand, creature(cardID(200+i), 0, "Bear", 2, 2))
	}
	const id = "sylvan-keep"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...)), newSeat(1)},
		withTurn(9, 0, "draw"), withBattlefield(lands(6)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Sylvan Library — Bear: pay 4 life to keep it?", AcceptLabel: "Pay 4 life", DeclineLabel: "Put it on top",
			LifeCost: 4, AcceptKeepsCard: true,
		}))
	pay := true
	no := false
	yes := choiceMove(t, 0, id, "Pay 4 life", map[string]any{"apply": pay})
	yes.Cost = payLife(4)
	decline := choiceMove(t, 0, id, "Put it on top", map[string]any{"apply": no})
	return v, []legal.Move{yes, decline}
}

// B 5008 sw, seq 609 and 423: Sylvan Library's 4 life paid at 30 and 36
// holding 10 and 8 cards, which cleanup then discarded.
func TestSylvanLibraryKeepsOnlyWhatTheHandHasRoomFor(t *testing.T) {
	cases := []struct {
		life, held int
		want       bool
	}{
		{30, 10, false},
		{36, 9, false},
		{36, 5, true},
	}
	for _, tc := range cases {
		v, moves := sylvanBoard(t, tc.life, tc.held)
		in := input(0, v, moves...)
		got := chose(t, in, decide(t, heuristic.New(), in))
		if (got == "Pay 4 life") != tc.want {
			t.Errorf("at %d life holding %d: chose %q, want pay=%v", tc.life, tc.held, got, tc.want)
		}
	}
	v, moves := sylvanBoard(t, 30, 10)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(freeLife()), in)); got != "Pay 4 life" {
		t.Errorf("freelife chose %q; the old price paid at a full hand", got)
	}
}

// A 5007 sw, seq 1523: Feed the Swarm on a Sun Titan at 6 life loses
// the caster its last 6.
func TestFeedTheSwarmIsChargedTheLifeItLoses(t *testing.T) {
	feed := protocol.CardView{
		InstanceID: cardID(30), Name: "Feed the Swarm", TypeLine: "Sorcery", ManaCost: "{1}{B}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{LosesLifeTargetManaValue: true},
	}
	titan := creature(cardID(40), 1, "Sun Titan", 6, 6, keywords("vigilance"))
	titan.ManaCost = "{4}{W}{W}"
	const label = "Cast Feed the Swarm"
	for _, tc := range []struct {
		life int
		want bool
	}{{6, false}, {30, true}} {
		v := newView([]protocol.PlayerView{newSeat(0, withLife(tc.life), withHand(feed)), newSeat(1)},
			withTurn(9, 0, "precombat_main"), withBattlefield(append(lands(4), titan)...))
		in := input(0, v, passMove(0), castMove(t, 0, cardID(30), label, cardTarget(cardID(40))))
		got := chose(t, in, decide(t, heuristic.New(), in))
		if (got == label) != tc.want {
			t.Errorf("at %d life: chose %q, want cast=%v", tc.life, got, tc.want)
		}
	}
}
