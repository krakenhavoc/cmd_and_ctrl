package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// vote_test.go — ADR 0146: how the bot casts a ballot.

func ballotInput(t *testing.T, vote protocol.CouncilVoteView, options []protocol.PickOptionView, cards ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-ballot"
	vote.Voter = seatID(0).String()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...),
		withChoice(protocol.PendingChoiceView{
			ID:          choiceID,
			Kind:        "option_pick",
			Chooser:     seatID(0).String(),
			Reason:      "a vote",
			PickOptions: options,
			CouncilVote: &vote,
		}))
	var moves []legal.Move
	for i, o := range options {
		moves = append(moves, choiceMove(t, 0, choiceID, o.Label, map[string]any{"option_index": i}))
	}
	return input(0, v, moves...)
}

func words(labels ...string) []protocol.PickOptionView {
	out := make([]protocol.PickOptionView, len(labels))
	for i, l := range labels {
		out[i] = protocol.PickOptionView{Label: l}
	}
	return out
}

// The vote's controller votes for what the card says it wants; an
// opponent votes for what the card says an opponent wants.
func TestHeuristicVotesForItsSidesWord(t *testing.T) {
	vote := protocol.CouncilVoteView{
		Options: []string{"time", "knowledge"}, Tally: []int{0, 0}, Offered: []int{0, 1},
		ForController: []int{2, 1}, ForOpponents: []int{0, 1},
	}
	vote.Controller = seatID(0).String()
	in := ballotInput(t, vote, words("time", "knowledge"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "time" {
		t.Errorf("the caster's bot voted %q, want time", got)
	}
	vote.Controller = seatID(1).String()
	in = ballotInput(t, vote, words("time", "knowledge"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "knowledge" {
		t.Errorf("an opponent's bot voted %q, want knowledge", got)
	}
}

// An optional extra vote is cast, not declined.
func TestHeuristicCastsItsExtraVote(t *testing.T) {
	vote := protocol.CouncilVoteView{
		Options: []string{"evidence", "bribery"}, Tally: []int{0, 1}, Offered: []int{0, 1, -1},
		ForController: []int{1, 2}, ForOpponents: []int{1, 0}, Optional: true,
	}
	vote.Controller = seatID(0).String()
	in := ballotInput(t, vote, words("evidence", "bribery", "Don't vote again"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "bribery" {
		t.Errorf("the bot answered its extra vote with %q, want bribery", got)
	}
}

// An object vote: the most valuable permanent the bot doesn't control,
// never its own.
func TestHeuristicVotesToExileTheirBestPermanent(t *testing.T) {
	small := creature("c-small", 1, "Small", 1, 1)
	big := creature("c-big", 1, "Big", 6, 6)
	mine := creature("c-mine", 0, "Mine", 8, 8)
	vote := protocol.CouncilVoteView{
		Options: []string{"Small", "Big", "Mine"}, Tally: []int{0, 0, 0}, Offered: []int{0, 1, 2},
	}
	vote.Controller = seatID(1).String()
	opts := []protocol.PickOptionView{
		{Label: "Small", Cards: []protocol.CardView{small}},
		{Label: "Big", Cards: []protocol.CardView{big}},
		{Label: "Mine", Cards: []protocol.CardView{mine}},
	}
	in := ballotInput(t, vote, opts, small, big, mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Big" {
		t.Errorf("the bot voted for %q, want their biggest permanent", got)
	}
}

// A vote over cards in a graveyard (Custodi Squire, `council_vote.zone`):
// the cards return to the vote's controller, so its bot votes for the best
// card and an opponent's bot for the worst. None of the cards is on the
// battlefield, which is how the bot tells this from a removal vote.
func TestHeuristicVotesForCardsInAGraveyardBySide(t *testing.T) {
	small := creature("g-small", 0, "Small", 1, 1)
	big := creature("g-big", 0, "Big", 6, 6)
	opts := []protocol.PickOptionView{
		{Label: "Small", Cards: []protocol.CardView{small}},
		{Label: "Big", Cards: []protocol.CardView{big}},
	}
	vote := protocol.CouncilVoteView{
		Options: []string{"Small", "Big"}, Tally: []int{0, 0}, Offered: []int{0, 1}, Zone: "graveyard",
	}
	vote.Controller = seatID(0).String()
	in := ballotInput(t, vote, opts)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Big" {
		t.Errorf("the controller's bot voted for %q, want its best card back", got)
	}
	vote.Controller = seatID(1).String()
	in = ballotInput(t, vote, opts)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Small" {
		t.Errorf("an opponent's bot voted for %q, want the card that helps the controller least", got)
	}
}

// A secret vote (ADR 0180): the bot sees a zero tally and only its own
// ballots, so it votes on the card's hints and the board alone. With
// `self_best` (Círdan) it votes for itself; on a vote for "up to one" it
// votes for nothing only when nothing of theirs is on offer.
func TestHeuristicVotesInASecretVote(t *testing.T) {
	me, them := seatID(0).String(), seatID(1).String()
	players := []protocol.PickOptionView{{Label: "Them", Player: them}, {Label: "Me", Player: me}}
	vote := protocol.CouncilVoteView{
		Options: []string{"Them", "Me"}, Tally: []int{0, 0}, Offered: []int{0, 1}, Secret: true, SelfBest: true,
	}
	vote.Controller = them
	in := ballotInput(t, vote, players)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Me" {
		t.Errorf("with self_best the bot voted for %q, want itself", got)
	}

	big := creature("s-big", 1, "Big", 6, 6)
	mine := creature("s-mine", 0, "Mine", 8, 8)
	opts := []protocol.PickOptionView{
		{Label: "Big", Cards: []protocol.CardView{big}},
		{Label: "Mine", Cards: []protocol.CardView{mine}},
		{Label: "No creature"},
	}
	vote = protocol.CouncilVoteView{
		Options: []string{"Big", "Mine"}, Tally: []int{0, 0}, Offered: []int{0, 1, -2}, Secret: true, Abstain: "No creature",
	}
	vote.Controller = them
	in = ballotInput(t, vote, opts, big, mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Big" {
		t.Errorf("the bot voted for %q, want their creature over nothing", got)
	}
	vote.Offered = []int{1, -2}
	in = ballotInput(t, vote, opts[1:], mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "No creature" {
		t.Errorf("with only its own creature on offer the bot voted for %q, want nothing", got)
	}
}

// #5948 Q3: a secret choice round. Call to the Void's "a creature you
// control" offers only the bot's own creatures, with no way to choose
// nothing: it gives up the least valuable. Itazura's number comes back as
// damage to whoever names the highest: the bot names 0.
func TestHeuristicAnswersASecretChoiceRound(t *testing.T) {
	them := seatID(1).String()
	small := creature("r-small", 0, "Small", 1, 1)
	big := creature("r-big", 0, "Big", 7, 7)
	opts := []protocol.PickOptionView{
		{Label: "Small", Cards: []protocol.CardView{small}},
		{Label: "Big", Cards: []protocol.CardView{big}},
	}
	vote := protocol.CouncilVoteView{
		Options: []string{"Small", "Big"}, Tally: []int{0, 0}, Offered: []int{0, 1}, Secret: true, Choice: true,
	}
	vote.Controller = them
	in := ballotInput(t, vote, opts, small, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Small" {
		t.Errorf("giving up one of its own creatures the bot chose %q, want the smaller", got)
	}

	pa := protocol.PayAmountView{Min: 0, Max: 1_000_000, NoMax: true, Unit: "other", Resource: "none", SelfDamage: true}
	r := rankAmounts(t, 40, pa, []int{0, 3, 1_000_000})
	if r[0] <= r[3] || r[0] <= r[1_000_000] {
		t.Errorf("Itazura's number: %v, want 0 on top", r)
	}
}

// #7026, 56206 A turn 21: the last voter sees an opponent's permanent and
// its own (a stolen Vraska) at one vote each. A vote for a third
// permanent makes a three-way tie that exiles all three, its own
// included; a vote for the opponent's makes it 2-1 and keeps its own.
func TestHeuristicLastVoteDoesNotTieItsOwnPermanentIn(t *testing.T) {
	me, caster, other := seatID(0).String(), seatID(1).String(), seatID(2).String()
	atraxa := creature("v-atraxa", 2, "Atraxa", 2, 2)
	insect := creature("v-insect", 2, "Dragon", 5, 5, keywords("flying"))
	vraska := creature("v-vraska", 0, "Vraska", 8, 8)
	opts := []protocol.PickOptionView{
		{Label: "Atraxa", Cards: []protocol.CardView{atraxa}},
		{Label: "Vraska", Cards: []protocol.CardView{vraska}},
		{Label: "Dragon", Cards: []protocol.CardView{insect}},
	}
	vote := protocol.CouncilVoteView{
		Controller: caster, Voter: me,
		Options: []string{"Atraxa", "Vraska", "Dragon"}, Tally: []int{1, 1, 0}, Offered: []int{0, 1, 2},
		Ballots: []protocol.CouncilBallotView{{Voter: caster, Option: 0}, {Voter: other, Option: 1}},
	}
	build := func() aiseat.Input {
		const choiceID = "choice-ballot"
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
			withBattlefield(atraxa, insect, vraska),
			withChoice(protocol.PendingChoiceView{
				ID: choiceID, Kind: "option_pick", Chooser: me, Reason: "a vote",
				PickOptions: opts, CouncilVote: &vote,
			}))
		var moves []legal.Move
		for i, o := range opts {
			moves = append(moves, choiceMove(t, 0, choiceID, o.Label, map[string]any{"option_index": i}))
		}
		return input(0, v, moves...)
	}
	in := build()
	// Seat 2 holds every opposing permanent and runs away from seat 1;
	// GradeLeaderBoost (#7213) would weigh its Dragon above the bot's
	// own Vraska. The tie rule is checked at the flat boost.
	flat := heuristic.DefaultConfig()
	flat.GradeLeaderBoost = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(flat), in)); got != "Atraxa" {
		t.Errorf("the last voter voted for %q, want Atraxa (2-1, keeping its own Vraska)", got)
	}
	c := flat
	c.VoteByResult = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Atraxa" {
		t.Errorf("with VoteByResult off the bot also voted Atraxa; the test no longer shows the difference")
	}
	// Not the last ballot: seat 2 has not voted yet, and the old rule holds.
	vote.Ballots = vote.Ballots[:1]
	vote.Tally = []int{1, 0, 0}
	in = build()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Vraska" {
		t.Errorf("the bot voted against its own Vraska")
	}
}
