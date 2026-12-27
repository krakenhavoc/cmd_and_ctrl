package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_put_mill_test.go covers #8646's Config.PutMillsKeepLibrary
// (enters_self_mill.go): Winter, Cynical Opportunist's exile and put picks
// keep the library floor a cast of the same permanent keeps (#8375).
// data123's seed 12270302, round 13: Deadbridge Chant put at a library of
// 14, milled to 4, and the seat lost to an empty draw at 39 life.

// winterChantPool is that end step's graveyard: Obscura Storefront,
// Deadbridge Chant (enters: mill ten) and Walking Ballista (enters dead).
func winterChantPool() []protocol.CardView {
	store := land(cardID(20), 0)
	store.Name = "Obscura Storefront"
	chant := protocol.CardView{InstanceID: cardID(21), Name: "Deadbridge Chant", TypeLine: "Enchantment", ManaCost: "{4}{B}{G}",
		Owner: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Mill ten cards", Enters: true, Purpose: &protocol.PurposeView{SelfMills: 10}},
			{Kind: "triggered", Label: "Return a random graveyard card"},
		}}
	ballista := creature(cardID(22), 0, "Walking Ballista", 0, 0)
	ballista.ManaCost, ballista.TypeLine = "{X}{X}", "Artifact Creature — Construct"
	return []protocol.CardView{store, chant, ballista}
}

func putMillsFree() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PutMillsKeepLibrary = false
	return c
}

// exileSetAt is exileSetPick with seat 0's library at `library` cards.
func exileSetAt(t *testing.T, cfg heuristic.Config, library int, yard []protocol.CardView, sets ...[]protocol.CardView) string {
	t.Helper()
	// The prompt's options show no ability rows, as the engine sends them;
	// the graveyard's copies do.
	opts := make([]protocol.CardView, len(yard))
	for i, c := range yard {
		c.AbilityRows = nil
		opts[i] = c
	}
	ch := libraryChoice(exilePutID, winterExileReason, 0, len(yard), opts...)
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withGraveyard(yard...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(5)...),
		withTurn(45, 0, "end"),
		withChoice(ch))
	moves := []legal.Move{choiceMove(t, 0, exilePutID, "choose nothing", ids())}
	for _, set := range sets {
		label, picked := "choose", []string{}
		for _, c := range set {
			label += " " + c.Name
			picked = append(picked, c.InstanceID)
		}
		moves = append(moves, choiceMove(t, 0, exilePutID, label, ids(picked...)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestPutMillsKeepLibrarySwitch(t *testing.T) {
	if heuristic.BaselineConfig().PutMillsKeepLibrary || !heuristic.DefaultConfig().PutMillsKeepLibrary {
		t.Error("want PutMillsKeepLibrary on in DefaultConfig and off in BaselineConfig")
	}
}

// 12270302 r13: at 14 cards the exile takes a set without the Chant, so
// the put that follows can't take it (its exiled copy shows no rows). At 60
// cards the Chant set is taken, and with the switch off it is taken at 14.
func TestWinterExileKeepsTheLibrary(t *testing.T) {
	pool := winterChantPool()
	store, chant, ballista := pool[0], pool[1], pool[2]
	whisper := protocol.CardView{InstanceID: cardID(23), Name: "Night's Whisper", Owner: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{1}{B}", KnownByYou: true}
	mouse := creature(cardID(24), 0, "Field Mouse", 1, 1)
	mouse.ManaCost = "{W}"
	yard := []protocol.CardView{store, chant, ballista, whisper, mouse}
	withChant := []protocol.CardView{store, chant, ballista}
	without := []protocol.CardView{store, ballista, whisper}
	const chantSet = "choose Obscura Storefront Deadbridge Chant Walking Ballista"
	if got := exileSetAt(t, putMillsFree(), 14, yard, withChant, without); got != chantSet {
		t.Fatalf("switch off chose %q, want the old Chant set; the test no longer shows the difference", got)
	}
	if got := exileSetAt(t, heuristic.DefaultConfig(), 14, yard, withChant, without); got != "choose Obscura Storefront Walking Ballista Night's Whisper" {
		t.Errorf("library 14: chose %q, want the set without the Chant", got)
	}
	if got := exileSetAt(t, heuristic.DefaultConfig(), 14, yard, withChant); got != "choose nothing" {
		t.Errorf("library 14, only the Chant set: chose %q, want nothing exiled", got)
	}
	if got := exileSetAt(t, heuristic.DefaultConfig(), 60, yard, withChant, without); got != chantSet {
		t.Errorf("library 60: chose %q, want the Chant set", got)
	}
}
