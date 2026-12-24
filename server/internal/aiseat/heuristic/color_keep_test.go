package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// color_keep_test.go is Config.PriceColorKeep (color_keep.go, #7696):
// data57's seed 7800205, turn 5. Selective Obliteration asked each player
// for a colour; a seat with Fandaniel, Telophoroi Ascian (mono-black) and
// Hazel of the Rootbloom (black-green) and two green cards in hand named
// green, and Fandaniel was exiled with Hazel.

const obliterationID = "00000000-0000-4000-8000-00000000c0b1"

func obliterationView(source string, sweep *protocol.SweepView) protocol.GameView {
	hand := withHand(
		colored(spell(cardID(90), 0, "Llanowar Loamspeaker", "{1}{G}"), "G"),
		colored(spell(cardID(91), 0, "Squirrel Sovereign", "{1}{G}"), "G"),
	)
	board := withBattlefield(append(ownIslands(100, 5),
		colored(creature(cardID(1), 0, "Fandaniel, Telophoroi Ascian", 9, 10), "B"),
		colored(creature(cardID(2), 0, "Hazel of the Rootbloom", 3, 5), "B", "G"),
		colored(creature(cardID(3), 1, "Ghostly Pilferer", 2, 1), "U"),
	)...)
	spellCard := protocol.CardView{
		InstanceID: obliterationID, Name: source, Controller: seatID(1).String(), Owner: seatID(1).String(),
		TypeLine: "Sorcery", ManaCost: "{3}{C}{C}",
		Purpose: &protocol.PurposeView{Sweep: sweep},
	}
	return newView([]protocol.PlayerView{newSeat(0, hand), newSeat(1)}, board,
		withTurn(5, 1, "precombat_main"),
		withStack(spellCard),
		withChoice(protocol.PendingChoiceView{
			ID: colorChoiceID, Kind: "choose_color",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Source: obliterationID, Reason: source + " — choose a color",
			ColorOptions: []string{"W", "U", "B", "R", "G"}, ColorPurpose: "benefit",
		}))
}

func TestSelectiveObliterationKeepsTheMonoBlackFandaniel(t *testing.T) {
	v := obliterationView("Selective Obliteration", &protocol.SweepView{Matches: "all_permanents", How: "exile", Partial: true})
	in := input(0, v, colorMoves(t, 0)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose B" {
		t.Errorf("Selective Obliteration named %q; black keeps the 9/10 Fandaniel and every other answer exiles it", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceColorKeep = false })
	if got := chose(t, in, decide(t, off, in)); got != "choose G" {
		t.Errorf("with PriceColorKeep off the heuristic named %q; the test no longer shows the difference", got)
	}
}

// A benefit colour from a source that is not a "keep only this colour"
// sweep is left to the benefit arm: the hand's colour leads.
func TestColorKeepLeavesAnAnthemToTheHand(t *testing.T) {
	v := obliterationView("Heraldic Banner", nil)
	in := input(0, v, colorMoves(t, 0)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose G" {
		t.Errorf("an anthem's colour named %q; with no sweep the hand's green should lead", got)
	}
}

// With nothing of exactly one colour on its board the bot still names its
// hand's colour.
func TestColorKeepFallsBackToTheHandWithNothingToKeep(t *testing.T) {
	v := obliterationView("Selective Obliteration", &protocol.SweepView{Matches: "all_permanents", How: "exile", Partial: true})
	cards := v.Battlefield.Cards[:0]
	for _, c := range v.Battlefield.Cards {
		if c.Name != "Fandaniel, Telophoroi Ascian" {
			cards = append(cards, c)
		}
	}
	v.Battlefield.Cards = cards
	in := input(0, v, colorMoves(t, 0)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose G" {
		t.Errorf("with only a multicoloured creature at stake the bot named %q, want its hand's green", got)
	}
}

func TestPriceColorKeepIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceColorKeep {
		t.Error("PriceColorKeep is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceColorKeep {
		t.Error("PriceColorKeep is on in BaselineConfig")
	}
}
