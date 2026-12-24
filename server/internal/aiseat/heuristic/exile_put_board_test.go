package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_put_board_test.go pins Config.ExilePutsByBoard (#7643): an exiled
// card put onto the battlefield is priced by the permanent it becomes, and
// in Winter's exile pick by the creature its enters trigger brings back.

func byBoardOff() heuristic.Config {
	cfg := heuristic.DefaultConfig()
	cfg.ExilePutsByBoard = false
	return cfg
}

func TestExilePutsByBoardSwitch(t *testing.T) {
	if heuristic.BaselineConfig().ExilePutsByBoard || !heuristic.DefaultConfig().ExilePutsByBoard {
		t.Error("want ExilePutsByBoard on in DefaultConfig and off in BaselineConfig")
	}
}

// putAtEndStep offers a tapped-out bot with n lands the put of a land or of
// body.
func putAtEndStep(t *testing.T, cfg heuristic.Config, n int, body protocol.CardView) string {
	t.Helper()
	board := lands(n)
	for i := range board {
		board[i].Tapped = true
	}
	tower := land(cardID(41), 0)
	tower.Name = "Spare Land"
	opts := []protocol.CardView{body, tower}
	ch := libraryChoice(exilePutID, winterPutReason, 1, 1, opts...)
	ch.ChooseDestination = "battlefield"
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...), withExile(opts...), withTurn(9, 0, "end"), withChoice(ch)),
		choiceMove(t, 0, exilePutID, body.Name, ids(body.InstanceID)),
		choiceMove(t, 0, exilePutID, tower.Name, ids(tower.InstanceID)))
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// A blocker goes in over a tenth land, though the lands are tapped: a put
// costs no mana. Off, the untapped mana said the land was one of the first.
func TestExilePutTakesTheBodyOverALateLand(t *testing.T) {
	wall := creature(cardID(40), 0, "Wall", 0, 5)
	wall.ManaCost = "{3}{B}"
	if got := putAtEndStep(t, heuristic.DefaultConfig(), 9, wall); got != "Wall" {
		t.Errorf("nine lands out: put %q, want the Wall", got)
	}
	if got := putAtEndStep(t, byBoardOff(), 9, wall); got != "Spare Land" {
		t.Errorf("switch off: put %q, want the land kept as before", got)
	}
}

// An exiled enchantment hides its rows, so it is credited a card for them:
// it beats a body with no power and loses to an attacker. An Aura, which
// has to be on something, and an artifact get no credit.
func TestExilePutCreditsAnEnchantmentsHiddenRows(t *testing.T) {
	wall := creature(cardID(40), 0, "Wall", 0, 5)
	wall.ManaCost = "{3}{B}"
	ogre := creature(cardID(40), 0, "Ogre", 3, 3)
	ogre.ManaCost = "{2}{R}"
	for _, tc := range []struct {
		name, typeLine string
		body           protocol.CardView
		want           string
	}{
		{"over a wall", "Enchantment", wall, "Engine"},
		{"under an attacker", "Enchantment", ogre, "Ogre"},
		{"an Aura", "Enchantment — Aura", wall, "Wall"},
		{"an artifact", "Artifact", wall, "Wall"},
	} {
		engine := protocol.CardView{InstanceID: cardID(42), Name: "Engine", Owner: seatID(0).String(),
			TypeLine: tc.typeLine, ManaCost: "{2}{B}", KnownByYou: true}
		opts := []protocol.CardView{tc.body, engine}
		ch := libraryChoice(exilePutID, winterPutReason, 1, 1, opts...)
		ch.ChooseDestination = "battlefield"
		in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(lands(4)...), withExile(opts...), withTurn(9, 0, "end"), withChoice(ch)),
			choiceMove(t, 0, exilePutID, tc.body.Name, ids(tc.body.InstanceID)),
			choiceMove(t, 0, exilePutID, engine.Name, ids(engine.InstanceID)))
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), in)); got != tc.want {
			t.Errorf("%s: put %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Short of mana, the land is still the better put than a small body.
func TestExilePutKeepsAnEarlyLand(t *testing.T) {
	squire := creature(cardID(40), 0, "Squire", 0, 1)
	squire.ManaCost = "{W}"
	if got := putAtEndStep(t, heuristic.DefaultConfig(), 2, squire); got != "Spare Land" {
		t.Errorf("two lands out: put %q, want the land", got)
	}
}

// returnerYard is Winter's graveyard: the three cards that fill out the
// types, a 4/4 whose row has text, and a 6/6.
func returnerYard(text string, dies bool) []protocol.CardView {
	forest := land(cardID(10), 0)
	forest.Name = "Forest"
	sorcery := protocol.CardView{InstanceID: cardID(11), Name: "Sorcery", Owner: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{1}{B}", KnownByYou: true}
	instant := protocol.CardView{InstanceID: cardID(12), Name: "Instant", Owner: seatID(0).String(),
		TypeLine: "Instant", ManaCost: "{B}", KnownByYou: true}
	returner := creature(cardID(13), 0, "Returner", 4, 4)
	returner.ManaCost = "{4}{B}{B}"
	returner.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: text, Dies: dies,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}}}
	giant := creature(cardID(14), 0, "Giant", 6, 6)
	giant.ManaCost = "{4}{G}{G}"
	return []protocol.CardView{forest, sorcery, instant, returner, giant}
}

const returnsAny = "Return up to one target creature card from your graveyard to the battlefield"

// The set that leaves the 6/6 in the graveyard is both bodies.
func TestExileForPutLeavesWhatTheReturnerBringsBack(t *testing.T) {
	yard := returnerYard(returnsAny, false)
	leaves, takes := "choose Forest Sorcery Instant Returner", "choose Forest Sorcery Instant Returner Giant"
	if got := exileSetPick(t, heuristic.DefaultConfig(), yard, yard[:4], yard); got != leaves {
		t.Errorf("chose %q, want %q", got, leaves)
	}
	if got := exileSetPick(t, byBoardOff(), yard, yard[:4], yard); got != takes {
		t.Errorf("switch off chose %q, want %q", got, takes)
	}
}

// A row that reaches only some creature cards, or that fires on death, is
// not read as bringing the 6/6 back as it enters: the 6/6 is put.
func TestExileForPutReadsOnlyAnOpenEntersReturn(t *testing.T) {
	takes := "choose Forest Sorcery Instant Returner Giant"
	for name, yard := range map[string][]protocol.CardView{
		"narrower": returnerYard("Return target Vampire creature card from your graveyard to the battlefield", false),
		"dies":     returnerYard(returnsAny, true),
	} {
		if got := exileSetPick(t, heuristic.DefaultConfig(), yard, yard[:4], yard); got != takes {
			t.Errorf("%s: chose %q, want %q", name, got, takes)
		}
	}
}
