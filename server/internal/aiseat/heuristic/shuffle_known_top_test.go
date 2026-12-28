package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shuffle_known_top_test.go — #9776: a move that searches the bot's own
// library and shuffles it gives up the top card the bot knows. look19's
// curated seed 1190002, turn 5: Oracle of Mul Daya showed Avenger of
// Zendikar, and Sakura-Tribe Elder's search shuffled it away.

// withKnownTop is seat 0's library as its own view shows it under Oracle
// of Mul Daya: 60 cards listed by place, the top one named. A nil top
// leaves every card nameless.
func withKnownTop(top *protocol.CardView) seatOpt {
	return func(p *protocol.PlayerView) {
		cards := make([]protocol.CardView, 60)
		for i := range cards {
			cards[i] = protocol.CardView{InstanceID: cardID(700 + i), Owner: p.ID}
		}
		if top != nil {
			c := *top
			c.InstanceID, c.Owner, c.Controller, c.KnownByYou = cardID(759), p.ID, "", true
			cards[59] = c
		}
		p.Library = protocol.ZoneView{Kind: "library", Owner: p.ID, Count: 60, Cards: cards}
	}
}

func avengerCard() *protocol.CardView {
	c := creature(cardID(759), 0, "Avenger of Zendikar", 5, 5)
	c.ManaCost, c.TypeLine = "{5}{G}{G}", "Creature — Elemental"
	return &c
}

func forestCard() *protocol.CardView {
	c := land(cardID(759), 0)
	c.Name, c.TypeLine = "Forest", "Basic Land — Forest"
	return &c
}

// shuffleWindow is seat 0's precombat main with `lands` lands and a
// fetch, its library's top as given, plus any extra cards and moves.
func shuffleWindow(t *testing.T, lands int, top *protocol.CardView, extra func(*protocol.GameView, *aiseat.Input)) aiseat.Input {
	t.Helper()
	misty := fetchLand(cardID(1), 1)
	bf := append([]protocol.CardView{misty}, manaLands(lands, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withKnownTop(top)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"))
	in := input(0, v, passMove(0), fetchMove(t, misty.InstanceID))
	if extra != nil {
		extra(&in.View, &in)
	}
	return in
}

func shuffleRank(t *testing.T, cfg heuristic.Config, in aiseat.Input, i int) (float64, string) {
	t.Helper()
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == i {
			return c.Value, c.Reason
		}
	}
	t.Fatalf("move %d not ranked", i)
	return 0, ""
}

func shuffleConfigs() (on, off heuristic.Config) {
	on = heuristic.DefaultConfig()
	on.ShuffleReadsKnownTop = true
	off = on
	off.ShuffleReadsKnownTop = false
	return on, off
}

func TestAFetchIsChargedTheKnownTopItShufflesAway(t *testing.T) {
	on, off := shuffleConfigs()
	in := shuffleWindow(t, 5, avengerCard(), nil)
	a, why := shuffleRank(t, on, in, 1)
	b, _ := shuffleRank(t, off, in, 1)
	if a >= b-0.5 {
		t.Errorf("Avenger of Zendikar on top: the fetch is %.2f on, %.2f off; want it charged the Avenger", a, b)
	}
	if !strings.Contains(why, "shuffles away Avenger of Zendikar") {
		t.Errorf("reason %q does not name the card", why)
	}
}

func TestAFetchIsNotCreditedForADeadTop(t *testing.T) {
	// A top worse than average is no credit: drawValue prices some good
	// cards low (Black Market Connections), and the credit took Forge's
	// exile over Eternal Witness in judged-282389fa-2543-s1.
	on, off := shuffleConfigs()
	in := shuffleWindow(t, 14, forestCard(), nil)
	if a, b := shuffleMust(shuffleRank(t, on, in, 1)), shuffleMust(shuffleRank(t, off, in, 1)); a != b {
		t.Errorf("a Forest on top at 14 lands: the fetch is %.2f on, %.2f off; want the same", a, b)
	}
}

func TestAShuffleWithNoKnownTopIsPricedAsBefore(t *testing.T) {
	on, off := shuffleConfigs()
	in := shuffleWindow(t, 5, nil, nil)
	if a, b := shuffleMust(shuffleRank(t, on, in, 1)), shuffleMust(shuffleRank(t, off, in, 1)); a != b {
		t.Errorf("no known top: the fetch is %.2f on, %.2f off; want the same", a, b)
	}
	// While the bot handles its library (a search pending), the cards on
	// show are about to move, and none is read.
	in = shuffleWindow(t, 5, avengerCard(), func(v *protocol.GameView, _ *aiseat.Input) {
		v.PendingChoices = []protocol.PendingChoiceView{{ID: "s", Kind: "search_library", Chooser: seatID(0).String()}}
	})
	if a, b := shuffleMust(shuffleRank(t, on, in, 1)), shuffleMust(shuffleRank(t, off, in, 1)); a != b {
		t.Errorf("a search pending: the fetch is %.2f on, %.2f off; want the same", a, b)
	}
}

func shuffleMust(v float64, _ string) float64 { return v }

func TestAnOptionalSearchKeepsTheKnownTop(t *testing.T) {
	on, off := shuffleConfigs()
	solemn := creature(cardID(30), 0, "Solemn Simulacrum", 2, 2)
	ask := func(v *protocol.GameView, in *aiseat.Input) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, solemn)
		v.PendingChoices = []protocol.PendingChoiceView{{
			ID: "c", Kind: "confirm", Chooser: seatID(0).String(), Source: solemn.InstanceID,
			Reason: "Solemn Simulacrum — search for a basic land?",
		}}
		in.Moves = []legal.Move{
			choiceMove(t, 0, "c", "Solemn Simulacrum — search for a basic land?: yes", map[string]any{"apply": true}),
			choiceMove(t, 0, "c", "Solemn Simulacrum — search for a basic land?: no", map[string]any{"apply": false}),
		}
	}
	in := shuffleWindow(t, 11, avengerCard(), ask)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); !strings.HasSuffix(got, "yes") {
		t.Fatalf("switch off: chose %q; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); !strings.HasSuffix(got, "no") {
		t.Errorf("Avenger on top at 11 lands: chose %q, want the search declined", got)
	}
	// With nothing known on top, the search is taken.
	in = shuffleWindow(t, 11, nil, ask)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); !strings.HasSuffix(got, "yes") {
		t.Errorf("no known top: chose %q, want the search", got)
	}
}

