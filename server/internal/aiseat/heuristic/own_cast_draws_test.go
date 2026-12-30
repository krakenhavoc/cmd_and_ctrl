package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_cast_draws_test.go is #10226 (own_cast_draws.go): the draws a cast
// sets off on the bot's own board, and the draws waiting on its own stack,
// are counted against its library under Config.PriceLibraryClock.

// emeritus is Archmage Emeritus: magecraft, draw a card.
func emeritus(id string) protocol.CardView {
	c := creature(id, 0, "Archmage Emeritus", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Archmage Emeritus — draw a card (magecraft)",
		Purpose: &protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery", Draws: 1}}}
	return c
}

// veyran is Veyran, Voice of Duality's doubling static.
func veyran(id string) protocol.CardView {
	c := creature(id, 0, "Veyran, Voice of Duality", 2, 2)
	c.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	return c
}

func withOwnLibrary(in aiseat.Input, n int) aiseat.Input {
	in.View.Seats[0].Library = protocol.ZoneView{Kind: "library", Owner: in.View.Seats[0].ID, Count: n}
	return in
}

// lostCast reports whether v is the price of a cast that loses the game.
func lostCast(v float64) bool { return v <= -500 }

// Star seed 17630402: Emeritus under Veyran draws two for each instant or
// sorcery cast or copied, and Swarm Intelligence copies the sorcery twice
// (Veyran doubles its trigger too), so the cast draws six. At a library of
// six it leaves none for the next draw step; at eight it does not. Off, the
// cast is priced as before.
func TestACastWhoseOwnMagecraftDrawsDeckTheBotIsRefused(t *testing.T) {
	board := func(lib int) aiseat.Input {
		return withOwnLibrary(engineTable(t, 3, nil, emeritus(cardID(700)), veyran(cardID(701)),
			copyEngine(cardID(800), "Swarm Intelligence", swarmPay)), lib)
	}
	if v := valueOfMove(t, heuristic.New(), board(6), 1); !lostCast(v) {
		t.Errorf("at 6 cards the cast drawing 6 scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), board(8), 1); lostCast(v) {
		t.Errorf("at 8 cards the cast drawing 6 scored %.2f; want it priced", v)
	}
	if v := valueOfMove(t, heuristic.NewWithConfig(noLibraryClock()), board(4), 1); lostCast(v) {
		t.Errorf("nolibraryclock at 4 cards scored %.2f; the old price cast it", v)
	}
	// The Bear sets nothing off.
	if v := valueOfMove(t, heuristic.New(), board(4), 2); lostCast(v) {
		t.Errorf("the Bear at 4 cards scored %.2f; it draws nothing", v)
	}
	// Without the doubler or the copy it draws one card and is cast.
	bare := withOwnLibrary(engineTable(t, 3, nil, emeritus(cardID(700))), 4)
	if v := valueOfMove(t, heuristic.New(), bare, 1); lostCast(v) {
		t.Errorf("one magecraft draw at 4 cards scored %.2f; want it cast", v)
	}
}

// lockAndLoadOnStack is the bot's own Lock and Load on the stack, cast
// after two other instants this turn: it will draw three, and one more for
// each instant or sorcery cast above it.
func lockAndLoadOnStack(in aiseat.Input) aiseat.Input {
	v := &in.View
	lnl := stackSpell(cardID(900), 0, "Lock and Load", &protocol.PurposeView{DrawsCounted: "one_and_other_instants_sorceries"})
	v.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{lnl}}
	v.StackItems = []protocol.StackItemView{{ID: "item-lnl", Kind: "spell", Controller: lnl.Controller, Owner: lnl.Owner, SourceCardID: lnl.InstanceID}}
	var gy []protocol.CardView
	for i := range 2 {
		o := spell(cardID(910+i), 0, "Opt", "{U}")
		gy = append(gy, o)
		v.Log = append(v.Log, protocol.LogEvent{Kind: protocol.LogCast, Turn: v.Turn.Seq, Seat: 0, CardID: o.InstanceID})
	}
	v.Log = append(v.Log, protocol.LogEvent{Kind: protocol.LogCast, Turn: v.Turn.Seq, Seat: 0, CardID: lnl.InstanceID})
	v.Seats[0].Graveyard = protocol.ZoneView{Kind: "graveyard", Count: len(gy), Cards: gy}
	return in
}

// Emperor seed 17620205: a draw cast above the bot's own Lock and Load is
// priced against the library its Lock and Load leaves, and a plain spell
// cast above it adds one card to it.
func TestADrawAboveTheBotsOwnLockAndLoadCountsIt(t *testing.T) {
	quick := func(lib int, lnl bool) aiseat.Input {
		study := spell(cardID(1), 0, "Quick Study", "{2}{U}")
		study.Purpose = &protocol.PurposeView{Draws: 2}
		v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(lib), withHand(study)), newSeat(1)},
			withTurn(9, 0, "precombat_main"), withBattlefield(lands(4)...))
		in := input(0, v, passMove(0), castMove(t, 0, study.InstanceID, "Cast Quick Study"))
		if lnl {
			in = lockAndLoadOnStack(in)
		}
		return in
	}
	// Lock and Load draws three plus one for Quick Study: four of six,
	// and Quick Study's two empty the library.
	if v := valueOfMove(t, heuristic.New(), quick(6, true), 1); !lostCast(v) {
		t.Errorf("Quick Study at 6 cards over a Lock and Load scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), quick(6, false), 1); lostCast(v) {
		t.Errorf("Quick Study at 6 cards alone scored %.2f; want it cast", v)
	}
	if v := valueOfMove(t, heuristic.New(), quick(12, true), 1); lostCast(v) {
		t.Errorf("Quick Study at 12 cards over a Lock and Load scored %.2f; want it cast", v)
	}
	// Grapeshot draws nothing, but it adds one card to Lock and Load's
	// three: at four cards that empties the library.
	shot := func(lib int) aiseat.Input { return withOwnLibrary(lockAndLoadOnStack(engineTable(t, 3, nil)), lib) }
	if v := valueOfMove(t, heuristic.New(), shot(4), 1); !lostCast(v) {
		t.Errorf("Grapeshot at 4 cards over a Lock and Load scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), shot(8), 1); lostCast(v) {
		t.Errorf("Grapeshot at 8 cards over a Lock and Load scored %.2f; want it cast", v)
	}
	if v := valueOfMove(t, heuristic.NewWithConfig(noLibraryClock()), shot(4), 1); lostCast(v) {
		t.Errorf("nolibraryclock: Grapeshot at 4 cards scored %.2f; the old price cast it", v)
	}
}

// A copy trigger waiting on the stack (Thousand-Year Storm's) makes copies
// that each set Emeritus off: the draws count before a further draw.
func TestAWaitingCopyTriggersMagecraftDrawsAreCounted(t *testing.T) {
	tys := copyEngine(cardID(800), "Thousand-Year Storm", protocol.CastPayoffView{Spells: "instant_or_sorcery", CopiesEarlierCasts: true})
	tys.AbilityRows[0].Label = "Thousand-Year Storm — copy"
	in := withOwnLibrary(engineTable(t, 3, nil, emeritus(cardID(700)), tys), 4)
	v := &in.View
	// Two instants cast this turn: the trigger for the second copies it once.
	var gy []protocol.CardView
	for i := range 2 {
		o := spell(cardID(910+i), 0, "Opt", "{U}")
		gy = append(gy, o)
		v.Log = append(v.Log, protocol.LogEvent{Kind: protocol.LogCast, Turn: v.Turn.Seq, Seat: 0, CardID: o.InstanceID})
	}
	v.Seats[0].Graveyard = protocol.ZoneView{Kind: "graveyard", Count: len(gy), Cards: gy}
	base := valueOfMove(t, heuristic.New(), in, 1)
	v.StackItems = []protocol.StackItemView{{ID: "item-tys", Kind: "triggered", Controller: tys.Controller, Owner: tys.Owner,
		SourceCardID: tys.InstanceID, Label: tys.AbilityRows[0].Label}}
	// Grapeshot gets two copies (two earlier casts) and draws three of the
	// four; the waiting trigger's copy draws the fourth.
	if lostCast(base) {
		t.Fatalf("without the waiting trigger Grapeshot scored %.2f; want it cast", base)
	}
	if got := valueOfMove(t, heuristic.New(), in, 1); !lostCast(got) {
		t.Errorf("with Thousand-Year Storm's trigger waiting Grapeshot scored %.2f; want it refused", got)
	}
}

// Harmonic Prodigy makes a Wizard's trigger fire once more, and a turn whose
// casts have left the log's tail still counts them from the seat's tally:
// three spells cast, none in the tail, so Thousand-Year Storm copies the
// sorcery three times and Emeritus (a Wizard) draws two for each of the four.
func TestProdigyAndTheTurnsTallyCountTheMagecraftDraws(t *testing.T) {
	wizard := emeritus(cardID(700))
	wizard.TypeLine = "Creature — Human Wizard"
	prodigy := creature(cardID(702), 0, "Harmonic Prodigy", 1, 3)
	prodigy.TypeLine = "Creature — Human Wizard"
	prodigy.Purpose = &protocol.PurposeView{WizardExtraTriggers: 1}
	tys := copyEngine(cardID(800), "Thousand-Year Storm", protocol.CastPayoffView{Spells: "instant_or_sorcery", CopiesEarlierCasts: true})
	board := func(lib int, engines ...protocol.CardView) aiseat.Input {
		in := withOwnLibrary(engineTable(t, 3, nil, engines...), lib)
		in.View.Seats[0].SpellsCastThisTurn = 3
		return in
	}
	if v := valueOfMove(t, heuristic.New(), board(8, wizard, prodigy, tys), 1); !lostCast(v) {
		t.Errorf("at 8 cards the cast drawing 8 scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), board(10, wizard, prodigy, tys), 1); lostCast(v) {
		t.Errorf("at 10 cards the cast drawing 8 scored %.2f; want it priced", v)
	}
	// Without the Prodigy it draws four.
	if v := valueOfMove(t, heuristic.New(), board(8, wizard, tys), 1); lostCast(v) {
		t.Errorf("without the Prodigy at 8 cards the cast drawing 4 scored %.2f; want it priced", v)
	}
	// The Prodigy doubles a Wizard's trigger, not a non-Wizard's.
	if v := valueOfMove(t, heuristic.New(), board(8, emeritus(cardID(700)), prodigy, tys), 1); lostCast(v) {
		t.Errorf("a non-Wizard's row at 8 cards scored %.2f; the Prodigy adds nothing to it", v)
	}
}
