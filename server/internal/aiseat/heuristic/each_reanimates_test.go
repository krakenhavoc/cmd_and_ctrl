package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// each_reanimates_test.go covers Config.PriceEachPlayerReanimation (#7579):
// Exhume is worth the creatures the graveyards give back.

func exhume(id string) protocol.CardView {
	c := spell(id, 0, "Exhume", "{1}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{EachPlayerReanimates: 1}
	return c
}

// witnessInput: a return to hand that declares nothing (Eternal Witness,
// Greenwarden of Murasa) picks between the bot's graveyard cards.
func witnessInput(t *testing.T, lands int, theirs []protocol.CardView, mine ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "00000000-0000-4000-8000-000000007579"
	witness := creature(cardID(1), 0, "Eternal Witness", 2, 1)
	ids := make([]string, len(mine))
	moves := make([]legal.Move, len(mine))
	for i, c := range mine {
		ids[i] = c.InstanceID
		moves[i] = choiceMove(t, 0, choiceID, c.Name, map[string]any{"targets": []map[string]string{cardTarget(c.InstanceID)}})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyardCards(mine...)), newSeat(1, withGraveyardCards(theirs...))},
		withBattlefield(append([]protocol.CardView{witness}, manaLands(lands, 0, 100)...)...), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: witness.InstanceID, Reason: "target card from your graveyard",
			SharedTargetKey: "oracle|triggered|0|Eternal Witness — return a card from your graveyard to your hand|step0",
			PickTarget:      &protocol.LegalTargetsView{Cards: ids, Min: 1, Max: 1}}))
	return input(0, v, moves...)
}

func TestRegrowthTakesExhumeForTheCreatureItReturns(t *testing.T) {
	titan := creature(cardID(2), 0, "Grave Titan", 6, 6)
	titan.ManaCost = "{4}{B}{B}"
	reaper := creature(cardID(3), 0, "Cemetery Reaper", 2, 2)
	reaper.ManaCost = "{1}{B}{B}"
	big := creature(cardID(5), 1, "Colossus", 9, 9)
	big.ManaCost = "{9}"
	strider := creature(cardID(7), 0, "Woe Strider", 3, 2)
	strider.ManaCost, strider.CastableHere = "{2}{B}", true
	angler := creature(cardID(8), 0, "Baithook Angler", 2, 1)
	angler.ManaCost, angler.CastableHere = "{1}{U}", true
	murder, kodama, mulch := spell(cardID(6), 0, "Murder", "{1}{B}{B}"), spell(cardID(9), 0, "Kodama's Reach", "{2}{G}"), spell(cardID(10), 0, "Mulch", "{1}{G}")
	ex := exhume(cardID(4))
	// RegrowthSkipsCastable (#7579, castable_regrowth.go) alone moves the
	// bot40 pick off Woe Strider, so the control is without it too.
	off := withConfig(func(c *heuristic.Config) {
		c.PriceEachPlayerReanimation, c.RegrowthSkipsCastable = false, false
	})
	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		on, off string
	}{
		{"four lands: Exhume brings the Titan now", witnessInput(t, 4, nil, titan, reaper, ex), "Exhume", "Grave Titan"},
		{"bot40 seed 7750006 turn 8: over a Woe Strider with escape", witnessInput(t, 8, nil, strider, reaper, ex), "Exhume", "Woe Strider"},
		{"bot40 seed 7750005 turn 7: under Muldrotha's permission", witnessInput(t, 7, nil, angler, murder, kodama, mulch, ex), "Exhume", "Baithook Angler"},
		{"with no creature to return it is a cheap spell", witnessInput(t, 4, nil, ex, spell(cardID(6), 0, "Murder", "{1}{B}{B}")), "Murder", "Murder"},
		{"an opponent gets back more", witnessInput(t, 4, []protocol.CardView{big}, reaper, ex), "Cemetery Reaper", "Cemetery Reaper"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); got != tc.on {
				t.Errorf("on: took %s, want %s", got, tc.on)
			}
			if got := chose(t, tc.in, decide(t, off, tc.in)); got != tc.off {
				t.Errorf("off: took %s, want %s", got, tc.off)
			}
		})
	}
}

// Cast, Exhume is worth what comes back to whom: not with only an
// opponent's creature to return, and yes for the bot's own.
func TestExhumeIsCastForTheBotsCreature(t *testing.T) {
	titan := func(seat int) []protocol.CardView {
		return []protocol.CardView{creature(cardID(30+seat), seat, "Grave Titan", 6, 6)}
	}
	table := func(card protocol.CardView, mine, theirs []protocol.CardView) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(card), withGraveyard(mine...)), newSeat(1, withGraveyard(theirs...)), newSeat(2)},
			withBattlefield(manaLands(4, 0, 100)...), withTurn(9, 0, "precombat_main"))
		return input(0, v, passMove(0), castMove(t, 0, card.InstanceID, "Cast "+card.Name))
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceEachPlayerReanimation = false })
	mine := table(exhume(cardID(20)), titan(0), nil)
	if d := decide(t, off, mine); chose(t, mine, d) != "Pass priority" {
		t.Fatalf("off, chose %q (%s); the test no longer shows the miss", chose(t, mine, d), d.Reason)
	}
	if got := chose(t, mine, decide(t, heuristic.New(), mine)); got != "Cast Exhume" {
		t.Errorf("chose %q with a Grave Titan to return, want Cast Exhume", got)
	}
	theirs := table(exhume(cardID(20)), nil, titan(1))
	if got := chose(t, theirs, decide(t, heuristic.New(), theirs)); got == "Cast Exhume" {
		t.Error("cast Exhume for an opponent's Grave Titan alone")
	}
}

// A return with a mana value limit reads it: Crypt Champion brings no Titan.
func TestEachPlayerReanimationReadsItsManaValueLimit(t *testing.T) {
	titan := creature(cardID(2), 0, "Grave Titan", 6, 6)
	titan.ManaCost = "{4}{B}{B}"
	reaper := creature(cardID(3), 0, "Cemetery Reaper", 2, 2)
	reaper.ManaCost = "{1}{B}{B}"
	ex := exhume(cardID(4))
	ex.Purpose.EachPlayerReanimatesMaxMV = 3
	if got := chose(t, witnessInput(t, 4, nil, titan, reaper, ex), decide(t, heuristic.New(), witnessInput(t, 4, nil, titan, reaper, ex))); got != "Grave Titan" {
		t.Errorf("took %s, want Grave Titan, which the limited return cannot bring back", got)
	}
}
