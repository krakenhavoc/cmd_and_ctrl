package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// testProtocolChoosePlayerThen is a keyed ChoosePlayer continuation that
// does nothing (#4253 retired the closure Then).
var testProtocolChoosePlayerThen = game.RegisterOptionPickThen("test/4253-protocol-choose-player",
	func(*game.Game, game.OptionPicked) error { return nil })

// testProtocolNoopTail is a keyed "then" that does nothing, for prompts
// whose continuation is beside the point (#4253 retired their closure Then).
var testProtocolNoopTail = game.RegisterTail("test/4253-protocol-noop", func(*game.Game, game.TailOutcome) error { return nil })

// choose_player_view_test.go — #929 on the wire.
//
// A choose-a-player prompt is the one Options-bearing prompt with
// NOTHING to hide: its branches are seats, and who is seated is public
// (CR 400.2). So the assertion here is the mirror image of
// option_pick_view_test.go's — every viewer sees the same seat names,
// the redaction pass drops nothing, and no card IDs ride along that a
// viewer could correlate later.
func TestChoosePlayerPromptShowsEverySeatToEveryViewer(t *testing.T) {
	g := buildThreeSeatGame(t)
	chooser := g.Seats[0]
	g.WithWriteLock(func() {
		g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
			Chooser:  chooser.ID,
			Among:    []uuid.UUID{g.Seats[1].ID, g.Seats[2].ID},
			Question: "Slithermuse — choose an opponent",
			ThenKey:  testProtocolChoosePlayerThen,
		})
	})

	for _, viewer := range g.Seats {
		got := FilterViewFor(ViewOfGame(g), viewer.ID.String())
		c := choiceFor(t, got, string(game.PendingChoiceOptionPick))
		if len(c.PickOptions) != 2 {
			t.Fatalf("viewer %s sees %d options, want both seats", viewer.Name, len(c.PickOptions))
		}
		for i, want := range []string{g.Seats[1].Name, g.Seats[2].Name} {
			if c.PickOptions[i].Label != want {
				t.Errorf("viewer %s option %d = %q, want %q",
					viewer.Name, i, c.PickOptions[i].Label, want)
			}
			if len(c.PickOptions[i].Cards) != 0 {
				t.Errorf("a seat option carries no cards: %+v", c.PickOptions[i])
			}
		}
		if c.Chooser != chooser.ID.String() {
			t.Errorf("the prompt names its chooser: %q", c.Chooser)
		}
	}
}

// #3615: what the card does to the chosen seat rides the prompt as
// control_purpose, for every viewer (it is the card's printed text), and
// a prompt that names none carries none.
func TestChoosePlayerPromptCarriesItsPurpose(t *testing.T) {
	for _, purpose := range []game.ControlPurpose{game.ControlForHarm, game.ControlForBenefit, ""} {
		g := buildThreeSeatGame(t)
		g.WithWriteLock(func() {
			g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
				Chooser:  g.Seats[0].ID,
				Among:    []uuid.UUID{g.Seats[1].ID, g.Seats[2].ID},
				Question: "Myrkul's Edict — choose an opponent; that player sacrifices a creature",
				Purpose:  purpose,
				ThenKey:  testProtocolChoosePlayerThen,
			})
		})
		for _, viewer := range g.Seats {
			c := choiceFor(t, FilterViewFor(ViewOfGame(g), viewer.ID.String()), string(game.PendingChoiceOptionPick))
			if c.ControlPurpose != string(purpose) {
				t.Errorf("purpose %q: viewer %s sees control_purpose %q", purpose, viewer.Name, c.ControlPurpose)
			}
		}
	}
}