func TestASearchSpellIsChargedTheKnownTop(t *testing.T) {
	on, off := shuffleConfigs()
	cultivate := protocol.CardView{
		InstanceID: cardID(40), Name: "Cultivate", Owner: seatID(0).String(), TypeLine: "Sorcery",
		ManaCost: "{2}{G}", KnownByYou: true,
		Purpose: &protocol.PurposeView{SearchesLibrary: true, Lands: 1},
	}
	cast := func(v *protocol.GameView, in *aiseat.Input) {
		v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: v.Seats[0].ID, Count: 1, Cards: []protocol.CardView{cultivate}}
		in.Moves = append(in.Moves, castMove(t, 0, cultivate.InstanceID, "Cast Cultivate"))
	}
	in := shuffleWindow(t, 5, avengerCard(), cast)
	a, _ := shuffleRank(t, on, in, 2)
	b, _ := shuffleRank(t, off, in, 2)
	if a >= b {
		t.Errorf("Avenger on top: Cultivate is %.2f on, %.2f off; want it charged", a, b)
	}
}

// --- #9816: Mystic Forge's exile of the top card it shows ---------------

const forgeExileLabel = "{T}, Pay 1 life: Exile the top card of your library."

// forgeWindow is seat 0's precombat main at `life` with `lands` lands and
// Mystic Forge, the top of its library as given, pass and the Forge's
// exile on offer.
func forgeWindow(t *testing.T, lands, life int, label string, top *protocol.CardView) aiseat.Input {
	t.Helper()
	forge := protocol.CardView{
		InstanceID: cardID(2), Name: "Mystic Forge", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{4}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:1", Label: label, TapCost: true, LifeCost: 1}},
	}
	bf := append([]protocol.CardView{forge}, manaLands(lands, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withKnownTop(top)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	exile := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Mystic Forge: " + label, Source: uuid.MustParse(forge.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": forge.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Life: 1},
	}
	return input(0, v, passMove(0), exile)
}

func witnessCard() *protocol.CardView {
	c := creature(cardID(759), 0, "Eternal Witness", 2, 1)
	c.ManaCost, c.TypeLine = "{1}{G}{G}", "Creature — Human Shaman"
	return &c
}

func TestMysticForgeKeepsAGoodTopItCanSee(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.ExileTopReadsKnownTop = false
	in := forgeWindow(t, 6, 13, forgeExileLabel, witnessCard())
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); !strings.HasPrefix(got, "Mystic Forge") {
		t.Fatalf("switch off: chose %q; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); got != "Pass priority" {
		t.Errorf("Eternal Witness on top: chose %q, want it kept for the draw", got)
	}
	// A dead land on top at 14 lands is still exiled, priced as before.
	in = forgeWindow(t, 14, 30, forgeExileLabel, forestCard())
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); !strings.HasPrefix(got, "Mystic Forge") {
		t.Errorf("a Forest on top at 14 lands: chose %q, want it exiled", got)
	}
	if a, b := shuffleMust(shuffleRank(t, on, in, 1)), shuffleMust(shuffleRank(t, off, in, 1)); a != b {
		t.Errorf("a Forest on top at 14 lands: the exile is %.2f on, %.2f off; want the same", a, b)
	}
	// A row that gives the exiled card back (Ugin's +1) is not charged.
	ugin := "+1: Exile the top card of your library face down and look at it. When that token leaves the battlefield, put the exiled card into your hand."
	in = forgeWindow(t, 6, 30, ugin, witnessCard())
	if a, b := shuffleMust(shuffleRank(t, on, in, 1)), shuffleMust(shuffleRank(t, off, in, 1)); a != b {
		t.Errorf("a row that returns the card: %.2f on, %.2f off; want the same", a, b)
	}
}
