package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9046, judged111 seed 11110502 round 8: Necromantic Selection's return
// pick over the cards its wipe put into several graveyards. Every card was
// the flat "choose cards" 0.50, so the enumerator's first, Tower Winder
// (1/1), stood over Endbringer. With PricePutsFromAnyGraveyard the best
// body is put, from the bot's own graveyard or an opponent's. (A pick whose
// candidates are all in the bot's own graveyard was already read by
// valueTakenFromGraveyard.)
func necromanticChoice(t *testing.T, cards ...protocol.CardView) func(on bool) string {
	t.Helper()
	const choiceID = "choice-necromantic"
	me, them := newSeat(0), newSeat(1)
	for _, c := range cards {
		if c.Owner == seatID(0).String() {
			me.Graveyard.Cards = append(me.Graveyard.Cards, c)
		} else {
			them.Graveyard.Cards = append(them.Graveyard.Cards, c)
		}
	}
	me.Graveyard.Count, them.Graveyard.Count = len(me.Graveyard.Cards), len(them.Graveyard.Cards)
	ch := handChoice(choiceID, "Necromantic Selection — return a creature card put into a graveyard this way to the battlefield under your control", 1, 1, cards...)
	ch.ChooseDestination = "battlefield"
	ch.FromPlayer = ""
	v := newView([]protocol.PlayerView{me, them}, withBattlefield(lands(5)...), withChoice(ch))
	in := input(0, v)
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "return "+c.Name, ids(c.InstanceID)))
	}
	return func(on bool) string {
		cfg := heuristic.DefaultConfig()
		cfg.PricePutsFromAnyGraveyard = on
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
}

func TestNecromanticSelectionReturnsTheBestBody(t *testing.T) {
	winder := creature(cardID(1), 0, "Tower Winder", 1, 1)
	winder.ManaCost = "{3}{U}"
	endbringer := creature(cardID(2), 0, "Endbringer", 5, 5)
	endbringer.ManaCost = "{5}{C}"
	pick := necromanticChoice(t, winder, endbringer)
	if got := pick(true); got != "return Endbringer" {
		t.Fatalf("chose %q, want Endbringer", got)
	}
}

// 11110506 round 15: the best body is an opponent's (Benthic Anomaly), and
// the pick puts it under the bot's control.
func TestNecromanticSelectionTakesAnOpponentsBody(t *testing.T) {
	reaper := creature(cardID(1), 0, "Cemetery Reaper", 2, 2)
	reaper.ManaCost = "{1}{B}{B}"
	anomaly := creature(cardID(2), 1, "Benthic Anomaly", 9, 10)
	anomaly.ManaCost = "{7}{U}"
	pick := necromanticChoice(t, reaper, anomaly)
	if got := pick(true); got != "return Benthic Anomaly" {
		t.Fatalf("chose %q, want Benthic Anomaly", got)
	}
	// Off, candidates in two graveyards are read by nothing: the flat 0.50
	// leaves the enumerator's first.
	if got := pick(false); got != "return Cemetery Reaper" {
		t.Fatalf("switch off chose %q, want the enumerator's first", got)
	}
}
