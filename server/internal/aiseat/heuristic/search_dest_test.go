package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_dest_test.go pins Config.SearchReadsDest (#7184): a land search
// reads where the land goes (search_dest, search_enters_tapped).

func searchDestBlind() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchReadsDest = false
	return heuristic.NewWithConfig(off)
}

// kodamaBoard is judged-0ffa0b68-1280-s2 (judged23, seed 231000, table
// 10, round 8, atraxa-superfriends) cut down: Liliana, Dreadhorde General
// ({4}{B}{B}) and Assassin's Trophy ({B}{G}) in hand; untapped Hallowed
// Fountain, Swamp, Plains, Island, Mind Stone and Llanowar Elves; a
// Plains and two Swamps tapped. One more untapped Swamp casts Liliana
// this turn; the only green source is the Elves.
func kodamaBoard(landsPlayed int) (protocol.PlayerView, []protocol.CardView) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Liliana, Dreadhorde General", "{4}{B}{B}"),
		spell(cardID(2), 0, "Assassin's Trophy", "{B}{G}"),
	))
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, landsPlayed
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Hallowed Fountain", "Land — Plains Island", "{W|U}"),
		manaLand(cardID(21), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(22), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(23), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(24), 0, "Mind Stone", "Artifact", "{C}"),
		manaLand(cardID(25), 0, "Llanowar Elves", "Creature — Elf Druid", "{G}"),
		manaLand(cardID(26), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(27), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(28), 0, "Swamp", "Basic Land — Swamp", "{B}"),
	}
	for i := 6; i < len(bf); i++ {
		bf[i].Tapped = true
	}
	return seat, bf
}

func searchTo(t *testing.T, seat protocol.PlayerView, bf []protocol.CardView, reason, dest string, enterTapped bool) aiseat.Input {
	t.Helper()
	const choiceID = "reach"
	options := []protocol.CardView{
		manaLand(cardID(10), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(12), 0, "Plains", "Basic Land — Plains", "{W}"),
	}
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "search_library", Chooser: seatID(0).String(),
			Reason: reason, Options: options, SearchMax: 1,
			SearchDest: dest, SearchEntersTapped: enterTapped,
		}))
	in := input(0, v)
	for i := range options {
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "take "+options[i].Name,
			map[string]any{"card_ids": []string{options[i].InstanceID}}))
	}
	return in
}

// The window itself: Kodama's Reach's second basic goes to the hand
// after the land drop. The Swamp can't be played this turn, so it casts
// no Liliana; the Forest is the colour the deck lacks.
func TestKodamasReachHandBasicAfterTheLandDropTakesTheMissingColour(t *testing.T) {
	seat, bf := kodamaBoard(1)
	in := searchTo(t, seat, bf, "Kodama's Reach — basic land into your hand", "hand", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Forest" {
		t.Errorf("chose %q, want the Forest: the land drop is spent, so the Swamp casts nothing this turn", got)
	}
	if got := chose(t, in, decide(t, searchDestBlind(), in)); got != "take Swamp" {
		t.Errorf("SearchReadsDest off chose %q, want the Swamp's this-turn Liliana (the #7184 miss)", got)
	}
}

// Cultivate's first land goes onto the battlefield tapped: no option
// casts anything this turn, so the Swamp's "unlock" is not counted.
func TestCultivateTappedBasicTakesTheMissingColour(t *testing.T) {
	seat, bf := kodamaBoard(0)
	in := searchTo(t, seat, bf, "Cultivate — basic land onto the battlefield tapped", "battlefield", true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Forest" {
		t.Errorf("chose %q, want the Forest: a land put onto the battlefield tapped casts nothing this turn", got)
	}
	if got := chose(t, in, decide(t, searchDestBlind(), in)); got != "take Swamp" {
		t.Errorf("SearchReadsDest off chose %q, want the Swamp's this-turn bonus", got)
	}
}

// Controls: with the land drop left, a basic to hand is played this
// turn and casts Liliana; a land put onto the battlefield untapped (a
// fetch) does too. Both keep the Swamp.
func TestASearchedLandThatCanBeUsedThisTurnKeepsItsUnlock(t *testing.T) {
	seat, bf := kodamaBoard(0)
	in := searchTo(t, seat, bf, "Kodama's Reach — basic land into your hand", "hand", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Swamp" {
		t.Errorf("to hand with the land drop left chose %q, want the Swamp that casts Liliana now", got)
	}
	seat, bf = kodamaBoard(1)
	in = searchTo(t, seat, bf, "Fetchland — a basic land onto the battlefield", "battlefield", false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Swamp" {
		t.Errorf("onto the battlefield untapped chose %q, want the Swamp that casts Liliana now", got)
	}
}

// judged-4e4c3f58-458-s3 (judged24, seed 240609, table 6, round 3,
// atraxa-superfriends) cut down: Kodama's Reach's first basic, onto the
// battlefield tapped. Sunken Hollow, Drowned Catacomb and a Forest are
// out, Godless Shrine and Garruk ({2}{G}{G}{G}) are in hand, Atraxa
// ({G}{W}{U}{B}) is in the command zone. A Plains "unlocks" Atraxa next
// turn, but next turn's land drop, the Shrine, casts her too; only a
// Forest gives Garruk his green (Config.NextTurnHandLand).
func TestKodamasReachTappedBasicCountsNextTurnsLandDrop(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(1), 0, "Garruk, Primal Hunter", "{2}{G}{G}{G}"),
		func() protocol.CardView {
			c := manaLand(cardID(2), 0, "Godless Shrine", "Land — Plains Swamp", "{W|B}")
			entering("pay_life")(&c)
			return c
		}(),
	))
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
	cmdr := creature(cardID(999), 0, "Atraxa, Praetors' Voice", 4, 4, func(c *protocol.CardView) { c.ManaCost = "{G}{W}{U}{B}" })
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Sunken Hollow", "Land — Island Swamp", "{U|B}"),
		manaLand(cardID(21), 0, "Drowned Catacomb", "Land", "{U|B}"),
		manaLand(cardID(22), 0, "Forest", "Basic Land — Forest", "{G}"),
	}
	for i := range bf {
		bf[i].Tapped = true
	}
	in := searchTo(t, seat, bf, "Kodama's Reach — basic land onto the battlefield tapped", "battlefield", true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Forest" {
		t.Errorf("chose %q, want the Forest: the Shrine in hand casts Atraxa next turn anyway", got)
	}
	off := heuristic.DefaultConfig()
	off.NextTurnHandLand = false
	off.SearchFillsShortColor = false // #7343 also takes the Forest: green is short for Atraxa
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "take Plains" {
		t.Errorf("NextTurnHandLand off chose %q, want the Plains' next-turn Atraxa (the judged24 miss)", got)
	}
}
