package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// beneficial_rows_test.go is #6715's Config.PriceBeneficialRows: an
// activation's Beneficial pick, and Liliana's sign, by who gets the help.

func noBeneficialRows() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceBeneficialRows = false
	return heuristic.NewWithConfig(c)
}

const fertilidRow = "Fertilid: {1}{G}, Remove a +1/+1 counter from this creature: Target player searches their library for a basic land card, puts it onto the battlefield tapped, then shuffles."

// fertilid is the bot's Fertilid with its row's player clause declared
// Beneficial, as the catalog now declares it.
func fertilid(id string) protocol.CardView {
	c := creature(id, 0, "Fertilid", 2, 2)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: fertilidRow[len("Fertilid: "):], ManaCost: "{1}{G}", TargetMode: "player",
		LegalTargets: &protocol.LegalTargetsView{Players: []string{seatID(0).String(), seatID(1).String()}, Min: 1, Max: 1, Beneficial: true},
	}}
	return c
}

// The judged window: Fertilid at an opponent ramps them, so it is priced
// below passing. Off, it was the bot's best move.
func TestFertilidDoesNotRampAnOpponent(t *testing.T) {
	f := fertilid(cardID(1))
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(f), withTurn(6, 0, "precombat_main"))
	opp := activateMove(t, 0, f.InstanceID, fertilidRow+" targeting opponent", nil, playerTarget(1))
	self := activateMove(t, 0, f.InstanceID, fertilidRow+" targeting itself", nil, playerTarget(0))
	in := input(0, view, passMove(0), opp, self)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == fertilidRow+" targeting opponent" {
		t.Errorf("the heuristic chose %q: it ramps an opponent", got)
	}
	if got := chose(t, in, decide(t, noBeneficialRows(), in)); got != fertilidRow+" targeting opponent" {
		t.Errorf("with PriceBeneficialRows off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

const renewRow = "Qarsi Revenant: Renew — {2}{B}, Exile this card from your graveyard: Put a flying counter, a deathtouch counter, and a lifelink counter on target creature. Activate only as a sorcery."

// Renew from the graveyard (a zone ability) goes on the bot's own
// creature, not an opponent's bigger Massacre Wurm.
func TestRenewGoesOnItsOwnCreature(t *testing.T) {
	rev := creature(cardID(1), 0, "Qarsi Revenant", 3, 3)
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	wurm := creature(cardID(3), 1, "Massacre Wurm", 6, 5)
	rev.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: renewRow[len("Qarsi Revenant: "):], ManaCost: "{2}{B}", TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Cards: []string{mine.InstanceID, wurm.InstanceID}, Min: 1, Max: 1, Beneficial: true},
	}}
	view := newView([]protocol.PlayerView{newSeat(0, withGraveyard(rev)), newSeat(1)},
		withBattlefield(mine, wurm), withTurn(6, 0, "precombat_main"))
	onWurm := activateMove(t, 0, rev.InstanceID, renewRow+" targeting Massacre Wurm", nil, cardTarget(wurm.InstanceID))
	onMine := activateMove(t, 0, rev.InstanceID, renewRow+" targeting Edgar Markov", nil, cardTarget(mine.InstanceID))
	in := input(0, view, onWurm, onMine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != renewRow+" targeting Edgar Markov" {
		t.Errorf("the heuristic chose %q, want its own Edgar Markov", got)
	}
	if got := chose(t, in, decide(t, noBeneficialRows(), in)); got != renewRow+" targeting Massacre Wurm" {
		t.Errorf("with PriceBeneficialRows off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// lilianaSign is the −3's "+X/+X or -X/-X" prompt about subject.
func lilianaSign(subject protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(subject), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "sign", Kind: "option_pick", Chooser: seatID(0).String(),
			Reason:      "Liliana of the Dark Realms — +X/+X or -X/-X, where X is the number of Swamps you control?",
			Subject:     &subject,
			PickOptions: []protocol.PickOptionView{{Label: "+X/+X"}, {Label: "-X/-X"}},
		}))
}

func TestLilianaShrinksAnOpponentsCreatureAndPumpsItsOwn(t *testing.T) {
	for _, tc := range []struct {
		controller int
		want       string
	}{{1, "-X/-X"}, {0, "+X/+X"}} {
		c := creature(cardID(2), tc.controller, "Lotus Cobra", 2, 1)
		in := input(0, lilianaSign(c),
			choiceMove(t, 0, "sign", "+X/+X", map[string]any{"option_index": 0}),
			choiceMove(t, 0, "sign", "-X/-X", map[string]any{"option_index": 1}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("seat %d's creature: the heuristic chose %q, want %q", tc.controller, got, tc.want)
		}
	}
}

// #9522: at a Two-Headed Giant table the bot's own creature comes first,
// then the teammate's, and an opponent's alone is passed on.
func TestRenewHelpsTheTeammateBeforeAnOpponent(t *testing.T) {
	rev := creature(cardID(1), 0, "Qarsi Revenant", 3, 3)
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	mates := creature(cardID(3), 1, "Serra Angel", 4, 4)
	theirs := creature(cardID(4), 2, "Llanowar Elves", 1, 1)
	rev.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: renewRow[len("Qarsi Revenant: "):], ManaCost: "{2}{B}", TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Cards: []string{mine.InstanceID, mates.InstanceID, theirs.InstanceID}, Min: 1, Max: 1, Beneficial: true},
	}}
	seats := teamSeats(30, 30)
	withGraveyard(rev)(&seats[0])
	at := func(c protocol.CardView) legal.Move {
		return activateMove(t, 0, rev.InstanceID, renewRow+" targeting "+c.Name, nil, cardTarget(c.InstanceID))
	}
	for _, tc := range []struct {
		board []protocol.CardView
		want  string
	}{
		{[]protocol.CardView{theirs, mates, mine}, renewRow + " targeting Edgar Markov"},
		{[]protocol.CardView{theirs, mates}, renewRow + " targeting Serra Angel"},
		{[]protocol.CardView{theirs}, "Pass priority"},
	} {
		moves := []legal.Move{passMove(0)}
		for _, c := range tc.board {
			moves = append(moves, at(c))
		}
		in := input(0, newView(seats, withBattlefield(tc.board...), withTurn(6, 0, "postcombat_main")), moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("with %d creatures the heuristic chose %q, want %q", len(tc.board), got, tc.want)
		}
	}
}
